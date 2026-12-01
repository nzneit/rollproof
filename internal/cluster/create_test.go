//go:build linux

package cluster

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/version"
	k8sfake "k8s.io/client-go/kubernetes/fake"
	"k8s.io/client-go/kubernetes/scheme"
	k8stesting "k8s.io/client-go/testing"
	"k8s.io/client-go/tools/clientcmd"
	kindcluster "sigs.k8s.io/kind/pkg/cluster"
	"sigs.k8s.io/kind/pkg/cluster/nodes"

	"github.com/nzneit/rollproof/internal/config"
	"github.com/nzneit/rollproof/internal/verdict"
)

// missedLine returns the error of kind's Create when its wait for a node's log line ended, as
// proof p08 recorded it, marked with the attempt so that a test can tell the attempts apart.
func missedLine(attempt int) error {
	return fmt.Errorf(`could not find a log line that matches "Reached target .*Multi-User System.*|detected cgroup v1" (attempt %d)`, attempt)
}

// Step 3 of Create: kind's Create is made again only after a missed log line, at most four times
// in all, and each failed attempt is deleted before the next, also when the nodes are to be kept.
func TestCreateKindRetries(t *testing.T) {
	const name, kubeconfig = "rollproof-test-retry", "/tmp/rollproof-test-retry/kubeconfig"
	other := errors.New(`command "nerdctl run --name rollproof-test-retry-worker" failed with error: exit status 1`)
	for _, tc := range []struct {
		name             string
		results          []error // what each attempt of kind's Create returns, in order
		deleteErr        error   // what each delete of a failed attempt returns
		cancel           bool    // ctx ends while the first attempt runs
		creates, deletes int
		want             string   // the error's text; empty for none
		wantAny          []string // the texts of which the error's is one, in place of want when set
	}{
		{"the first attempt succeeds", []error{nil}, nil, false, 1, 0, "", nil},
		{"a missed line twice, then success", []error{missedLine(1), missedLine(2), nil}, nil, false, 3, 2, "", nil},
		{
			"a missed line four times",
			[]error{missedLine(1), missedLine(2), missedLine(3), missedLine(4), nil},
			nil, false, 4, 3,
			missedLine(4).Error(), nil,
		},
		{"another failure is not tried again", []error{other, nil}, nil, false, 1, 0, other.Error(), nil},
		{"another failure after a missed line", []error{missedLine(1), other, nil}, nil, false, 2, 1, other.Error(), nil},
		// The stub cancels ctx and returns at once, and untilDone may see either first.
		{
			"ctx has ended",
			[]error{missedLine(1), nil},
			nil, true, 1, 0, "",
			[]string{missedLine(1).Error(), context.Canceled.Error()},
		},
		{
			"the delete of a failed attempt fails",
			[]error{missedLine(1), nil},
			errors.New("exit status 1"), false, 1, 1,
			missedLine(1).Error() + "; delete the failed attempt 1: exit status 1", nil,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			oldCreate, oldDelete := kindCreate, kindDelete
			t.Cleanup(func() { kindCreate, kindDelete = oldCreate, oldDelete })
			var creates, deletes int
			kindCreate = func(_ *kindcluster.Provider, n string, options ...kindcluster.CreateOption) error {
				if creates == len(tc.results) {
					t.Errorf("attempt %d of kind's Create, want at most %d", creates+1, len(tc.results))
					return errors.New("an attempt too many")
				}
				if n != name || len(options) != 1 {
					t.Errorf("kind's Create(%q, %d options), want (%q, 1 option)", n, len(options), name)
				}
				err := tc.results[creates]
				creates++
				if tc.cancel {
					cancel()
				}
				return err
			}
			kindDelete = func(_ *kindcluster.Provider, n, k string) error {
				deletes++
				if n != name || k != kubeconfig {
					t.Errorf("kind's Delete(%q, %q), want (%q, %q)", n, k, name, kubeconfig)
				}
				return tc.deleteErr
			}

			// The option to keep the nodes does not stop the delete of a failed attempt.
			err := createKind(ctx, nil, name, kubeconfig, kindcluster.CreateWithRetain(true))
			if creates != tc.creates || deletes != tc.deletes {
				t.Errorf("%d attempts and %d deletes, want %d and %d", creates, deletes, tc.creates, tc.deletes)
			}
			if tc.wantAny != nil {
				if err == nil || !slices.Contains(tc.wantAny, err.Error()) {
					t.Errorf("error %v, want one of %q", err, tc.wantAny)
				}
				return
			}
			if tc.want == "" {
				if err != nil {
					t.Errorf("createKind: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("createKind gave no error, want %q", tc.want)
			}
			if err.Error() != tc.want {
				t.Errorf("error %q, want %q", err, tc.want)
			}
		})
	}
}

// Step 6 of Create: the wait for the nodes counts limits.timeout from its own start, so a cluster
// whose creation was slow does not shorten it.
func TestWaitReadyCountsItsOwnLimit(t *testing.T) {
	const limit = 1500 * time.Millisecond
	start := time.Now()
	err := waitReady(context.Background(), k8sfake.NewClientset(), 1, limit)
	took := time.Since(start)
	if err == nil {
		t.Fatal("waitReady gave no error")
	}
	if !strings.Contains(err.Error(), "at the deadline 0 of 1 nodes were Ready") {
		t.Errorf("error %q, want it to give the counts at the deadline", err)
	}
	if took < limit || took >= 3*time.Second {
		t.Errorf("waitReady took %v, want at least %v and less than 3s", took, limit)
	}
}

// Step 7 of Create: a namespace that exists already, such as default, counts as made; any other
// failure is the step's.
func TestEnsureNamespaces(t *testing.T) {
	ctx := context.Background()
	client := k8sfake.NewClientset(&corev1.Namespace{Name: "default"})
	if err := ensureNamespaces(ctx, client, ProbeNamespace, "default"); err != nil {
		t.Fatalf("ensureNamespaces(%s, default): %v", ProbeNamespace, err)
	}
	for _, name := range []string{ProbeNamespace, "default"} {
		if _, err := client.CoreV1().Namespaces().Get(ctx, name, metav1.GetOptions{}); err != nil {
			t.Errorf("namespace %s: %v", name, err)
		}
	}

	refused := k8sfake.NewClientset()
	refused.PrependReactor("create", "namespaces", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, errors.New("the server is shutting down")
	})
	if err := ensureNamespaces(ctx, refused, ProbeNamespace); err == nil {
		t.Error("ensureNamespaces gave no error when the server refused the create")
	}
}

