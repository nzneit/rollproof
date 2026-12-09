# Tasks 3 and 4: the core

Read the plan's `README.md`, the spec's sections 5 and 6 whole, and the contract's sections 3 to 7
first. The core is one package, `examples/internal/msgprobe`, with no dependency outside the
standard library. Task 3 writes what judges. Task 4 writes what sends and stops.

**The tests' clock.** Every test that needs time runs inside `synctest.Test`. There the clock
starts at `2000-01-01T00:00:00Z`, which this file calls `T0`, and moves only when every goroutine
waits. So a time in an assertion is exact. `synctest.Wait()` lets every other goroutine come to
rest before an assertion.

**The three lines**, as bytes, for the id `aaaaaaaa-00000001` whose `Send` was called at `T0`.
Each ends with a line end and is written in one write. The names stand in this order.

```
{"ok":true,"t":"2000-01-01T00:00:00Z","ms":184,"lag":0}
{"ok":false,"t":"2000-01-01T00:00:00Z","class":"late","ms":5000,"lag":0,"detail":{"id":"aaaaaaaa-00000001"}}
{"ok":false,"t":"2000-01-01T00:00:00Z","class":"send","ms":12,"lag":0,"detail":{"id":"aaaaaaaa-00000001","error":"broker said no"}}
```

`t` is the moment `Send` was called, in UTC, as `time.RFC3339Nano` writes it. `ms` and `lag` are
whole milliseconds.

### Task 3: The settings and the ledger

**Files:**
- Create: `examples/go.mod` (`module rollproof-examples`, `go 1.27`, `toolchain go1.27.4`)
- Create: `examples/internal/msgprobe/doc.go`, `settings.go`, `ledger.go`
- Test: `examples/internal/msgprobe/settings_test.go`, `ledger_test.go`
- Modify: `PLAN/record.md` ("The floor and the third module")

**Interfaces:**
- Consumes: nothing of an earlier task.
- Produces: `module examples/internal/msgprobe`
  The shared core of a probe for a system that consumes messages. One
  instance is one probe process: it sends numbered test messages at a
  steady rate and judges each by the trace. It hides the contract's rules
  on lines, time, silence and stopping. Limit: a deadline of 8 s at most.
- Produces: `type settings struct { deadline, every time.Duration }`
  The core's two settings. deadline is how long the system may take to
  handle a message: above 0, and 8 s at most. every is the time from one
  send to the next, above 0.
- Produces: `func readSettings(env func(string) string) (settings, error)`
  Reads PROBE_DEADLINE, which is required, and PROBE_EVERY, 100ms when it
  is empty. An error names the variable, quotes its value and shows the
  form that it takes. For a deadline above 8 s it names the tool's 10 s.
- Produces: `func newPrefix() string`
  Eight lower-case hexadecimal digits, drawn at random: the first part of
  every id of one run.
- Produces: `func newID(prefix string, seq int) string`
  The id of message seq, from 1: prefix, a hyphen, and seq as eight digits
  with zeros in front. The ids of one prefix sort in the order of seq.
- Produces: `func newLedger(out io.Writer, deadline time.Duration) *ledger`
  The record of every message of one run, and the one writer of the
  contract's lines. Each id gets one line at most, in one write to out,
  and the first decision for an id stands. Safe for concurrent use.
- Produces: `func (l *ledger) open(id string, due time.Time)`
  Records that Send is called for id now, and starts id's deadline. due is
  when the send was scheduled; the time since due is the line's lag, 0
  when due is not past. Call it once for an id, before Send.
- Produces: `func (l *ledger) sendReturned(id string, err error)`
  Records that Send returned for id. An error, with no decision for id
  yet, writes the line of the class send with the error's text. Anything
  else writes nothing.
- Produces: `func (l *ledger) seen(id string)`
  Records that the trace showed id. With no decision for id yet it writes
  the ok line. A second call for an id, or an id that was never opened,
  the empty id included, only counts.
