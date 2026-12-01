package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// archive returns a gzipped tar that holds linux-ARCH/helm with content, and its SHA-256.
func archive(t *testing.T, content string) ([]byte, string) {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	hdr := &tar.Header{Name: "linux-" + runtime.GOARCH + "/helm", Mode: 0o755, Size: int64(len(content)), Typeflag: tar.TypeReg}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(buf.Bytes())
	return buf.Bytes(), hex.EncodeToString(sum[:])
}

// server serves one archive for each Helm version, as get.helm.sh names them, and counts requests.
func server(t *testing.T) (string, map[key]string, *atomic.Int32) {
	t.Helper()
	three, sum3 := archive(t, "helm three\n")
	four, sum4 := archive(t, "helm four\n")
	files := map[string][]byte{
		"/helm-v3.22.1-linux-" + runtime.GOARCH + ".tar.gz": three,
		"/helm-v4.3.2-linux-" + runtime.GOARCH + ".tar.gz":  four,
	}
	hits := &atomic.Int32{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		b, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write(b) //nolint:errcheck // a test's fake server; a failed write has no reader to tell
	}))
	t.Cleanup(srv.Close)
	sums := map[key]string{
		{"3.22.1", runtime.GOARCH}: sum3,
		{"4.3.2", runtime.GOARCH}:  sum4,
	}
	return srv.URL, sums, hits
}

func TestFetchUnpacksBothVersions(t *testing.T) {
	base, sums, _ := server(t)
	dir := t.TempDir()
	if err := fetch(base, sums, dir); err != nil {
		t.Fatal(err)
	}
	for sub, want := range map[string]string{"helm-3": "helm three\n", "helm-4": "helm four\n"} {
		p := filepath.Join(dir, sub, "helm")
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm() != 0o755 {
			t.Errorf("%s: mode %v, want 0755", p, fi.Mode().Perm())
		}
		if got, _ := os.ReadFile(p); string(got) != want {
			t.Errorf("%s holds %q, want %q", p, got, want)
		}
	}
}

func TestFetchRejectsAWrongChecksum(t *testing.T) {
	base, sums, _ := server(t)
	sums[key{"3.22.1", runtime.GOARCH}] = strings.Repeat("0", 64)
	dir := t.TempDir()
	err := fetch(base, sums, dir)
	if err == nil || !strings.Contains(err.Error(), "3.22.1") {
		t.Fatalf("fetch = %v, want an error that names 3.22.1", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("%s holds %v after a mismatch, want nothing", dir, entries)
	}
}

func TestFetchSkipsAPresentBinary(t *testing.T) {
	base, sums, hits := server(t)
	dir := t.TempDir()
	if err := fetch(base, sums, dir); err != nil {
		t.Fatal(err)
	}
	before := hits.Load()
	if err := fetch(base, sums, dir); err != nil {
		t.Fatal(err)
	}
	if n := hits.Load() - before; n != 0 {
		t.Errorf("the second fetch made %d requests, want none", n)
	}
}

func TestFetchReplacesAChangedBinary(t *testing.T) {
	base, sums, hits := server(t)
	dir := t.TempDir()
	if err := fetch(base, sums, dir); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "helm-3", "helm")
	if err := os.WriteFile(p, []byte("changed\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	before := hits.Load()
	if err := fetch(base, sums, dir); err != nil {
		t.Fatal(err)
	}
	if n := hits.Load() - before; n != 1 {
		t.Errorf("fetch made %d requests, want 1 (helm 3.22.1 only)", n)
	}
	if got, _ := os.ReadFile(p); string(got) != "helm three\n" {
		t.Errorf("%s holds %q after the second fetch, want the archive's content", p, got)
	}
}

// kubectlServer serves kubectl 1.37.0 for amd64 with the bytes "kubectl\n", as dl.k8s.io names
// it, and counts requests. It returns the base URL, the binary's SHA-256 and the counter.
func kubectlServer(t *testing.T) (string, string, *atomic.Int32) {
	t.Helper()
	body := []byte("kubectl\n")
	hits := &atomic.Int32{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path != "/release/v1.37.0/bin/linux/amd64/kubectl" {
			http.NotFound(w, r)
			return
		}
		w.Write(body) //nolint:errcheck // a test's fake server; a failed write has no reader to tell
	}))
	t.Cleanup(srv.Close)
	sum := sha256.Sum256(body)
	return srv.URL, hex.EncodeToString(sum[:]), hits
}