// Kept names what a kept cluster holds: its kubeconfig file and that file's context, kind's context
// name before Create set one, and no path when kind wrote no file.
func TestKept(t *testing.T) {
	dir := t.TempDir()
	c := &Cluster{Name: "rollproof-test-kept", RunDir: dir, Kubeconfig: filepath.Join(dir, "kubeconfig")}
	if got, want := c.Kept(), "the cluster is kept, and kind wrote no kubeconfig file"; got != want {
		t.Errorf("Kept() = %q, want %q", got, want)
	}
	if err := os.WriteFile(c.Kubeconfig, []byte("apiVersion: v1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, want := c.Kept(), "the cluster is kept: kubeconfig "+c.Kubeconfig+", context kind-rollproof-test-kept"; got != want {
		t.Errorf("Kept() = %q, want %q", got, want)
	}
	c.Context = "kind-rollproof-test-kept-app"
	if got, want := c.Kept(), "the cluster is kept: kubeconfig "+c.Kubeconfig+", context kind-rollproof-test-kept-app"; got != want {
		t.Errorf("Kept() = %q, want %q", got, want)
	}
}

// Create hands the engine's pull the node image by nodeImageName's name, so that kind's own check
// finds the image that was pulled, and the pull's failure is the step's.
func TestCreatePullsTheNodeImageByTheEnginesName(t *testing.T) {
	const digest = "@sha256:44e222ee2132dab25ff87301682f89eb82c7880ea3a1bf543bfe9708fd08d67d"
	for _, tc := range []struct {
		name   string
		engine string
		named  string // Spec.NodeImage
		want   string // what the pull of the node image is given
	}{
		{"podman, no node image", "podman", "", podmanName(DefaultNodeImage())},
		{
			"podman, a node image with a digest", "podman", "kindest/node:v1.34.11" + digest,
			"docker.io/kindest/node" + digest,
		},
		{"nerdctl, no node image", "nerdctl", "", DefaultNodeImage()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fakeEngineOnPath(t, tc.engine)
			oldDelete, oldPull := kindDelete, pullImage
			t.Cleanup(func() { kindDelete, pullImage = oldDelete, oldPull })
			kindDelete = func(*kindcluster.Provider, string, string) error { return nil }
			var pulled string
			pullImage = func(_ Engine, _ context.Context, image string, _ time.Duration) error {
				pulled = image
				return errors.New("stop here")
			}
			s := Spec{
				Name:      "rollproof-test-unit",
				RunDir:    filepath.Join(t.TempDir(), "rollproof-test-unit"),
				Workers:   1,
				Namespace: "app",
				Timeout:   time.Minute,
				NodeImage: tc.named,
			}

			_, err := Create(context.Background(), s, Engine{Binary: tc.engine})
			c := verdict.AsCondition(err)
			if want := "pull the node image: stop here"; c.Code != verdict.ClusterFailed || c.Text != want {
				t.Errorf("Create = %s: %q\nwant cluster-failed: %q", c.Code, c.Text, want)
			}
			if pulled != tc.want {
				t.Errorf("the pull of the node image was given %q, want %q", pulled, tc.want)
			}
		})
	}
}

