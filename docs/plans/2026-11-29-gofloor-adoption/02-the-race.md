# Task 4: the data race the floor found

Read gofloor's spec, section 5 (rules 11 to 13) and section 8 (mechanic 2);
`internal/probe/pod.go` (`Start` and `watch`) and `internal/probe/pod_test.go`
(`TestPodEvidenceWhenThePodCannotBeRead`); client-go v0.37.2 `testing/fake.go`; and
`measurements.md`, "The race", before this task.

This task rests on Task 3 and every later rule task rests on it: until the race is gone, a `test`
line cannot mean that the later changes are sound.

### Task 4: the reactor is installed before `Start`, and the test turns it on after

**Files:**
- Modify: `internal/probe/pod_test.go`, `internal/watch/watcher_test.go`,
  `internal/watch/podlogs_test.go`, `internal/watch/events_test.go`,
  `internal/watch/restart_test.go`, `internal/watch/connection_test.go`
- Create, outside the repository: `WORK/race-run`

**Interfaces:**
- Consumes: Task 3's tree, on which a run of `test` can fail with the race; Task 3's own whole check
  may have read `test ok`, since the race shows in some runs only.
- Produces: a `test` check that is `ok` in both modules; Task 23's five runs rest on it.

- [ ] **Step 1: Show the race, up to three times**

```
env CGO_ENABLED=1 go test -race -count=200 -run 'TestPodEvidenceWhenThePodCannotBeRead$' ./internal/probe
```

**Check:** one of two outcomes. Either exit 1 with `WARNING: DATA RACE`, naming a write at
`k8s.io/client-go/testing.(*Fake).PrependReactor()` and a read at `(*Fake).Invokes()` — write the
number of the run, 1, 2 or 3, to `WORK/race-run`; or three runs that each exit 0 with no
`WARNING: DATA RACE`, and write `not shown in 600`. The command is one run of 200: run it again,
up to three times in all, and stop at the first that exits 1 with the race; its number, counted
from the first, is what `WORK/race-run` holds. Anything else (exit 2, a build failure, a
`WARNING` that names other functions) is a finding to report before Step 3. The race was seen once
in 200 at go1.27.3 and in three runs of three at go1.27.4 on 2026-11-29.

- [ ] **Step 2: Read the order and the client**

Read the test from `s.pod.Start` to the `PrependReactor` call: the test starts the pod, then
installs the reactor two lines later. Read `(*Pod).Start`: it starts `p.watch` in a goroutine, and
`watch` calls `readExit`, which calls `p.pods().Get`. Read client-go v0.37.2 `testing/fake.go`:
`AddReactor` and `PrependReactor` append to `ReactionChain` with no lock, and `Invokes` reads it
under `c.Lock`. A reactor added while a client call runs is a race by construction.

**Check:** a sentence in the task's report names the write, the read and the two calls.

- [ ] **Step 3: Install the reactor first, and gate it**

In `TestPodEvidenceWhenThePodCannotBeRead`, declare `var gate atomic.Bool` before the reactor
(`sync/atomic` is already imported, and the file already uses the pattern in
`TestCountsAfterAStopThatPanicked`; add nothing to the imports), move the
`s.client.PrependReactor("get", "pods", …)` call to before `s.pod.Start`, and make its function
return `false, nil, nil` while the gate is off:

```
s.client.PrependReactor("get", "pods", func(a k8stesting.Action) (bool, runtime.Object, error) {
    if !gate.Load() || a.GetSubresource() == "log" {
        return false, nil, nil
    }
    return true, nil, errors.New("the API server is not answering")
})
if _, err := s.pod.Start(context.Background()); err != nil {
    t.Fatal(err)
}
gate.Store(true)
```

The gate is turned on where the `PrependReactor` call stood, after `Start` has returned. Add the
comment:
`// client-go's fake adds a reactor with no lock while a call reads the chain under one, so the reactor is installed before Start; the floor runs the tests with the race detector in a shuffled order (gofloor's spec, 5, rules 11 and 13).`

**Check:** `go vet ./internal/probe` exits 0; the reactor is installed before `Start`, and the
only write to the gate after its declaration is `gate.Store(true)`.

- [ ] **Step 4: Run the loop to 1000 clean iterations**

```
env CGO_ENABLED=1 go test -race -count=1000 -run 'TestPodEvidenceWhenThePodCannotBeRead$' ./internal/probe
```

**Check:** exit 0, the package's `ok` line, and no `WARNING: DATA RACE` in the output; the 1000
iterations are the command's `-count=1000`, which the output does not print.

- [ ] **Step 5: Run the floor's `test` check**

```
go tool floor check test
```

