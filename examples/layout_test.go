package examples

import (
	"bytes"
	"io/fs"
	"maps"
	"os"
	"slices"
	"testing"
)

// The two folders that a team copies with example 1 and with example 2. The
// second is a copy of the first.
const (
	workersBroker = "amqp-workers/broker"
	leaderBroker  = "amqp-leader/broker"
)

// The files of the broker's chart: Chart.yaml, values.yaml and two templates.
const brokerFiles = 4

// TestTheTwoBrokerChartsAreTheSame fails when the two broker folders differ
// in a file's name or in a byte, and when either holds fewer than four files.
func TestTheTwoBrokerChartsAreTheSame(t *testing.T) {
	workers := readFolder(t, workersBroker)
	leader := readFolder(t, leaderBroker)
	if !slices.Equal(names(workers), names(leader)) {
		t.Fatalf("%s holds %q and %s holds %q: the two broker folders must hold the same files, so make each change in both", workersBroker, names(workers), leaderBroker, names(leader))
	}
	for name, content := range workers {
		if !bytes.Equal(content, leader[name]) {
			t.Errorf("%s differs between %s and %s: the two broker folders must be equal byte for byte, so make each change in both", name, workersBroker, leaderBroker)
		}
	}
}

// readFolder reads every file below dir, keyed by its path relative to dir,
// and fails the test when dir cannot be read or holds fewer than four files.
func readFolder(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	root := os.DirFS(dir)
	files := map[string][]byte{}
	err := fs.WalkDir(root, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		content, err := fs.ReadFile(root, path)
		files[path] = content
		return err
	})
	if err != nil {
		t.Fatalf("read the broker's chart in %s: %v", dir, err)
	}
	if len(files) < brokerFiles {
		t.Fatalf("%s holds %d files, %q: the broker's chart has %d at least, Chart.yaml, values.yaml, templates/deployment.yaml and templates/service.yaml", dir, len(files), names(files), brokerFiles)
	}
	return files
}

// names is the paths of files in sorted order, so that two folders' lists
// compare item by item.
func names(files map[string][]byte) []string {
	return slices.Sorted(maps.Keys(files))
}
