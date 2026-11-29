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
  `internal/watch/podlogs_test.go`
- Create, outside the repository: `WORK/race-run`

**Interfaces:**
- Consumes: Task 3's tree, where `go tool floor check` shows `test` FAIL with the race.
- Produces: a `test` check that is `ok` in both modules; Task 22's five runs rest on it.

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

**Check:** exit 0, 1000 iterations, and no `WARNING: DATA RACE` in the output.

- [ ] **Step 5: Run the floor's `test` check**

```
go tool floor check test
```

**Check:** `build` and `compromised` run first; `test ok` in both modules with the seed printed;
the `Result:` line reads `Result: PASS`; exit 0.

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
  change nothing.

In `watchLogs` (`internal/watch/podlogs_test.go`) the order becomes: `client := newWatcherClient()`,
then `serveLogs(client.Clientset, fail)`, then `startWatcherOn(t, client, ...)`. The race detector
cannot show this order, so the check reads the source:
`grep -n 'serveLogs\|startWatcherOn\|newWatcherClient' internal/watch/podlogs_test.go`
prints the `serveLogs` call on a line before the `startWatcherOn` call inside `watchLogs`, and the
task's report quotes both lines; then `go vet ./internal/watch` exits 0 and
`go test -race ./internal/watch`
exits 0 as the regression check. (Run, 2026-11-29, on a copy, with these helpers: vet exit 0, the
package's tests `ok` with the race detector in 40.6 s, and no lint count moved.)

- [ ] **Step 7: The commit**

```
printf '%s\n' 'Install the pod test reactor before Start so the watcher cannot race it' > WORK/msg-task4
git add internal/probe/pod_test.go internal/watch/watcher_test.go internal/watch/podlogs_test.go
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task4
```

**Check:** the `git diff --cached --name-only` line lists exactly those three paths;
`git log -1 --format=%s` prints the sentence; `git show --stat HEAD` names them.

**Done when:** the race was shown or its absence in 600 runs recorded, 1000 iterations pass without
a race, `go tool floor check test` is `PASS`, the scan's sites are read and the second one is fixed
and named, and the commit is made.
