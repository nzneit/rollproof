//go:build linux

package images

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/tarball"

	"github.com/nzneit/rollproof/internal/cluster"
	"github.com/nzneit/rollproof/internal/config"
	"github.com/nzneit/rollproof/internal/verdict"
)

// replaceNodes replaces clusterNodes and clusterExec until the test ends, so that Store sees a
// cluster whose nodes are nodeNames, the control-plane node first, and records each command run in
// a node as "NODE ARGS". A command for which fails reports true fails as a full disk does, with the
// output pulling, then fatal: no space left on device, and the error exit status 1. It returns a
// function that gives the commands, in order.
func replaceNodes(t *testing.T, nodeNames []string, fails func(node string, args []string) bool) func() []string {
	t.Helper()
	oldNodes, oldExec := clusterNodes, clusterExec
	t.Cleanup(func() { clusterNodes, clusterExec = oldNodes, oldExec })
	var mu sync.Mutex
	var commands []string
	clusterNodes = func(*cluster.Cluster) []string { return slices.Clone(nodeNames) }
	clusterExec = func(_ *cluster.Cluster, _ context.Context, node string, args ...string) ([]byte, error) {
		mu.Lock()
		commands = append(commands, node+" "+strings.Join(args, " "))
		mu.Unlock()
		if fails != nil && fails(node, args) {
			return []byte("pulling\nfatal: no space left on device\n"), errors.New("exit status 1")
		}
		return nil, nil
	}
	return func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(commands)
	}
}