- Produces: `func (l *ledger) skip()`
  Counts one send that was due and was not made.
- Produces: `func (l *ledger) settled() <-chan struct{}`
  A channel that is closed once every opened id has a decision. Call it
  after the last open.
- Produces: `func (l *ledger) note() string`
  The closing note: msgprobe: done, then the twelve fields of the plan's
  README as key=value, in its order, on one line with no line end.

When an id's deadline passes with no decision, the ledger writes the line of the class `late`,
or, when `Send` has not returned, the line of the class `send` with the error text
`Send had not returned when the deadline passed`. That is behaviour of `open`; no caller asks for
it.

- [ ] **Step 1: Make the module, and write the tests of the settings.** Write `examples/go.mod`.
  In `doc.go`, write the package's comment from the Interfaces block's first entry. In
  `settings.go`, write `settings`, `readSettings`, `newPrefix` and `newID`, each with its
  interface comment from the Interfaces block; `readSettings` returns the zero value for now. In
  `settings_test.go`, with `env` made from the two strings of each row:
  ```go
  for _, c := range []struct {
      deadline, every string
      want            settings
      errHolds        []string // nil: no error
  }{
      {"5s", "", settings{5 * time.Second, 100 * time.Millisecond}, nil},
      {"8s", "250ms", settings{8 * time.Second, 250 * time.Millisecond}, nil},
      {"", "", settings{}, []string{"PROBE_DEADLINE", "required"}},
      {"5", "", settings{}, []string{"PROBE_DEADLINE", `"5"`, "5s"}},       // Review Focus 2
      {"0s", "", settings{}, []string{"PROBE_DEADLINE", "above 0"}},
      {"-1s", "", settings{}, []string{"PROBE_DEADLINE", "above 0"}},
      {"8001ms", "", settings{}, []string{"PROBE_DEADLINE", "8s", "10 s"}},
      {"5s", "0s", settings{}, []string{"PROBE_EVERY", "above 0"}},
      {"5s", "fast", settings{}, []string{"PROBE_EVERY", `"fast"`, "100ms"}},
  } { /* got == c.want; the error is nil, or its text holds each of errHolds */ }

  // TestNewID
  newID("3fa9c2d1", 1) == "3fa9c2d1-00000001"
  newID("3fa9c2d1", 9) < newID("3fa9c2d1", 10)
  regexp.MustCompile(`^[0-9a-f]{8}$`).MatchString(newPrefix())
  newPrefix() != newPrefix()
  ```
  Run `go -C examples test ./internal/msgprobe/`. The rows fail.

- [ ] **Step 2: Write `readSettings`, `newPrefix` and `newID`.** `newPrefix` reads four bytes of
  `crypto/rand`. The command passes.

