package handlers

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"testing"
	"time"

	"github.com/google/go-containerregistry/pkg/v1/random"
)

func readAllAndClose(rc io.ReadCloser) ([]byte, error) {
	data, err := io.ReadAll(rc)
	if cerr := rc.Close(); err == nil {
		err = cerr
	}
	return data, err
}

func readTarFiles(t *testing.T, r io.Reader) map[string][]byte {
	t.Helper()

	tr := tar.NewReader(r)
	files := make(map[string][]byte)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("读取 tar 失败: %v", err)
		}
		if hdr.Typeflag == tar.TypeDir {
			continue
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			t.Fatalf("读取 tar 文件 %s 失败: %v", hdr.Name, err)
		}
		files[hdr.Name] = data
	}
	return files
}

func TestStreamImageLayersWritesDockerArchive(t *testing.T) {
	img, err := random.Image(256, 2)
	if err != nil {
		t.Fatal(err)
	}
	layers, err := img.Layers()
	if err != nil {
		t.Fatal(err)
	}
	configDigest, err := img.ConfigName()
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name        string
		compression bool
	}{
		{name: "plain", compression: false},
		{name: "gzip", compression: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			is := &ImageStreamer{}
			opts := &StreamOptions{Compression: tc.compression, UseCompressedLayers: true}
			if err := is.streamImageLayers(context.Background(), img, &buf, opts, "demo:v1"); err != nil {
				t.Fatalf("streamImageLayers() error = %v", err)
			}

			var reader io.Reader = &buf
			if tc.compression {
				gz, err := gzip.NewReader(&buf)
				if err != nil {
					t.Fatalf("gzip.NewReader() error = %v", err)
				}
				defer func() {
					if err := gz.Close(); err != nil {
						t.Errorf("关闭 gzip 读取器失败: %v", err)
					}
				}()
				reader = gz
			}
			files := readTarFiles(t, reader)

			var manifest []struct {
				Config   string   `json:"Config"`
				RepoTags []string `json:"RepoTags"`
				Layers   []string `json:"Layers"`
			}
			if err := json.Unmarshal(files["manifest.json"], &manifest); err != nil {
				t.Fatalf("解析 manifest.json 失败: %v", err)
			}
			if len(manifest) != 1 {
				t.Fatalf("manifest 条目数 = %d, want 1", len(manifest))
			}
			entry := manifest[0]
			if entry.Config != configDigest.String()+".json" {
				t.Fatalf("Config = %q, want %q", entry.Config, configDigest.String()+".json")
			}
			if len(entry.RepoTags) != 1 || entry.RepoTags[0] != "demo:v1" {
				t.Fatalf("RepoTags = %v, want [demo:v1]", entry.RepoTags)
			}
			if len(entry.Layers) != len(layers) {
				t.Fatalf("manifest Layers = %d, want %d", len(entry.Layers), len(layers))
			}
			for i, layer := range layers {
				digest, err := layer.Digest()
				if err != nil {
					t.Fatal(err)
				}
				wantSize, err := layer.Size()
				if err != nil {
					t.Fatal(err)
				}
				if entry.Layers[i] != digest.String()+"/layer.tar" {
					t.Fatalf("Layers[%d] = %q, want %q", i, entry.Layers[i], digest.String()+"/layer.tar")
				}
				data, ok := files[entry.Layers[i]]
				if !ok {
					t.Fatalf("missing tar entry %q", entry.Layers[i])
				}
				if int64(len(data)) != wantSize {
					t.Fatalf("layer %q size = %d, want %d", entry.Layers[i], len(data), wantSize)
				}
			}

			var repositories map[string]map[string]string
			if err := json.Unmarshal(files["repositories"], &repositories); err != nil {
				t.Fatalf("解析 repositories 失败: %v", err)
			}
			if _, ok := repositories["demo"]["v1"]; !ok {
				t.Fatalf("repositories = %v, want demo:v1", repositories)
			}
		})
	}
}

type alwaysFailWriter struct{}

func (alwaysFailWriter) Write(p []byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestTarGzipStreamClose(t *testing.T) {
	for _, compress := range []bool{false, true} {
		t.Run(fmt.Sprintf("compress=%v", compress), func(t *testing.T) {
			stream := newTarGzipStream(alwaysFailWriter{}, compress)
			if err := stream.Close(); err == nil {
				t.Fatal("Close() error = nil, want write failure propagated")
			}
		})
	}

	t.Run("success", func(t *testing.T) {
		for _, compress := range []bool{false, true} {
			var buf bytes.Buffer
			stream := newTarGzipStream(&buf, compress)
			if err := stream.tarWriter.WriteHeader(&tar.Header{Name: "hello.txt", Size: 2, Mode: 0644}); err != nil {
				t.Fatal(err)
			}
			if _, err := stream.tarWriter.Write([]byte("hi")); err != nil {
				t.Fatal(err)
			}
			if err := stream.Close(); err != nil {
				t.Fatalf("compress=%v Close() error = %v", compress, err)
			}

			var reader io.Reader = &buf
			if compress {
				gz, err := gzip.NewReader(&buf)
				if err != nil {
					t.Fatalf("compress=%v gzip.NewReader() error = %v", compress, err)
				}
				defer func() {
					if err := gz.Close(); err != nil {
						t.Errorf("compress=%v 关闭 gzip 读取器失败: %v", compress, err)
					}
				}()
				reader = gz
			}
			files := readTarFiles(t, reader)
			if string(files["hello.txt"]) != "hi" {
				t.Fatalf("compress=%v hello.txt = %q, want hi", compress, string(files["hello.txt"]))
			}
		}
	})
}

func TestStreamMultipleImagesWithFakeRegistry(t *testing.T) {
	loadHandlerTestConfig(t, "")
	f := newFakeUpstream(t)

	img1, err := random.Image(128, 1)
	if err != nil {
		t.Fatal(err)
	}
	img2, err := random.Image(128, 1)
	if err != nil {
		t.Fatal(err)
	}
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	name1 := "multi" + suffix + "a"
	name2 := "multi" + suffix + "b"
	f.pushImage(t, "library/"+name1, "latest", img1)
	f.pushImage(t, "library/"+name2, "latest", img2)

	var buf bytes.Buffer
	is := NewImageStreamer()
	refs := []string{name1 + ":latest", name2 + ":latest"}
	if err := is.StreamMultipleImages(context.Background(), refs, &buf, &StreamOptions{UseCompressedLayers: true}); err != nil {
		t.Fatalf("StreamMultipleImages() error = %v", err)
	}

	files := readTarFiles(t, &buf)
	var manifests []struct {
		RepoTags []string `json:"RepoTags"`
	}
	if err := json.Unmarshal(files["manifest.json"], &manifests); err != nil {
		t.Fatalf("解析 manifest.json 失败: %v", err)
	}
	if len(manifests) != 2 {
		t.Fatalf("manifest 条目数 = %d, want 2", len(manifests))
	}
	gotRepos := map[string]bool{}
	for _, m := range manifests {
		for _, tag := range m.RepoTags {
			gotRepos[tag] = true
		}
	}
	for _, want := range refs {
		if !gotRepos[want] {
			t.Fatalf("manifest 缺少 RepoTag %q, got %v", want, gotRepos)
		}
	}

	var repositories map[string]map[string]string
	if err := json.Unmarshal(files["repositories"], &repositories); err != nil {
		t.Fatalf("解析 repositories 失败: %v", err)
	}
	for _, name := range []string{name1, name2} {
		if _, ok := repositories[name]["latest"]; !ok {
			t.Fatalf("repositories 缺少 %s:latest，got %v", name, repositories)
		}
	}
}
