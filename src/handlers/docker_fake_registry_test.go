package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/google/go-containerregistry/pkg/v1/random"
	"hubproxy/utils"
)

func TestDockerProxyWithFakeRegistry(t *testing.T) {
	loadHandlerTestConfig(t, "")
	f := newFakeUpstream(t)

	img, err := random.Image(512, 2)
	if err != nil {
		t.Fatal(err)
	}
	repo := fmt.Sprintf("fakerepo%d", time.Now().UnixNano())
	f.pushImage(t, "library/"+repo, "latest", img)

	r := newDockerProxyRouter()
	manifestPath := "/v2/library/" + repo + "/manifests/latest"

	t.Run("manifest GET and cache", func(t *testing.T) {
		w := doProxyRequest(r, http.MethodGet, manifestPath)
		if w.Code != http.StatusOK {
			t.Fatalf("GET manifest status = %d, body=%s", w.Code, w.Body.String())
		}
		wantManifest, err := img.RawManifest()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(w.Body.Bytes(), wantManifest) {
			t.Fatalf("manifest body mismatch")
		}
		wantDigest, err := img.Digest()
		if err != nil {
			t.Fatal(err)
		}
		if got := w.Header().Get("Docker-Content-Digest"); got != wantDigest.String() {
			t.Fatalf("Docker-Content-Digest = %q, want %q", got, wantDigest.String())
		}
		if w.Header().Get("Content-Type") == "" {
			t.Fatal("missing Content-Type")
		}

		cacheKey := utils.BuildManifestCacheKey("registry-1.docker.io/library/"+repo, "latest")
		if utils.GlobalCache.Get(cacheKey) == nil {
			t.Fatal("manifest not written to cache")
		}

		w2 := doProxyRequest(r, http.MethodGet, manifestPath)
		if w2.Code != http.StatusOK || !bytes.Equal(w2.Body.Bytes(), wantManifest) {
			t.Fatalf("cached manifest response mismatch: status=%d", w2.Code)
		}
	})

	t.Run("manifest HEAD", func(t *testing.T) {
		w := doProxyRequest(r, http.MethodHead, manifestPath)
		if w.Code != http.StatusOK {
			t.Fatalf("HEAD manifest status = %d", w.Code)
		}
		wantDigest, _ := img.Digest()
		if got := w.Header().Get("Docker-Content-Digest"); got != wantDigest.String() {
			t.Fatalf("Docker-Content-Digest = %q, want %q", got, wantDigest.String())
		}
	})

	t.Run("blob", func(t *testing.T) {
		layers, err := img.Layers()
		if err != nil || len(layers) == 0 {
			t.Fatalf("img.Layers() = %v, %v", layers, err)
		}
		layer := layers[0]
		digest, err := layer.Digest()
		if err != nil {
			t.Fatal(err)
		}
		size, err := layer.Size()
		if err != nil {
			t.Fatal(err)
		}
		rc, err := layer.Compressed()
		if err != nil {
			t.Fatal(err)
		}
		wantLayer, err := readAllAndClose(rc)
		if err != nil {
			t.Fatal(err)
		}

		w := doProxyRequest(r, http.MethodGet, "/v2/library/"+repo+"/blobs/"+digest.String())
		if w.Code != http.StatusOK {
			t.Fatalf("GET blob status = %d, body=%s", w.Code, w.Body.String())
		}
		if got := w.Header().Get("Docker-Content-Digest"); got != digest.String() {
			t.Fatalf("Docker-Content-Digest = %q, want %q", got, digest.String())
		}
		if got := w.Header().Get("Content-Length"); got != strconv.FormatInt(size, 10) {
			t.Fatalf("Content-Length = %q, want %d", got, size)
		}
		if !bytes.Equal(w.Body.Bytes(), wantLayer) {
			t.Fatalf("blob body mismatch")
		}
	})

	t.Run("tags list", func(t *testing.T) {
		w := doProxyRequest(r, http.MethodGet, "/v2/library/"+repo+"/tags/list")
		if w.Code != http.StatusOK {
			t.Fatalf("tags status = %d, body=%s", w.Code, w.Body.String())
		}
		var got struct {
			Name string   `json:"name"`
			Tags []string `json:"tags"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Name != "library/"+repo {
			t.Fatalf("tags name = %q", got.Name)
		}
		found := false
		for _, tag := range got.Tags {
			if tag == "latest" {
				found = true
			}
		}
		if !found {
			t.Fatalf("tags = %v, want contains latest", got.Tags)
		}
	})
}

func TestDockerProxyMultiRegistryWithFakeUpstream(t *testing.T) {
	loadHandlerTestConfig(t, "")
	f := newFakeUpstream(t)

	img, err := random.Image(256, 1)
	if err != nil {
		t.Fatal(err)
	}
	repo := fmt.Sprintf("multirepo%d", time.Now().UnixNano())
	f.pushImage(t, "owner/"+repo, "v1", img)
	wantManifest, err := img.RawManifest()
	if err != nil {
		t.Fatal(err)
	}

	r := newDockerProxyRouter()
	targets := []string{
		"/v2/ghcr.io/owner/" + repo + "/manifests/v1",
		"/v2/owner/" + repo + "/manifests/v1?ns=ghcr.io",
	}
	for _, target := range targets {
		w := doProxyRequest(r, http.MethodGet, target)
		if w.Code != http.StatusOK {
			t.Fatalf("%s status = %d, body=%s", target, w.Code, w.Body.String())
		}
		if !bytes.Equal(w.Body.Bytes(), wantManifest) {
			t.Fatalf("%s manifest body mismatch", target)
		}
	}
}

func TestDockerAuthProxyCachesToken(t *testing.T) {
	loadHandlerTestConfig(t, "")
	f := newFakeUpstream(t)

	r := newDockerProxyRouter()
	scope := url.QueryEscape("repository:library/authcache" + fmt.Sprintf("%d", time.Now().UnixNano()) + ":pull")
	target := "/token?service=registry.docker.io&scope=" + scope

	for i := 0; i < 2; i++ {
		w := doProxyRequest(r, http.MethodGet, target)
		if w.Code != http.StatusOK {
			t.Fatalf("request %d: status = %d, body=%s", i, w.Code, w.Body.String())
		}
		if !bytes.Contains(w.Body.Bytes(), []byte("fake-token")) {
			t.Fatalf("request %d: unexpected body %s", i, w.Body.String())
		}
	}
	if hits := f.authHits.Load(); hits != 1 {
		t.Fatalf("auth upstream hits = %d, want 1 (second request should hit cache)", hits)
	}
}