// probeBinary writes a file that stands for the tool's binary and returns its path.
func probeBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "rollproof")
	if err := os.WriteFile(bin, []byte("\x7fELF stands in for the tool's binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

// digestOf returns the digest of the probe's image built from binary, or of the one image of the
// archive at file when binary is empty.
func digestOf(t *testing.T, binary, file string) string {
	t.Helper()
	var img v1.Image
	var err error
	if binary != "" {
		img, err = ownImage(binary)
	} else {
		img, err = tarball.ImageFromPath(file, nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	digest, err := img.Digest()
	if err != nil {
		t.Fatal(err)
	}
	return digest.String()
}

func TestStorePullsEachImageOnEveryNode(t *testing.T) {
	const controlPlaneNode, workerNode = "rollproof-x-control-plane", "rollproof-x-worker"
	c := archiveRegistry(t)
	commands := replaceNodes(t, []string{controlPlaneNode, workerNode}, nil)
	bin := probeBinary(t)
	orders, db := archiveOf(t, 1), archiveOf(t, 1)
	images := map[string]config.Image{
		"orders": {Archive: orders},
		"db":     {Archive: db, As: "registry.example:5000/team/db"},
	}

	got, err := Store(t.Context(), c, bin, images, time.Minute)
	if err != nil {
		t.Fatalf("Store: %v", err)
	}
	probe, ordersDigest, dbDigest := digestOf(t, bin, ""), digestOf(t, "", orders), digestOf(t, "", db)
	want := Stored{
		Probe: config.ImageRef{Repository: "rollproof.test/rollproof", Digest: probe},
		Images: map[string]config.ImageRef{
			"orders": {Repository: "rollproof.test/orders", Digest: ordersDigest},
			"db":     {Repository: "registry.example:5000/team/db", Digest: dbDigest},
		},
	}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("Stored (-want +got):\n%s", d)
	}
	if code := status(t, c.PushRegistry, "/v2/rollproof/manifests/"+probe); code != http.StatusOK {
		t.Errorf("GET the probe's manifest by digest: %d, want 200", code)
	}
	wantCommands := []string{
		controlPlaneNode + " crictl pull rollproof.test/rollproof@" + probe,
		controlPlaneNode + " crictl pull registry.example:5000/team/db@" + dbDigest,
		workerNode + " crictl pull registry.example:5000/team/db@" + dbDigest,
		controlPlaneNode + " crictl pull rollproof.test/orders@" + ordersDigest,
		workerNode + " crictl pull rollproof.test/orders@" + ordersDigest,
	}
	if d := cmp.Diff(wantCommands, commands()); d != "" {
		t.Errorf("the commands run in the nodes (-want +got):\n%s", d)
	}
}

func TestStoreFailures(t *testing.T) {
	const controlPlaneNode, workerNode = "rollproof-x-control-plane", "rollproof-x-worker"
	const fullDisk = ": fatal: no space left on device"
	for _, tc := range []struct {
		name string
		// setup returns the cluster, the binary and the images that Store is given.
		setup func(t *testing.T) (*cluster.Cluster, string, map[string]config.Image)
		fails func(node string, args []string) bool
		// text gives the exact text from the binary's path; when it is nil, the text begins
		// with prefix and ends with suffix.
		text           func(binary string) string
		prefix, suffix string
		commands       int
	}{
		{
			name: "the probe's binary is missing",
			setup: func(t *testing.T) (*cluster.Cluster, string, map[string]config.Image) {
				t.Helper()
				return archiveRegistry(t), filepath.Join(t.TempDir(), "rollproof"), nil
			},
			text: func(binary string) string {
				return "the probe's image: stat " + binary + ": no such file or directory"
			},
		},
		{
			name: "the run's registry refuses every request",
			setup: func(t *testing.T) (*cluster.Cluster, string, map[string]config.Image) {
				t.Helper()
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusForbidden)
				}))
				t.Cleanup(srv.Close)
				return &cluster.Cluster{PushRegistry: strings.TrimPrefix(srv.URL, "http://")}, probeBinary(t), nil
			},
			prefix: "the probe's image: ",
		},
		{
			name: "the control-plane node cannot pull the probe's image",
			setup: func(t *testing.T) (*cluster.Cluster, string, map[string]config.Image) {
				t.Helper()
				return archiveRegistry(t), probeBinary(t), nil
			},
			fails:    func(node string, _ []string) bool { return node == controlPlaneNode },
			prefix:   controlPlaneNode + " could not pull rollproof.test/rollproof@",
			suffix:   fullDisk,
			commands: 1,
		},
		{
			name: "an archive holds two images",
			setup: func(t *testing.T) (*cluster.Cluster, string, map[string]config.Image) {
				t.Helper()
				return archiveRegistry(t), probeBinary(t), map[string]config.Image{"orders": {Archive: archiveOf(t, 2)}}
			},
			text:     func(string) string { return "images.orders: the archive holds more than one image" },
			commands: 1,
		},
		{
			name: "the engine cannot save a local image",
			setup: func(t *testing.T) (*cluster.Cluster, string, map[string]config.Image) {
				t.Helper()
				script := filepath.Join(t.TempDir(), "engine")
				text := "#!/bin/sh\necho 'Error: no such image: orders:candidate'\nexit 1\n"
				if err := os.WriteFile(script, []byte(text), 0o700); err != nil {
					t.Fatal(err)
				}
				c := archiveRegistry(t)
				c.RunDir = t.TempDir()
				c.Engine = cluster.Engine{Binary: script}
				return c, probeBinary(t), map[string]config.Image{"orders": {Local: "orders:candidate"}}
			},
			text: func(string) string {
				return "images.orders: the engine could not save orders:candidate: Error: no such image: orders:candidate"
			},
			commands: 1,
		},
		{
			name: "a worker cannot pull an entry",
			setup: func(t *testing.T) (*cluster.Cluster, string, map[string]config.Image) {
				t.Helper()
				return archiveRegistry(t), probeBinary(t), map[string]config.Image{"orders": {Archive: archiveOf(t, 1)}}
			},
			fails:    func(node string, _ []string) bool { return node == workerNode },
			prefix:   workerNode + " could not pull rollproof.test/orders@",
			suffix:   fullDisk,
			commands: 3,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			commands := replaceNodes(t, []string{controlPlaneNode, workerNode}, tc.fails)
			c, bin, images := tc.setup(t)

			got, err := Store(t.Context(), c, bin, images, time.Minute)
			if err == nil {
				t.Fatal("Store gave no error")
			}
			cond := verdict.AsCondition(err)
			if cond.Code != verdict.ClusterFailed {
				t.Errorf("Store = %s: %q, want cluster-failed", cond.Code, cond.Text)
			}
			if tc.text != nil {
				if want := tc.text(bin); cond.Text != want {
					t.Errorf("text %q, want %q", cond.Text, want)
				}
			} else if !strings.HasPrefix(cond.Text, tc.prefix) || !strings.HasSuffix(cond.Text, tc.suffix) {
				t.Errorf("text %q, want one that begins %q and ends %q", cond.Text, tc.prefix, tc.suffix)
			}
			if n := len(commands()); n != tc.commands {
				t.Errorf("%d commands run in nodes, want %d: %q", n, tc.commands, commands())
			}
			if d := cmp.Diff(Stored{}, got); d != "" {
				t.Errorf("Stored (-want +got):\n%s", d)
			}
		})
	}
}
