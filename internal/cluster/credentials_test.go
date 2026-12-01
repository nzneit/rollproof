package cluster

import (
	"testing"

	"github.com/nzneit/rollproof/internal/config"
)

func TestCredentialsGolden(t *testing.T) {
	regs := []config.Registry{
		{Host: "registry.example", Username: "ci2", Password: "pw2"},
		{Host: "docker.io", Username: "ci", Password: "pw1"},
		{Host: "mirror-only.example", Mirror: "mirror.corp.example/x"},
	}
	b, err := Credentials(regs)
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "credentials.golden.json", b)

	if got, err := Credentials(nil); got != nil || err != nil {
		t.Errorf("Credentials(nil) = %q, %v, want nil, nil", got, err)
	}
	if got, err := Credentials(regs[2:]); got != nil || err != nil {
		t.Errorf("Credentials of an entry without credentials = %q, %v, want nil, nil", got, err)
	}
}