// Create's failure texts, with kind's Create and Delete replaced and an engine command that does
// not exist (which remove reads as a registry container that is gone): each reason stays on one
// line, and a clean-up that fails says that parts of the run may be left behind.
func TestCreateFailureTexts(t *testing.T) {
	const name = "rollproof-test-unit"
	gone := errors.New("the engine is gone")
	pullFailed := errors.New("docker.io/kindest/node:v0@sha256:0 could not be pulled within 1m0s")
	for _, tc := range []struct {
		name            string
		setup           func(t *testing.T, runDir string)
		keep            bool    // Spec.Keep
		writeKubeconfig bool    // what kind's Create writes before it fails
		creates         []error // what each attempt of kind's Create returns, in order
		deletes         []error // what each call of kind's Delete returns, in order: step 1's first
		pull            error   // what the pull of the node image returns
		pullAfterRunDir bool    // the pull of the node image checks that the run's folder exists when it is called
		wantImage       string  // what the pull of the node image is given, when not empty
		evidence        bool    // Spec.Evidence writes into a folder of its own
		collectErr      error   // what kind's log collection returns
		want            func(runDir string) string
		joined          error // an error that the returned error holds beside the Condition, for the log
	}{
		{
			name:    "the clean-up after a failed step fails",
			creates: []error{errors.New("exit status 125")},
			deletes: []error{nil, gone},
			want: func(string) string {
				return "create the kind cluster: exit status 125" + inotifyHint + LeftBehind
			},
			joined: gone,
		},
		{
			name:            "a kept failure after kind's creation began",
			keep:            true,
			writeKubeconfig: true,
			creates:         []error{errors.New("exit status 125")},
			deletes:         []error{nil}, // step 1's removal of leftovers
			want: func(runDir string) string {
				return "create the kind cluster: exit status 125" + inotifyHint + ". The cluster is kept: kubeconfig " +
					filepath.Join(runDir, "kubeconfig") + ", context kind-" + name
			},
		},
		{
			name:            "the logs cannot be collected, and the cluster is kept",
			keep:            true,
			writeKubeconfig: true,
			creates:         []error{errors.New("exit status 125")},
			deletes:         []error{nil}, // step 1's removal of leftovers
			evidence:        true,
			collectErr:      errors.New("no nodes"),
			want: func(runDir string) string {
				return "create the kind cluster: exit status 125" + inotifyHint + LogsNotCollected +
					"no nodes. The cluster is kept: kubeconfig " + filepath.Join(runDir, "kubeconfig") +
					", context kind-" + name
			},
		},
		{
			name:    "the delete of a failed attempt fails",
			creates: []error{missedLine(1)},
			deletes: []error{nil, errors.New("exit status 1"), nil},
			want: func(string) string {
				return "create the kind cluster: " + missedLine(1).Error() + "; delete the failed attempt 1: exit status 1" + inotifyHint
			},
		},
		{
			name:            "the node image's pull fails",
			pull:            pullFailed,
			pullAfterRunDir: true,
			deletes:         []error{nil, nil},
			wantImage:       DefaultNodeImage(),
			want: func(string) string {
				return "pull the node image: " + pullFailed.Error()
			},
		},
		{
			name: "two removals of leftovers fail",
			setup: func(t *testing.T, runDir string) {
				t.Helper()
				if err := os.MkdirAll(filepath.Join(runDir, "kubeconfig.lock", "x"), 0o700); err != nil {
					t.Fatal(err)
				}
			},
			deletes: []error{gone},
			want: func(runDir string) string {
				return "remove leftovers: remove " + filepath.Join(runDir, "kubeconfig.lock") + ": directory not empty; delete the kind cluster " + name + ": the engine is gone"
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			oldCreate, oldDelete := kindCreate, kindDelete
			t.Cleanup(func() { kindCreate, kindDelete = oldCreate, oldDelete })
			var creates, deletes int
			runDir := filepath.Join(t.TempDir(), name)
			kindCreate = func(*kindcluster.Provider, string, ...kindcluster.CreateOption) error {
				if creates == len(tc.creates) {
					t.Errorf("attempt %d of kind's Create, want %d", creates+1, len(tc.creates))
					return errors.New("an attempt too many")
				}
				creates++
				if tc.writeKubeconfig {
					if err := os.WriteFile(filepath.Join(runDir, "kubeconfig"), []byte("apiVersion: v1\n"), 0o600); err != nil {
						t.Errorf("write the kubeconfig: %v", err)
						return err
					}
				}
				return tc.creates[creates-1]
			}
			kindDelete = func(*kindcluster.Provider, string, string) error {
				if deletes == len(tc.deletes) {
					t.Errorf("delete %d of kind's Delete, want %d", deletes+1, len(tc.deletes))
					return errors.New("a delete too many")
				}
				deletes++
				return tc.deletes[deletes-1]
			}
			oldPull := pullImage
			t.Cleanup(func() { pullImage = oldPull })
			oldCollect := kindCollectLogs
			t.Cleanup(func() { kindCollectLogs = oldCollect })
			kindCollectLogs = func(*kindcluster.Provider, string, string) error { return tc.collectErr }
			var pulledImage string
			var pulledLimit time.Duration
			pullImage = func(_ Engine, _ context.Context, image string, limit time.Duration) error {
				pulledImage, pulledLimit = image, limit
				if tc.pullAfterRunDir {
					if _, err := os.Stat(runDir); err != nil {
						t.Errorf("the pull of the node image was asked for before the run's folder was made: %v", err)
					}
				}
				return tc.pull
			}
			if tc.setup != nil {
				tc.setup(t, runDir)
			}
			s := Spec{Name: name, RunDir: runDir, Workers: 1, Namespace: "app", Timeout: time.Minute, Keep: tc.keep}
			if tc.evidence {
				s.Evidence = evidenceDir(t.TempDir())
			}

			_, err := Create(context.Background(), s, Engine{Binary: "rollproof-test-no-such-engine"})
			if err == nil {
				t.Fatal("Create gave no error")
			}
			c := verdict.AsCondition(err)
			if c.Code != verdict.ClusterFailed || c.Text != tc.want(runDir) {
				t.Errorf("Create = %s: %q\nwant cluster-failed: %q", c.Code, c.Text, tc.want(runDir))
			}
			if strings.Contains(c.Text, "\n") {
				t.Errorf("the reason spans lines: %q", c.Text)
			}
			if tc.joined != nil && !errors.Is(err, tc.joined) {
				t.Errorf("the error %q does not hold %q", err, tc.joined)
			}
			if creates != len(tc.creates) || deletes != len(tc.deletes) {
				t.Errorf("%d creates and %d deletes, want %d and %d", creates, deletes, len(tc.creates), len(tc.deletes))
			}
			if tc.wantImage != "" && (pulledImage != tc.wantImage || pulledLimit != time.Minute) {
				t.Errorf("the pull of the node image was given %q and %v, want %q and %v", pulledImage, pulledLimit, tc.wantImage, time.Minute)
			}
		})
	}
}