**Check:** `build` and `compromised` run first; `test ok` in both modules with the seed printed;
with `floor.json` in the tree, the output holds the section `Not verified, allowed by floor.json`
with its one entry, `crap: 354 functions in proofs are exempt`, and no section
`Not verified on this host`; the `Result:` line reads `Result: PASS` (Run, 2026-11-30); exit 0.

- [ ] **Step 6: Scan the other tests for the same order**

```
grep -rn 'pod.Start' --include='*_test.go' internal/probe
```

**Check:** it prints at least one line; if it prints nothing, stop and report that the scan found
nothing to scan. Then the narrow scan:

```
grep -rn -A4 'pod.Start' --include='*_test.go' internal/probe | grep 'PrependReactor'
```

**Check:** the narrow scan prints nothing: no `PrependReactor` falls within four lines after a
`pod.Start`. `grep` exits 1 when it prints nothing; that is the result this step wants. Then run
the full scan and read every site:

```
grep -rn 'PrependReactor' --include='*_test.go' internal e2e
```

`internal/probe` holds 21 `PrependReactor` calls in all; the one site that followed a `Start` with
no `Stop` between is now before it. The narrow scan sees only a literal `pod.Start`: read every
`PrependReactor` the full scan lists and ask of each whether a watcher started by a helper can be
running. One such site is `serveLogs` after `startWatcherWith` in `watchLogs`
(`internal/watch/podlogs_test.go`): `startWatcherWith` makes the fake client and calls `Start`,
then waits for the five watches, and `serveLogs(client, fail)`'s first line is
`client.PrependReactor("get", "pods", ...)`, a reactor installed after a start with no `Stop`
between. No race was seen, because the namespace is empty then and no call is in flight, but it is
the order this task exists to remove. Fix it in this task by installing the reactor before the
watcher starts, with `startWatcherWith` split in two in `internal/watch/watcher_test.go`:

- a type `watcherClient struct { *fake.Clientset; watches atomic.Int32 }`, which carries the
  count of watches the helper waits for;
- `newWatcherClient(objs ...runtime.Object) *watcherClient`, which makes the fake client and
  installs the watch reactor that counts;
-
  `startWatcherOn(t *testing.T, client *watcherClient, edit func(*Options), service *types.NamespacedName) (*Watcher, *fake.Clientset, *fakeClock)`,
  which sets the options, calls `Start`, stops the watcher in `t.Cleanup`, waits for the five
  watches and returns what `startWatcherWith` returned;
- `startWatcherWith` keeps its signature and becomes
  `return startWatcherOn(t, newWatcherClient(objs...), edit, service)`, so its ten other callers
  change nothing in this step; Step 7 moves three of them to `startWatcherOn`.

