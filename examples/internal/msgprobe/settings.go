package msgprobe

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// The tool gives a custom probe 10 s to stop, and every message in flight
// needs its line before then.
const maxDeadline = 8 * time.Second

// The core's two settings. deadline is how long the system may take to
// handle a message: above 0, and 8 s at most. every is the time from one
// send to the next, above 0.
type settings struct {
	deadline, every time.Duration
}

// Reads PROBE_DEADLINE, which is required, and PROBE_EVERY, 100ms when it
// is empty. An error names the variable, quotes its value and shows the
// form that it takes. For a deadline above 8 s it names the tool's 10 s.
func readSettings(env func(string) string) (settings, error) {
	raw := env("PROBE_DEADLINE")
	if raw == "" {
		return settings{}, errors.New(`PROBE_DEADLINE is "", and it is required: set it to a duration, such as 5s`)
	}
	deadline, err := parsePositive("PROBE_DEADLINE", raw, "5s")
	if err != nil {
		return settings{}, err
	}
	if deadline > maxDeadline {
		return settings{}, fmt.Errorf("PROBE_DEADLINE is %q, which is above 8s: the tool gives a custom probe 10 s to stop, so the deadline is 8s at most", raw)
	}
	every := 100 * time.Millisecond
	if raw := env("PROBE_EVERY"); raw != "" {
		every, err = parsePositive("PROBE_EVERY", raw, "100ms")
		if err != nil {
			return settings{}, err
		}
	}
	return settings{deadline: deadline, every: every}, nil
}

// parsePositive reads raw, the value of the variable name, as a duration
// above 0. Its error names the variable, quotes raw and shows example as
// the form that it takes.
func parsePositive(name, raw, example string) (time.Duration, error) {
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s is %q, which is not a duration: write it with its unit, such as %s", name, raw, example)
	}
	if d <= 0 {
		return 0, fmt.Errorf("%s is %q, and it must be above 0: write a duration such as %s", name, raw, example)
	}
	return d, nil
}

// Eight lower-case hexadecimal digits, drawn at random: the first part of
// every id of one run.
func newPrefix() string {
	var b [4]byte
	// crypto/rand.Read never returns an error: it ends the program instead.
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// The id of message seq, from 1: prefix, a hyphen, and seq as eight digits
// with zeros in front. The ids of one prefix sort in the order of seq.
func newID(prefix string, seq int) string {
	return fmt.Sprintf("%s-%08d", prefix, seq)
}