- [ ] **Step 3: Write the tests of the ledger.** In `ledger_test.go`, two helpers. `lines(t, out)`
  decodes each line of `out` into `line`, with `DisallowUnknownFields`, and fails the test on a
  line that the contract's section 3 does not allow: a name outside `ok`, `t`, `class`, `ms`,
  `lag` and `detail`; no `ok`; a `t` that `time.RFC3339Nano` cannot read; `ms` or `lag` below 0.
  `fields(t, note)` returns the twelve fields of a closing note as a map, and fails on a note that
  has another number of fields, or that does not begin `msgprobe: done `.
  ```go
  type line struct {
      OK     *bool             `json:"ok"`
      T      string            `json:"t"`
      Class  string            `json:"class"`
      Ms     *int64            `json:"ms"`
      Lag    *int64            `json:"lag"`
      Detail map[string]string `json:"detail"`
  }
  const id1 = "aaaaaaaa-00000001"
  ```
  Each test below runs in `synctest.Test`, with `var out bytes.Buffer` and
  `l := newLedger(&out, 5*time.Second)`. `ok`, `late` and `sendLine` are the three lines at the top
  of this file. "note" lists the fields that are not 0.

  | Test | Events, with the time from `T0` | Asserted |
  | --- | --- | --- |
  | `TestLedgerSeenInTime` | `open(id1, T0)`; at 184 ms `seen(id1)`; sleep 10 s | `out` is `ok`, also after the sleep; note `sent=1 in_time=1 slowest_in_time_ms=184` |
  | `TestLedgerLate` | `open`; `sendReturned(id1, nil)`; sleep 5 s; `synctest.Wait()` | `out` is `late`; note `sent=1 late=1 never_handled=1` |
  | `TestLedgerLateThenSeen` | as above; at 6,100 ms `seen(id1)` | `out` is still `late`; note `sent=1 late=1 late_then_handled=1 slowest_late_ms=6100` |
  | `TestLedgerSendFailed` | `open`; at 12 ms `sendReturned(id1, errors.New("broker said no"))`; `seen(id1)`; sleep 5 s | `out` is `sendLine` at 12 ms and after the sleep; note `sent=1 send_failed=1` |
  | `TestLedgerSendStillRunsAtTheDeadline` | `open`; sleep 5 s; `synctest.Wait()`; `sendReturned(id1, nil)` | One line: class `send`, `ms` 5000, `detail.error` is `Send had not returned when the deadline passed`; note `sent=1 send_failed=1` |
  | `TestLedgerSeenBeforeSendReturns` | `open`; at 100 ms `seen(id1)`; `sendReturned(id1, errors.New("x"))` | One line, `ok` true, `ms` 100; note `sent=1 in_time=1 slowest_in_time_ms=100` |
  | `TestLedgerLag` | at 30 ms `open(id1, T0)`; `seen(id1)`; then `open(id2, now.Add(time.Second))`; `seen(id2)` | The first line has `lag` 30 and `t` at 30 ms; the second has `lag` 0 |
  | `TestLedgerUnknownAndSeenAgain` | `open`; `seen(id1)` three times; `seen("zzzzzzzz-00000001")`; `seen("")` | One line; note `sent=1 in_time=1 seen_again=1 unknown=2` |
  | `TestLedgerSettled` | Nothing opened: `settled()` is closed. Then `open(id1)`, `open(id2)`, `ch := l.settled()`; `seen(id1)`; sleep 5 s; `synctest.Wait()` | `ch` is open after `seen(id1)` and closed after the sleep |
  | `TestLedgerNote` | A new ledger; then `open(id1)` and `skip()` twice | The first note is exactly `msgprobe: done sent=0 in_time=0 late=0 late_then_handled=0 never_handled=0 send_failed=0 skipped=0 seen_again=0 unknown=0 undecided=0 slowest_in_time_ms=0 slowest_late_ms=0`; the second has `sent=1 skipped=2 undecided=1` |
  | `TestLedgerWritesEachLineInOneWrite` | `out` records each call of `Write`; `open` and `seen` for three ids | Three calls, each one whole line that ends with a line end |
  | `TestLedgerSeenFromManyGoroutines` | 100 ids opened; 8 goroutines each call `seen` for all 100 | 100 lines, each `ok`; note `sent=100 in_time=100 seen_again=100`; for every note of this table, `sent` is `in_time + late + send_failed + undecided` |

  Run the command. The tests fail to compile, because `ledger` is not there.

- [ ] **Step 4: Write the ledger**, each operation with its interface comment from the Interfaces
  block. One mutex guards the record, and a line is written while it is held, so the lines stand
  in the order of their decisions. `open` starts the deadline with `time.AfterFunc`. A line is a
  struct that `encoding/json` writes, with its fields in the order of the three lines above. Run
  the command. It passes.