func TestFetchKubectl(t *testing.T) {
	base, sum, _ := kubectlServer(t)
	dir := t.TempDir()
	if err := fetchKubectl(base, "amd64", sum, dir); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "kubectl")
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o755 {
		t.Errorf("%s: mode %v, want 0755", p, fi.Mode().Perm())
	}
	if got, _ := os.ReadFile(p); string(got) != "kubectl\n" {
		t.Errorf("%s holds %q, want %q", p, got, "kubectl\n")
	}
}

func TestFetchKubectlRejectsAWrongChecksum(t *testing.T) {
	base, _, _ := kubectlServer(t)
	dir := t.TempDir()
	err := fetchKubectl(base, "amd64", strings.Repeat("0", 64), dir)
	if err == nil || !strings.Contains(err.Error(), "kubectl 1.37.0") || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("fetchKubectl = %v, want an error that names kubectl 1.37.0 and a checksum mismatch", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("%s holds %v after a mismatch, want nothing", dir, entries)
	}
}

func TestFetchKubectlSkipsAPresentBinary(t *testing.T) {
	base, sum, hits := kubectlServer(t)
	dir := t.TempDir()
	if err := fetchKubectl(base, "amd64", sum, dir); err != nil {
		t.Fatal(err)
	}
	before := hits.Load()
	if err := fetchKubectl(base, "amd64", sum, dir); err != nil {
		t.Fatal(err)
	}
	if n := hits.Load() - before; n != 0 {
		t.Errorf("the second fetch made %d requests, want none", n)
	}
}

func TestFetchKubectlRefusesAnotherArchitecture(t *testing.T) {
	base, sum, hits := kubectlServer(t)
	err := fetchKubectl(base, "arm64", sum, t.TempDir())
	const want = "kubectl 1.37.0: no checksum for architecture arm64"
	if err == nil || err.Error() != want {
		t.Fatalf("fetchKubectl = %v, want %q", err, want)
	}
	if n := hits.Load(); n != 0 {
		t.Errorf("fetchKubectl made %d requests, want none", n)
	}
}

// sum returns the SHA-256 of s in hex.
func sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// fileServer serves the text of each path of files, and 404 for any other path. It returns its
// URL and a function that gives the paths it was asked for, in order.
func fileServer(t *testing.T, files map[string]string) (string, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked = append(asked, r.URL.Path)
		mu.Unlock()
		text, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(text)) //nolint:errcheck // a test's fake server; a failed write has no reader to tell
	}))
	t.Cleanup(srv.Close)
	return srv.URL, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(asked)
	}
}

