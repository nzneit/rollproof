package msgprobe

import (
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestReadSettings(t *testing.T) {
	for _, c := range []struct {
		deadline, every string
		want            settings
		errHolds        []string // nil: no error
	}{
		{"5s", "", settings{5 * time.Second, 100 * time.Millisecond}, nil},
		{"8s", "250ms", settings{8 * time.Second, 250 * time.Millisecond}, nil},
		{"", "", settings{}, []string{"PROBE_DEADLINE", "required"}},
		{"5", "", settings{}, []string{"PROBE_DEADLINE", `"5"`, "5s"}}, // Review Focus 2
		{"0s", "", settings{}, []string{"PROBE_DEADLINE", "above 0"}},
		{"-1s", "", settings{}, []string{"PROBE_DEADLINE", "above 0"}},
		{"8001ms", "", settings{}, []string{"PROBE_DEADLINE", "8s", "10 s"}},
		{"5s", "0s", settings{}, []string{"PROBE_EVERY", "above 0"}},
		{"5s", "fast", settings{}, []string{"PROBE_EVERY", `"fast"`, "100ms"}},
	} {
		t.Run("PROBE_DEADLINE="+c.deadline+",PROBE_EVERY="+c.every, func(t *testing.T) {
			env := func(name string) string {
				switch name {
				case "PROBE_DEADLINE":
					return c.deadline
				case "PROBE_EVERY":
					return c.every
				}
				return ""
			}
			got, err := readSettings(env)
			if got != c.want {
				t.Errorf("readSettings gave %+v, want %+v", got, c.want)
			}
			switch {
			case c.errHolds == nil && err != nil:
				t.Errorf("readSettings gave the error %q, want none", err)
			case c.errHolds != nil && err == nil:
				t.Errorf("readSettings gave no error, want one that holds %q", c.errHolds)
			case err != nil:
				for _, part := range c.errHolds {
					if !strings.Contains(err.Error(), part) {
						t.Errorf("the error %q does not hold %q", err, part)
					}
				}
			}
		})
	}
}

func TestNewID(t *testing.T) {
	if got := newID("3fa9c2d1", 1); got != "3fa9c2d1-00000001" {
		t.Errorf(`newID("3fa9c2d1", 1) is %q, want "3fa9c2d1-00000001"`, got)
	}
	if a, b := newID("3fa9c2d1", 9), newID("3fa9c2d1", 10); a >= b {
		t.Errorf("newID of 9 is %q and of 10 is %q: they do not sort in the order of seq", a, b)
	}
	p := newPrefix()
	if !regexp.MustCompile(`^[0-9a-f]{8}$`).MatchString(p) {
		t.Errorf("newPrefix gave %q, want eight lower-case hexadecimal digits", p)
	}
	if q := newPrefix(); p == q {
		t.Errorf("newPrefix gave %q twice", p)
	}
}