- [ ] **Step 5: The floor, and the third module.**
  ```
  go tool floor fix
  go tool floor check
  ```
  The check ends `Result: PASS` and prints three headings: `.`, `examples` and `proofs`. Under
  `examples`, the line of `test` names its seed and the line of `crap` counts the functions
  judged. Write those two lines and `DATE` into `PLAN/record.md` under "The floor and the third
  module". When the output has no heading `examples`, stop and report it: the spec's section 7
  rests on it.

- [ ] **Step 6: Commit.**
  ```
  printf '%s\n' 'Add the examples module, and the settings and the ledger of the core' > WORK/msg-ledger
  git add examples/go.mod examples/internal/msgprobe PLAN/record.md
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-ledger
  ```

### Task 4: The loop and `Main`

**Files:**
- Create: `examples/internal/msgprobe/msgprobe.go`, `run.go`
- Test: `examples/internal/msgprobe/run_test.go`

**Interfaces:**
- Consumes: `readSettings`, `newPrefix`, `newID`, `newLedger` and the ledger's six operations, as
  Task 3 produces them; `line`, `lines` and `fields` of `ledger_test.go`.
- Produces: `type Send func(ctx context.Context, id string) error`
  Puts one test message that carries id into the system under test. The
  core calls it from one goroutine and never twice at once. ctx ends at
  the message's deadline. An error means that the message was not sent.
- Produces: `type Watch func(ctx context.Context, seen func(id string)) error`
  Reads the trace and calls seen with the id of each handled message until
  ctx ends. seen takes any id, any number of times, from any goroutine.
  ctx ends only when the core's wait at the stop is over. A return before
  the tool asked the probe to stop means the trace can no longer be read.
- Produces: `func Main(send Send, watch Watch) int`
  Runs the probe until the tool stops it with SIGTERM, and returns the
  process's exit code: 0 after that stop, 1 after a bad setting or after a
  Watch that returned before it. It reads PROBE_DEADLINE and PROBE_EVERY
  and writes the contract's lines to standard output.
- Produces: `type params struct { env func(string) string; out, log io.Writer; stop <-chan struct{}; prefix string }`
  What Main takes from the process, so that a test can stand in for it:
  the environment, where the contract's lines and the log text go, a
  channel that is closed when the tool asks for the stop, and the ids'
  first part.
- Produces: `func run(p params, send Send, watch Watch) int`
  Main, with the process's parts passed in. It returns Main's exit code.
  It waits neither for Watch to return nor for a Send that still runs.

**The core's log text**, each one line on `p.log` that begins `msgprobe:`.

| When | The line |
| --- | --- |
| At the start, before `Watch` | `msgprobe: start deadline=5s every=100ms; the configuration must set limits.silence above 5.1s and limits.settle to 5s or more` |
| A bad setting | `msgprobe: ` and the error's text; then exit code 1, with no other line |
| `Watch` returned before the stop | `msgprobe: Watch returned before the stop: ` and the error's text, or `msgprobe: Watch returned before the stop with no error` |
| At the end, except after a bad setting | The closing note |