// Decision 9: the credentials file is in the run's folder, mode 0600, when kind's Create is
// called, so that kind can mount it into every node; a failure removes it with the folder. With
// no credentials there is no file.
func TestCreateWritesTheCredentialsFileBeforeKind(t *testing.T) {
	const name = "rollproof-test-unit"
	for _, tc := range []struct {
		name       string
		registries []config.Registry
		wantFile   bool
	}{
		{"an entry with credentials", []config.Registry{{Host: "registry.example", Username: "ci", Password: "pw"}}, true},
		{"no entry with credentials", []config.Registry{{Host: "registry.example", Mirror: "mirror.corp.example/registry-example"}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			oldCreate, oldDelete, oldPull, oldCollect := kindCreate, kindDelete, pullImage, kindCollectLogs
			t.Cleanup(func() { kindCreate, kindDelete, pullImage, kindCollectLogs = oldCreate, oldDelete, oldPull, oldCollect })
			runDir := filepath.Join(t.TempDir(), name)
			s := Spec{Name: name, RunDir: runDir, Workers: 1, Namespace: "app", Timeout: time.Minute, Registries: tc.registries}
			path := filepath.Join(runDir, "node-credentials.json")
			creates := 0
			kindCreate = func(*kindcluster.Provider, string, ...kindcluster.CreateOption) error {
				creates++
				b, err := os.ReadFile(path)
				switch {
				case !tc.wantFile:
					if !errors.Is(err, fs.ErrNotExist) {
						t.Errorf("kind's Create found %s (%v), want no such file", path, err)
					}
				case err != nil:
					t.Errorf("kind's Create could not read the credentials file: %v", err)
				default:
					if want, err := Credentials(s.Registries); err != nil {
						t.Errorf("Credentials: %v", err)
					} else if !bytes.Equal(b, want) {
						t.Errorf("the credentials file holds %q, want %q", b, want)
					}
					if fi, err := os.Stat(path); err != nil {
						t.Errorf("the credentials file's mode could not be read: %v", err)
					} else if perm := fi.Mode().Perm(); perm != 0o600 {
						t.Errorf("the credentials file's mode is %v, want 0600", perm)
					}
				}
				return errors.New("exit status 125")
			}
			kindDelete = func(*kindcluster.Provider, string, string) error { return nil }
			pullImage = func(Engine, context.Context, string, time.Duration) error { return nil }
			kindCollectLogs = func(*kindcluster.Provider, string, string) error { return nil }

			_, err := Create(context.Background(), s, Engine{Binary: "rollproof-test-no-such-engine"})
			if creates != 1 {
				t.Errorf("%d attempts of kind's Create, want 1", creates)
			}
			c := verdict.AsCondition(err)
			if want := "create the kind cluster: exit status 125" + inotifyHint; c.Code != verdict.ClusterFailed || c.Text != want {
				t.Errorf("Create = %s: %q\nwant cluster-failed: %q", c.Code, c.Text, want)
			}
			if _, err := os.Stat(runDir); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("the run's folder is left after the failure: %v", err)
			}
		})
	}
}