// stdoutOf runs fn with standard output replaced and returns what fn wrote to it.
func stdoutOf(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	var out []byte
	var readErr error
	var wg sync.WaitGroup
	wg.Go(func() { out, readErr = io.ReadAll(r) })
	saved := os.Stdout
	os.Stdout = w
	fn()
	os.Stdout = saved
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	if readErr != nil {
		t.Fatal(readErr)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// releaseFiles returns the files of both release hosts that -print-checksums reads: each Helm
// archive of both architectures, whose text is its file name and a newline, with its .sha256sum,
// and kubectl's linux/amd64 binary, whose text is "kubectl" and a newline, with its .sha256.
func releaseFiles() map[string]string {
	files := map[string]string{}
	for _, version := range []string{"3.22.1", "4.3.2"} {
		for _, arch := range []string{"amd64", "arm64"} {
			name := "helm-v" + version + "-linux-" + arch + ".tar.gz"
			text := name + "\n"
			files["/"+name] = text
			files["/"+name+".sha256sum"] = sum(text) + "  " + name + "\n"
		}
	}
	const kubectl = "/release/v1.37.0/bin/linux/amd64/kubectl"
	files[kubectl] = "kubectl\n"
	files[kubectl+".sha256"] = sum("kubectl\n")
	return files
}

func TestRunPrintsTheChecksums(t *testing.T) {
	base, _ := fileServer(t, releaseFiles())
	dir := filepath.Join(t.TempDir(), "tools")
	var err error
	out := stdoutOf(t, func() { err = run([]string{"-dir", dir, "-print-checksums"}, base, base) })
	if err != nil {
		t.Fatalf("run = %v, want nil", err)
	}
	var lines []string
	for _, version := range []string{"3.22.1", "4.3.2"} {
		for _, arch := range []string{"amd64", "arm64"} {
			name := "helm-v" + version + "-linux-" + arch + ".tar.gz"
			s := sum(name + "\n")
			lines = append(lines, version+" "+arch+" "+s, "  published: "+s+"  "+name)
		}
	}
	lines = append(lines, "kubectl 1.37.0 amd64 "+sum("kubectl\n"), "  published: "+sum("kubectl\n"))
	if want := strings.Join(lines, "\n") + "\n"; out != want {
		t.Errorf("standard output = %q, want %q", out, want)
	}
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("stat %s = %v, want that it does not exist", dir, err)
	}
}

func TestPrintChecksumsStopsAtAMissingFile(t *testing.T) {
	for _, c := range []struct {
		name, missing string
		printed       []string
	}{
		{"the published checksum of 4.3.2 amd64", "/helm-v4.3.2-linux-amd64.tar.gz.sha256sum", []string{"3.22.1 amd64", "3.22.1 arm64", "4.3.2 amd64"}},
		{"kubectl's binary", "/release/v1.37.0/bin/linux/amd64/kubectl", []string{"3.22.1 amd64", "3.22.1 arm64", "4.3.2 amd64", "4.3.2 arm64"}},
		{"kubectl's checksum", "/release/v1.37.0/bin/linux/amd64/kubectl.sha256", []string{"3.22.1 amd64", "3.22.1 arm64", "4.3.2 amd64", "4.3.2 arm64", "kubectl 1.37.0 amd64"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := releaseFiles()
			delete(files, c.missing)
			base, _ := fileServer(t, files)
			var err error
			out := stdoutOf(t, func() { err = printChecksums(base, base) })
			if want := base + c.missing + ": status 404"; err == nil || err.Error() != want {
				t.Errorf("printChecksums = %v, want %s", err, want)
			}
			var printed []string
			for line := range strings.SplitSeq(strings.TrimSuffix(out, "\n"), "\n") {
				if line == "" || strings.HasPrefix(line, "  published: ") {
					continue
				}
				printed = append(printed, line[:strings.LastIndex(line, " ")])
			}
			if !slices.Equal(printed, c.printed) {
				t.Errorf("the archives printed are %q, want %q", printed, c.printed)
			}
		})
	}
}

func TestRunRefusesAnArchiveThatIsNotThePinnedOne(t *testing.T) {
	if checksums[key{"3.22.1", runtime.GOARCH}] == "" {
		t.Skipf("the program pins no Helm %s for %s", "3.22.1", runtime.GOARCH)
	}
	base, _ := fileServer(t, releaseFiles())
	dir := t.TempDir()
	err := run([]string{"-dir", dir}, base, base)
	want := "helm 3.22.1: checksum mismatch: got " + sum("helm-v3.22.1-linux-"+runtime.GOARCH+".tar.gz\n") +
		", want " + checksums[key{"3.22.1", runtime.GOARCH}]
	if err == nil || err.Error() != want {
		t.Errorf("run = %v, want %s", err, want)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("%s holds %v after a mismatch, want nothing", dir, entries)
	}
}

func TestRunLeavesPresentBinariesAndChecksKubectl(t *testing.T) {
	helms := []struct{ version, major string }{{"3.22.1", "helm-3"}, {"4.3.2", "helm-4"}}
	for _, h := range helms {
		if checksums[key{h.version, runtime.GOARCH}] == "" {
			t.Skipf("the program pins no Helm %s for %s", h.version, runtime.GOARCH)
		}
	}
	base, asked := fileServer(t, releaseFiles())
	dir := t.TempDir()
	for _, h := range helms {
		text := "helm " + h.version + "\n"
		folder := filepath.Join(dir, h.major)
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folder, "helm"), []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
		record := checksums[key{h.version, runtime.GOARCH}] + " " + sum(text) + "\n"
		if err := os.WriteFile(filepath.Join(folder, "helm.sha256"), []byte(record), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var err error
	out := stdoutOf(t, func() { err = run([]string{"-dir", dir}, base, base) })
	if want := "helm 3.22.1: already present\nhelm 4.3.2: already present\n"; !strings.HasPrefix(out, want) {
		t.Errorf("standard output = %q, want it to begin %q", out, want)
	}
	if runtime.GOARCH != "amd64" {
		if err != nil {
			t.Errorf("run = %v, want nil", err)
		}
		if want := "kubectl 1.37.0: skipped: it is fetched for linux/amd64 only, and the e2e suite needs it\n"; !strings.HasSuffix(out, want) {
			t.Errorf("standard output = %q, want it to end %q", out, want)
		}
		return
	}
	if want := "kubectl 1.37.0: checksum mismatch: got " + sum("kubectl\n") + ", want " + kubectlSum; err == nil || err.Error() != want {
		t.Errorf("run = %v, want %s", err, want)
	}
	if got, want := asked(), []string{"/release/v1.37.0/bin/linux/amd64/kubectl"}; !slices.Equal(got, want) {
		t.Errorf("the paths asked for are %q, want %q", got, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "kubectl")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("stat %s = %v, want that it does not exist", filepath.Join(dir, "kubectl"), err)
	}
}