In `watchLogs` (`internal/watch/podlogs_test.go`) the order becomes: `client := newWatcherClient()`,
then `serveLogs(client.Clientset, fail)`, then `startWatcherOn(t, client, ...)`. The race detector
cannot show this order, so the check reads the source:
`grep -n 'serveLogs\|startWatcherOn\|newWatcherClient' internal/watch/podlogs_test.go`
prints the `serveLogs` call on a line before the `startWatcherOn` call inside `watchLogs`, and the
task's report quotes both lines; then `go vet ./internal/watch` exits 0 and
`go test -race ./internal/watch`
exits 0 as the regression check. (Run, 2026-11-29, on a copy, with these helpers: vet exit 0, the
package's tests `ok` with the race detector in 40.6 s, and no lint count moved.)

- [ ] **Step 7: Install the reactor before the start at the seven other sites**

The full scan of Step 6 lists 33 lines: 21 in `internal/probe`, 1 in `internal/cluster` and 11 in
`internal/watch` (Run, 2026-11-30, on a copy of the tree after Step 6). Seven of the eleven install
a reactor after a helper has started the watcher, with no `Stop` between, as `watchLogs` did. By
reading, no call through the client is in flight at any of the seven when its reactor is installed:
once `Start` has returned and the five watches are open, a watcher calls the client only when the
test calls `Transition`, `Restart` or `WriteEvents`, or ends a watch (Read, 2026-11-30). So no race
was seen at them, and the race detector cannot show the order. They are fixed because it is the
order this task exists to remove, and after this step no line of the full scan follows a start on
its client.

Six of the seven need no gate: the start lists and watches Deployments, StatefulSets, DaemonSets,
ReplicaSets and Pods, and these six reactors name `list events`, `patch deployments` and
`list endpointslices`, so none can answer a call of the start. In each test the order becomes:
whatever the reactor's function reads is declared first; then
`wc := newWatcherClient(<the objects the start was given>)`; then `wc.PrependReactor(...)` with the
function as it stands; then
`startWatcherOn(t, wc, <the edit function the start was given, or nil>, <the service it was given>)`,
with its three results assigned to the names the test used, and `_` for one the test no longer
reads. No assertion changes.

- `internal/watch/events_test.go`: `TestWriteEventsWhenAListFails` and
  `TestTransitionStallWithoutListableEvents`.
- `internal/watch/restart_test.go`: `TestRestartStopsAtTheFirstRefusal` and
  `TestRestartWhenCtxEndsDuringAPatch`. In the first, the reactor moves the clock that the start
  used to return: `clock := &fakeClock{now: t0}` comes first, the edit function becomes
  `func(o *Options) { o.Selector = "app!=batch"; o.Now = clock.Now }`, and the start's third result
  is `_`. `startWatcherOn` calls the edit function after it has set `o.Now`, so the Watcher reads
  the test's clock, and nothing is written after the start. In the second,
  `ctx, cancel := context.WithCancel(t.Context())` comes first, because the reactor calls `cancel`.
- `internal/watch/watcher_test.go`: `TestProbedFromEitherReading`, inside its `t.Run`, and
  `TestAHeldReadingHoldsNothing`, where `t.Cleanup(free)` stays on the line after the start, so that
  the clean-ups still run `free` before the watcher stops.

The seventh, `TestAGapAcrossTheStartThroughTheWatcher` in `internal/watch/connection_test.go`,
installs a `list pods` reactor after `startSteered`. The start lists pods itself, and in the subtest
"a break" this reactor holds the first list it counts; so it stays shut while the watcher starts, as
Step 3's reactor does:

- a new helper beside `startSteered`,
  `newSteeredClient(later func(n int32) (bool, k8swatch.Interface, error)) (*watcherClient, *steeredStream, *atomic.Int32)`,
  with the comment "newSteeredClient makes the client of startSteered, so that a test can install
  its reactors before startWatcherOn starts a Watcher on it. It returns the client, the first stream
  of pods and the count of the watches of pods." It is the first half of `startSteered` as it
  stands, on `newWatcherClient(base()...)`: the first stream, the count of the watches of pods, and
  the `pods` watch reactor, whose first watch adds one to the client's own `watches`. The `"*"`
  watch reactor that counted is the one that `newWatcherClient` installs;
- `startSteered` keeps its signature and becomes `newSteeredClient(later)`, then
  `startWatcherOn(t, client, nil, nil)`, and returns the same five values. Its options and its wait
  for the five watches were those of `startWatcherOn`, and its five other callers change nothing;
- in the test, after `var lists atomic.Int32`: `var gate atomic.Bool`, with a comment that says why;
  `wc, first, podWatches := newSteeredClient(<the same function>)`; the reactor on `wc`, whose
  function first returns `false, nil, nil` while `!gate.Load()` and is otherwise as it stands;
  `w, client, clock := startWatcherOn(t, wc, nil, nil)`; then `gate.Store(true)`, where the reactor
  was installed; and `t.Cleanup(release)` after it, as before.

**Check:** the order, read in the source, since no test can show it:

```
grep -n -e 'wc\.PrependReactor(' -e 'startWatcherOn(t, wc,' -e 'gate\.Store(true)' internal/watch/events_test.go internal/watch/restart_test.go internal/watch/watcher_test.go internal/watch/connection_test.go
```

It prints fifteen lines: for each of the seven tests a `wc.PrependReactor(` line and, at a higher
line number of the same file, its `startWatcherOn(t, wc,` line; and in `connection_test.go` the
`gate.Store(true)` line, on the line after the start. Read the line numbers within each file, not
the order of the files. Then the full scan of Step 6 again: every one of its 33 lines stands before
any start on its client, and the task's report says so. Then `go vet ./internal/watch` exits 0,
`go test -race ./internal/watch` exits 0, and `gofmt -l internal/watch` prints nothing. (Run,
2026-11-30 and 2026-12-01, on a copy of the tree after Step 6: 43 lines added and 37 removed in the
four files; vet exit 0; the package's tests `ok` with the race detector in 39.5 s; each of the seven
tests 50 times with no failure and no race; no lint count moved.)

- [ ] **Step 8: The commit**

```
printf '%s\n' 'Install every test reactor before the start, so that no watcher can race it' > WORK/msg-task4
git add internal/probe/pod_test.go internal/watch/watcher_test.go internal/watch/podlogs_test.go internal/watch/events_test.go internal/watch/restart_test.go internal/watch/connection_test.go
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task4
```

**Check:** the `git diff --cached --name-only` line lists exactly those six paths;
`git log -1 --format=%s` prints the sentence; `git show --stat HEAD` names them.

**Done when:** the race was shown or its absence in 600 runs recorded, 1000 iterations pass without
a race, `go tool floor check test` is `PASS`, the scan's sites are read, the eight in
`internal/watch` that followed a start (`watchLogs` and Step 7's seven) are fixed and named, and the
commit is made.