// What a node said when it refused a setting goes into a reason on one line.
func TestOneLine(t *testing.T) {
	for _, c := range []struct{ name, in, want string }{
		{"nothing said", "", ""},
		{"one line with a line end", "sysctl: permission denied on key \"net.netfilter.x\"\n", "sysctl: permission denied on key \"net.netfilter.x\""},
		{"two lines", "sysctl: cannot stat /proc/sys/net/x:\n  No such file or directory\n", "sysctl: cannot stat /proc/sys/net/x: No such file or directory"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := oneLine([]byte(c.in)); got != c.want {
				t.Errorf("oneLine(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

// kubeconfigText returns a kubeconfig as kind writes one, with one cluster at server, one user and
// one context, all named context, which is the current one.
func kubeconfigText(server, context string) string {
	return "apiVersion: v1\n" +
		"kind: Config\n" +
		"clusters:\n" +
		"- cluster:\n" +
		"    server: " + server + "\n" +
		"  name: " + context + "\n" +
		"contexts:\n" +
		"- context:\n" +
		"    cluster: " + context + "\n" +
		"    user: " + context + "\n" +
		"  name: " + context + "\n" +
		"current-context: " + context + "\n" +
		"preferences: {}\n" +
		"users:\n" +
		"- name: " + context + "\n" +
		"  user: {}\n"
}

// readyAPIServer is the API server of a ready cluster: each node of nodeNames is Ready, coredns has
// 2 of its 2 replicas available, the create of a namespace is answered 201, and the version is
// v1.34.11. Any other path gets 404. It returns its URL and a function that gives the namespaces
// created, in order.
func readyAPIServer(t *testing.T, nodeNames ...string) (string, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var created []string
	answer := func(w http.ResponseWriter, status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(v); err != nil {
			t.Errorf("the API server's answer: %v", err)
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /api/v1/nodes":
			list := &corev1.NodeList{Kind: "NodeList", APIVersion: "v1"}
			for _, name := range nodeNames {
				list.Items = append(list.Items, corev1.Node{
					Name: name,
					Status: corev1.NodeStatus{
						Conditions: []corev1.NodeCondition{{Type: corev1.NodeReady, Status: corev1.ConditionTrue}},
					},
				})
			}
			answer(w, http.StatusOK, list)
		case "GET /apis/apps/v1/namespaces/kube-system/deployments/coredns":
			answer(w, http.StatusOK, &appsv1.Deployment{
				Kind: "Deployment", APIVersion: "apps/v1",
				Name: "coredns", Namespace: "kube-system",
				Spec:   appsv1.DeploymentSpec{Replicas: new(int32(2))},
				Status: appsv1.DeploymentStatus{Replicas: 2, AvailableReplicas: 2},
			})
		case "POST /api/v1/namespaces":
			// The client sends the namespace as protobuf, which its own scheme reads.
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("read the namespace's create: %v", err)
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			obj, _, err := scheme.Codecs.UniversalDeserializer().Decode(body, nil, nil)
			if err != nil {
				t.Errorf("decode the namespace's create: %v", err)
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			ns, ok := obj.(*corev1.Namespace)
			if !ok {
				t.Errorf("the create of a namespace sent a %T", obj)
				http.Error(w, "not a namespace", http.StatusBadRequest)
				return
			}
			mu.Lock()
			created = append(created, ns.Name)
			mu.Unlock()
			ns.Kind, ns.APIVersion = "Namespace", "v1"
			answer(w, http.StatusCreated, ns)
		case "GET /version":
			answer(w, http.StatusOK, &version.Info{GitVersion: "v1.34.11"})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(created)
	}
}

// serveRegistryWhenRun stands for the registry's container. It reads the fake engine's log every
// 10 ms until the log holds the port that the engine's run line published; it then listens on that
// port and answers 200 to every request until the test ends. It returns a function that gives the
// port, or "" before the run.
func serveRegistryWhenRun(t *testing.T, log string) func() string {
	t.Helper()
	published := regexp.MustCompile(`-p 127\.0\.0\.1:([0-9]+):5000 `)
	var mu sync.Mutex
	port := ""
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		tick := time.NewTicker(10 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
			}
			b, err := os.ReadFile(log)
			if errors.Is(err, fs.ErrNotExist) {
				continue // the engine has not been called yet
			}
			if err != nil {
				t.Errorf("read the fake engine's log: %v", err)
				return
			}
			m := published.FindSubmatch(b)
			if m == nil {
				continue
			}
			ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:"+string(m[1]))
			if err != nil {
				t.Errorf("listen on the registry's port: %v", err)
				return
			}
			srv := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
			srv.Listener.Close() //nolint:errcheck // the listener that httptest made is never used; a close error changes no assertion
			srv.Listener = ln
			srv.Start()
			mu.Lock()
			port = string(m[1])
			mu.Unlock()
			<-done
			srv.Close()
			return
		}
	})
	t.Cleanup(func() {
		close(done)
		wg.Wait()
	})
	return func() string {
		mu.Lock()
		defer mu.Unlock()
		return port
	}
}

// createFakes are the stand-ins of a Create that needs no cluster: its Spec and Engine, the fake
// engine's log, the registry's port, the namespaces the API server made, and the files written
// into the nodes, by "NODE PATH".
type createFakes struct {
	spec    Spec
	engine  Engine
	log     string
	port    func() string
	created func() []string
	mu      sync.Mutex
	written map[string]string
}

// newCreateFakes replaces kind's seams for the cluster rollproof-test-unit until the test ends.
// kind's Create writes a kubeconfig for the ready API server into the run's folder, with mode
// 0644; kind lists the worker before the control-plane node; kind's Delete succeeds; and each
// node's file is recorded in written. The fake engine answers inspect with the address 10.89.0.7
// on the network kind, then runs engineBody.
func newCreateFakes(t *testing.T, engineBody string) *createFakes {
	t.Helper()
	const name = "rollproof-test-unit"
	replaceKindSeams(t)
	inspect := `if [ "$1" = inspect ]; then printf '%s\n' '[{"NetworkSettings":{"Networks":{"kind":{"IPAddress":"10.89.0.7"}}}}]'; fi` + "\n"
	script, log := fakeEngine(t, inspect+engineBody)
	api, created := readyAPIServer(t, name+"-control-plane", name+"-worker")
	f := &createFakes{
		spec: Spec{
			Name: name, RunDir: filepath.Join(t.TempDir(), name), Workers: 1, Namespace: "app",
			Timeout:    30 * time.Second,
			Registries: []config.Registry{{Host: "registry.example", Username: "ci", Password: "pw"}},
			AsHosts:    []string{"registry.example"},
		},
		engine:  Engine{Binary: script},
		log:     log,
		port:    serveRegistryWhenRun(t, log),
		created: created,
		written: map[string]string{},
	}
	kindCreate = func(_ *kindcluster.Provider, n string, _ ...kindcluster.CreateOption) error {
		return os.WriteFile(filepath.Join(f.spec.RunDir, "kubeconfig"), []byte(kubeconfigText(api, "kind-"+n)), 0o644)
	}
	kindListNodes = func(*kindcluster.Provider, string) ([]nodes.Node, error) {
		return []nodes.Node{fakeNode{name + "-worker", "worker"}, fakeNode{name + "-control-plane", "control-plane"}}, nil
	}
	kindDelete = func(*kindcluster.Provider, string, string) error { return nil }
	writeNodeFile = func(n nodes.Node, path, text string) error {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.written[n.String()+" "+path] = text
		return nil
	}
	return f
}

func TestCreateReturnsTheReadyCluster(t *testing.T) {
	f := newCreateFakes(t, "")
	got, err := Create(t.Context(), f.spec, f.engine)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.provider == nil {
		t.Error("the cluster has no kind provider")
	}
	const controlPlane, worker = "rollproof-test-unit-control-plane", "rollproof-test-unit-worker"
	if names, want := got.Nodes(), []string{controlPlane, worker}; !slices.Equal(names, want) {
		t.Errorf("Nodes() = %q, want %q", names, want)
	}
	port := f.port()
	if port == "" {
		t.Fatal("the engine was not asked to run the registry")
	}
	rest := *got
	rest.provider, rest.nodes = nil, nil
	want := Cluster{
		Name:              f.spec.Name,
		RunDir:            f.spec.RunDir,
		Kubeconfig:        filepath.Join(f.spec.RunDir, "kubeconfig"),
		Context:           "kind-rollproof-test-unit",
		Engine:            f.engine,
		PushRegistry:      "127.0.0.1:" + port,
		NodeRegistry:      "10.89.0.7:5000",
		KubernetesVersion: "v1.34.11",
		NodeImage:         DefaultNodeImage(),
		Workers:           1,
	}
	if !reflect.DeepEqual(rest, want) {
		t.Errorf("the cluster is %+v, want %+v", rest, want)
	}

	run := "[host.\"http://10.89.0.7:5000\"]\n  capabilities = [\"pull\"]\n"
	wantFiles := map[string]string{
		controlPlane + " /etc/containerd/certs.d/registry.example/hosts.toml": run,
		controlPlane + " /etc/containerd/certs.d/rollproof.test/hosts.toml":   run,
		worker + " /etc/containerd/certs.d/registry.example/hosts.toml":       run,
		worker + " /etc/containerd/certs.d/rollproof.test/hosts.toml":         run,
	}
	f.mu.Lock()
	written := maps.Clone(f.written)
	f.mu.Unlock()
	if !maps.Equal(written, wantFiles) {
		t.Errorf("the nodes' files are %q, want %q", written, wantFiles)
	}

	if names, want := f.created(), []string{ProbeNamespace, "app"}; !slices.Equal(names, want) {
		t.Errorf("the namespaces made are %q, want %q", names, want)
	}
	cfg, err := clientcmd.LoadFromFile(got.Kubeconfig)
	if err != nil {
		t.Fatal(err)
	}
	if c, ok := cfg.Contexts["kind-rollproof-test-unit"]; !ok || c.Namespace != "app" {
		t.Errorf("the kubeconfig's context kind-rollproof-test-unit is %+v, want the namespace app", c)
	}
	for _, path := range []string{got.Kubeconfig, filepath.Join(f.spec.RunDir, "node-credentials.json")} {
		fi, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if perm := fi.Mode().Perm(); perm != 0o600 {
			t.Errorf("%s has mode %v, want 0600", path, perm)
		}
	}
	wantRun := "run -d --name rollproof-test-unit-registry --network kind -p 127.0.0.1:" + port + ":5000 " + DefaultRegistryImage
	if calls := engineCalls(t, f.log); !hasCall(calls, wantRun) {
		t.Errorf("the engine's calls %q, want them to hold %q", calls, wantRun)
	}
}

func TestCreateRefusesANameWithoutThePrefix(t *testing.T) {
	replaceKindSeams(t)
	kindDelete = func(*kindcluster.Provider, string, string) error {
		t.Error("kind's Delete was called")
		return nil
	}
	script, log := fakeEngine(t, "")
	runDir := filepath.Join(t.TempDir(), "other")
	if err := os.Mkdir(runDir, 0o700); err != nil {
		t.Fatal(err)
	}
	kept := filepath.Join(runDir, "kept")
	if err := os.WriteFile(kept, []byte("kept\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := Spec{Name: "other", RunDir: runDir, Workers: 1, Namespace: "app", Timeout: 30 * time.Second}

	_, err := Create(t.Context(), s, Engine{Binary: script})
	if err == nil {
		t.Fatal("Create gave no error")
	}
	want := verdict.Condition{Code: verdict.InternalError, Text: "refused to remove a cluster whose name does not start with rollproof-"}
	if got := verdict.AsCondition(err); got != want {
		t.Errorf("Create = %s: %q\nwant %s: %q", got.Code, got.Text, want.Code, want.Text)
	}
	if _, err := os.Stat(kept); err != nil {
		t.Errorf("the file in the folder named after the cluster: %v, want it to stay", err)
	}
	if _, err := os.Stat(log); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the fake engine's log: %v, want none, as the engine is never called", err)
	}
}

func TestCreateFailsAtAStepAfterKind(t *testing.T) {
	for _, tc := range []struct {
		name, engineBody string
		nodeImage        string // Spec.NodeImage
		writeErr         error  // what writing a node's file returns
		prefix, suffix   string // of the failure's text
	}{
		{
			name:       "the registry's container",
			engineBody: `if [ "$1" = run ]; then echo 'Error: port is already allocated'; exit 125; fi` + "\n",
			prefix:     "start the registry: ",
			suffix:     ": exit status 125: Error: port is already allocated",
		},
		{
			name:     "a node's file",
			writeErr: errors.New("no space left on device"),
			prefix:   "write the node settings: node rollproof-test-unit-worker: no space left on device",
		},
		{
			name:       "the node image's digest",
			engineBody: `if [ "$1 $2" = "image inspect" ]; then echo '[]'; fi` + "\n",
			nodeImage:  "kindest/node:v1.34.11",
			prefix:     "read the versions: the engine lists no digest for the node image",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCreateFakes(t, tc.engineBody)
			f.spec.NodeImage = tc.nodeImage
			var deletes atomic.Int32
			kindDelete = func(*kindcluster.Provider, string, string) error {
				deletes.Add(1)
				return nil
			}
			if tc.writeErr != nil {
				writeNodeFile = func(nodes.Node, string, string) error { return tc.writeErr }
			}

			_, err := Create(t.Context(), f.spec, f.engine)
			if err == nil {
				t.Fatal("Create gave no error")
			}
			c := verdict.AsCondition(err)
			if c.Code != verdict.ClusterFailed || !strings.HasPrefix(c.Text, tc.prefix) || !strings.HasSuffix(c.Text, tc.suffix) {
				t.Errorf("Create = %s: %q\nwant cluster-failed, beginning %q and ending %q", c.Code, c.Text, tc.prefix, tc.suffix)
			}
			if n := deletes.Load(); n != 2 {
				t.Errorf("kind's Delete was called %d times, want 2 (the leftovers' and the clean-up's)", n)
			}
			if _, err := os.Stat(f.spec.RunDir); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("the run's folder: %v, want it gone", err)
			}
		})
	}
}

func TestWriteRegistryFiles(t *testing.T) {
	regs := []config.Registry{
		{Host: "registry.example", CA: "/etc/corp/ca.pem", Mirror: "mirror.corp.example/registry-example"},
		{Host: "docker.io", Username: "ci", Password: "pw"},
		{Host: "quay.io", Username: "ci", Password: "pw"},
	}
	cas := [][]byte{[]byte("CORP CA\n"), nil, nil}
	asHosts := []string{"docker.io", "ghcr.io"}
	node := fakeNode{"rollproof-test-unit-worker", "worker"}
	const (
		ca            = "/etc/containerd/certs.d/registry.example/ca.pem"
		registryHosts = "/etc/containerd/certs.d/registry.example/hosts.toml"
		dockerHosts   = "/etc/containerd/certs.d/docker.io/hosts.toml"
		ghcrHosts     = "/etc/containerd/certs.d/ghcr.io/hosts.toml"
	)
	type file struct{ node, path, text string }

	t.Run("every file in order", func(t *testing.T) {
		replaceKindSeams(t)
		var files []file
		writeNodeFile = func(n nodes.Node, path, text string) error {
			files = append(files, file{n.String(), path, text})
			return nil
		}
		if err := writeRegistryFiles(node, regs, cas, asHosts, "10.89.0.5:5000"); err != nil {
			t.Fatalf("writeRegistryFiles: %v", err)
		}
		run := "[host.\"http://10.89.0.5:5000\"]\n  capabilities = [\"pull\"]\n"
		want := []file{
			{node.name, ca, "CORP CA\n"},
			{node.name, registryHosts, "server = \"https://mirror.corp.example/registry-example\"\nca = \"/etc/containerd/certs.d/registry.example/ca.pem\"\n"},
			{node.name, dockerHosts, run},
			{node.name, ghcrHosts, run},
		}
		if !slices.Equal(files, want) {
			t.Errorf("the files written are %q, want %q", files, want)
		}
	})

	order := []string{ca, registryHosts, dockerHosts, ghcrHosts}
	for _, failAt := range []string{ca, dockerHosts} {
		t.Run("a file that cannot be written: "+failAt, func(t *testing.T) {
			replaceKindSeams(t)
			failure := errors.New("no space left on device")
			var paths []string
			writeNodeFile = func(_ nodes.Node, path, _ string) error {
				paths = append(paths, path)
				if path == failAt {
					return failure
				}
				return nil
			}
			err := writeRegistryFiles(node, regs, cas, asHosts, "10.89.0.5:5000")
			if !errors.Is(err, failure) {
				t.Errorf("writeRegistryFiles = %v, want %v", err, failure)
			}
			if want := order[:slices.Index(order, failAt)+1]; !slices.Equal(paths, want) {
				t.Errorf("the files written are %q, want %q", paths, want)
			}
		})
	}
}

func TestSetNamespace(t *testing.T) {
	const kindContext = "kind-rollproof-test-unit"
	dir := t.TempDir()
	path := filepath.Join(dir, "kubeconfig")
	if err := os.WriteFile(path, []byte(kubeconfigText("https://127.0.0.1:6443", kindContext)), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := setNamespace(path, "app")
	if err != nil || got != kindContext {
		t.Fatalf("setNamespace = %q, %v; want %q, nil", got, err, kindContext)
	}
	cfg, err := clientcmd.LoadFromFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if c, ok := cfg.Contexts[kindContext]; !ok || c.Namespace != "app" || c.Cluster != kindContext {
		t.Errorf("the context %s is %+v, want the namespace app on the cluster %s", kindContext, c, kindContext)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := fi.Mode().Perm(); perm != 0o600 {
		t.Errorf("the kubeconfig has mode %v, want 0600", perm)
	}

	if _, err := setNamespace(filepath.Join(dir, "missing"), "app"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("setNamespace of a missing file = %v, want an error that wraps fs.ErrNotExist", err)
	}

	gone := filepath.Join(dir, "gone")
	text := strings.Replace(kubeconfigText("https://127.0.0.1:6443", kindContext), "current-context: "+kindContext, "current-context: gone", 1)
	if err := os.WriteFile(gone, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := setNamespace(gone, "app"); err == nil || err.Error() != "the kubeconfig has no current context" {
		t.Errorf("setNamespace of a kubeconfig whose current context is gone = %v, want the kubeconfig has no current context", err)
	}
}