An error's text is made one line before it is printed, and each `"` in it becomes `'`. So a
part's error never makes log text that holds `"ok"` before a colon.

- [ ] **Step 1: Write the tests' stand-in for the two parts.** In `run_test.go`, `play` runs
  `run` in a `synctest.Test` bubble with a `Send` and a `Watch` made from `world`, with the prefix
  `aaaaaaaa`, and returns what happened. It releases a `Send` that never returns, and waits for
  both parts to end, before the bubble ends.
  ```go
  // world is one run of the core: its settings, what each part does, and the stop.
  type world struct {
      env       map[string]string                   // PROBE_DEADLINE, PROBE_EVERY
      send      func(seq int) (time.Duration, error) // how long Send takes and what it returns; nil: no time, nil. Below 0: it never returns
      seen      func(seq int) []time.Duration        // when Watch reports message seq, from the call of Send; nil func: once, after 10 ms
      seenBy    int                                  // how many goroutines report each id at once; 0 is 1
      alsoSeen  map[time.Duration]string             // ids that Watch reports and the core never sent, by the time from T0
      watchEnds time.Duration                        // above 0: Watch returns then, with watchErr
      watchErr  error
      stopAt    time.Duration                        // above 0: the stop is asked then
  }
  // outcome is what one run gave, read at the moment run returned.
  type outcome struct {
      code       int
      lines      []line
      note       map[string]int64
      log        string
      took       time.Duration // from T0 to run's return
      sendCalls  int
      atOnce     int           // the most calls of Send that ran at one time
      watchCtxAt time.Duration // when Watch's ctx ended, from T0
  }
  func play(t *testing.T, w world) outcome
  ```

- [ ] **Step 2: Write the tests of the loop, and see them fail.** Each has `PROBE_DEADLINE` `5s`
  and `PROBE_EVERY` `1s` unless it says otherwise. `n` is a message's number, from 1. "note" lists
  the fields that are not 0.

  | Test | World | Asserted |
  | --- | --- | --- |
  | `TestAPassAndALateMessage` | `seen`: 1 after 184 ms, 2 never; `stopAt` 1,500 ms | code 0; two lines: `ok` with `ms` 184 and `t` `T0`, then `late` with `ms` 5000, `t` one second after `T0` and `detail.id` `aaaaaaaa-00000002`; `took` 6 s; note `sent=2 in_time=1 late=1 never_handled=1 slowest_in_time_ms=184`; the log's first line is `msgprobe: start deadline=5s every=1s; the configuration must set limits.silence above 6s and limits.settle to 5s or more` |
  | `TestSeenAfterItsDeadline` | `seen`: 1 after 6,100 ms; `stopAt` 6,500 ms | seven lines, one not ok: `late`, id `…01`; note `sent=7 in_time=6 late=1 late_then_handled=1 slowest_in_time_ms=10 slowest_late_ms=6100` |
  | `TestAFailedSend` | `send`: 1 takes 12 ms and returns `errors.New("broker said no")`; `seen`: never; `stopAt` 500 ms | one line, the `send` line of the top of this file; `took` 500 ms; note `sent=1 send_failed=1` |
  | `TestASendThatIsDueWhileOneRunsIsSkipped` | `send`: 1 takes 2,500 ms; `seen`: 1 after 2,600 ms; `stopAt` 3,500 ms | two ok lines: `ms` 2600, then `ms` 10 with `t` three seconds after `T0` and id `…02`; note `sent=2 in_time=2 skipped=2 slowest_in_time_ms=2600`; `atOnce` 1 |
  | `TestASendThatNeverReturns` | `send`: 1 never returns; `seen`: never; `stopAt` 7,500 ms | one line: class `send`, `ms` 5000, `detail.error` `Send had not returned when the deadline passed`; code 0; `took` 7,500 ms; note `sent=1 send_failed=1 skipped=7` |
  | `TestSeenWhileSendStillRuns` | `send`: 1 takes 300 ms and returns an error; `seen`: 1 after 100 ms; `stopAt` 500 ms | one line, ok, `ms` 100; note `sent=1 in_time=1 slowest_in_time_ms=100` |
  | `TestWatchReturnsBeforeTheStop`, with `errors.New("the queue of results closed")` and with `nil` | `seen`: 3 never; `watchEnds` 2,500 ms | code 1; `took` 2,500 ms; two lines, both ok; note `sent=3 in_time=2 undecided=1 slowest_in_time_ms=10`; the log holds `Watch returned before the stop`, and the error's text or `with no error` |
  | `TestInFlightAtTheStopIsSeenDuringTheWait` | `seen`: 3 after 1,500 ms; `stopAt` 2,200 ms | code 0; three ok lines, the last with `ms` 1500; `took` 3,500 ms; `watchCtxAt` 3,500 ms; `sendCalls` 3 |
  | `TestWatchReturnsDuringTheWait` | `seen`: 3 never; `stopAt` 2,200 ms; `watchEnds` 3 s, no error | code 0; `took` 3 s; two lines; note `sent=3 in_time=2 undecided=1 slowest_in_time_ms=10` |
  | `TestABadSettingEndsBeforeTheFirstLine`, with no `PROBE_DEADLINE` and with `9s` | `stopAt` 1 s | code 1; no line; `sendCalls` 0; the log is one line that holds `PROBE_DEADLINE`, and for `9s` also `10 s` |
  | `TestUnknownAndRepeatedIdsChangeNoLine` | `seen`: 1 after 10, 20 and 30 ms; `alsoSeen`: `bbbbbbbb-00000001` at 40 ms; `stopAt` 500 ms | one line; note `sent=1 in_time=1 seen_again=1 unknown=1 slowest_in_time_ms=10` |
  | `TestSendIsNeverCalledTwiceAtOnce` | `PROBE_EVERY` `100ms`; `send`: each takes 250 ms; `stopAt` 2,050 ms | `atOnce` 1; `took` 2,050 ms; note `sent=7 in_time=7 skipped=14 slowest_in_time_ms=10` |
  | `TestAPartsErrorStaysLogText` (Review Focus 1) | `watchEnds` 500 ms with ``errors.New("the answer was {\"ok\":false}\nsecond line")`` | the log has three lines; none begins `{`; none matches `"ok"\s*:`; each begins `msgprobe:` |
  | `TestSeenFromManyGoroutines` (Review Focus 4) | `PROBE_EVERY` `100ms`; `seenBy` 8; `stopAt` 1,050 ms | eleven lines, each ok; note `sent=11 in_time=11 seen_again=11 slowest_in_time_ms=10` |

  One test runs outside a bubble, in real time. `TestMainStopsOnSIGTERM` sets `PROBE_DEADLINE` to
  `1s` and `PROBE_EVERY` to `10ms` with `t.Setenv`, starts `Main` in a goroutine with a `Send`
  that returns nil and a `Watch` that reports nothing and returns when its `ctx` ends, waits
  50 ms, sends the test's own process SIGTERM with `syscall.Kill`, and wants `Main` to return 0
  within 3 s. `TestMainWithNoDeadline` sets `PROBE_DEADLINE` to the empty string and wants 1.

- [ ] **Step 3: Write `Send`, `Watch`, `Main`, `params` and `run`**, each with its interface
  comment from the Interfaces block.
  - `run` writes the start line, starts `Watch` in a goroutine, and then sends.
  - One goroutine calls `Send`. It takes each id from a channel with no buffer. At each due time
    the loop offers the next id in a `select` with a `default`; the `default` is a skip, and uses
    no number.
  - The due times are the start plus a whole number of `every`. The first is the start.
  - `Send`'s `ctx` ends at the id's deadline. `open` comes before the call, and `sendReturned`
    after it.
  - At the stop the loop offers no more. It waits for `settled()` or for `Watch`'s return, ends
    `Watch`'s `ctx`, writes the note and returns 0.
  - `Main` makes `stop` from `signal.Notify` for SIGTERM, and passes `os.Getenv`, `os.Stdout` for
    the lines and `os.Stderr` for the log text.
  - The core recovers no panic of a part: the process ends, and the tool then reads the exit
    (spec, 6, "Faults").

- [ ] **Step 4: Run the tests.** `go -C examples test ./internal/msgprobe/` passes, and so does
  `go -C examples test -race -count=20 ./internal/msgprobe/`.

- [ ] **Step 5: Commit.**
  ```
  go tool floor fix
  go tool floor check
  printf '%s\n' 'Add the loop of the core: sending, the stop, the faults and Main' > WORK/msg-loop
  git add examples/internal/msgprobe
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-loop
  ```
  The floor ends `Result: PASS`. A finding of `crap` is answered with a test or a split, never
  with a suppression.
