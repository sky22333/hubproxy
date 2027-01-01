package handlers

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/registry"
	"github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"hubproxy/config"
	"hubproxy/utils"
)

// fakeUpstream 是测试用的假上游：同时提供内存 Registry 与 /token 认证端点。
type fakeUpstream struct {
	server   *httptest.Server
	registry http.Handler
	authHits atomic.Int32
}

type rewriteTransport struct {
	target string
}

func (rt *rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	targetURL, err := url.Parse(rt.target)
	if err != nil {
		return nil, err
	}
	clone := req.Clone(req.Context())
	clone.URL.Scheme = targetURL.Scheme
	clone.URL.Host = targetURL.Host
	clone.Host = targetURL.Host
	return http.DefaultTransport.RoundTrip(clone)
}

func newFakeUpstream(t *testing.T) *fakeUpstream {
	t.Helper()

	f := &fakeUpstream{registry: registry.New()}
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		f.authHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"token":"fake-token","expires_in":3600}`)
	})
	mux.Handle("/", f.registry)
	f.server = httptest.NewServer(mux)
	t.Cleanup(f.server.Close)

	utils.InitHTTPClients()
	origTransport := utils.GetGlobalHTTPClient().Transport
	utils.GetGlobalHTTPClient().Transport = &rewriteTransport{target: f.server.URL}
	t.Cleanup(func() {
		utils.GetGlobalHTTPClient().Transport = origTransport
	})

	InitDockerProxy()
	InitImageStreamer()
	return f
}

func (f *fakeUpstream) host() string {
	return strings.TrimPrefix(f.server.URL, "http://")
}

func (f *fakeUpstream) pushImage(t *testing.T, repo, tag string, img v1.Image) {
	t.Helper()

	ref, err := name.ParseReference(f.host() + "/" + repo + ":" + tag)
	if err != nil {
		t.Fatalf("解析测试镜像引用失败: %v", err)
	}
	if err := remote.Write(ref, img, remote.WithTransport(http.DefaultTransport)); err != nil {
		t.Fatalf("推送测试镜像到假 Registry 失败: %v", err)
	}
}

func loadHandlerTestConfig(t *testing.T, body string) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CONFIG_PATH", path)
	if err := config.LoadConfig(); err != nil {
		t.Fatal(err)
	}
}

func newDockerProxyRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Any("/v2/*path", ProxyDockerRegistryGin)
	r.Any("/token", ProxyDockerAuthGin)
	r.Any("/token/*path", ProxyDockerAuthGin)
	return r
}

func doProxyRequest(h http.Handler, method, target string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	req.Header.Set("User-Agent", "hubproxy-test")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}
