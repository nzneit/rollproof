# Tasks 9 and 10: the election, and example 2

Read the plan's `README.md` ("Names" and "The sample system's settings"), the spec's section 7
("Example 2"), and `PLAN/record.md` under "Open point 1" first. Example 2 rests on what Task 2
showed: a Service in the probe's namespace reaches the probe's pod, also while the pod stops.

**Before code rests on the library.** Read `tools/leaderelection/leaderelection.go` of
`k8s.io/client-go` v0.37.3: `LeaderElectionConfig`, `renew`, `release` and `JitterFactor`. This
file assumes three things. When the source says otherwise, stop and report it.

1. With `ReleaseOnCancel`, the elector gives up the lease when its `ctx` ends, by a record with no
   holder. Without it, the record stays as the last renewal left it.
2. A pod that waits tries again after one to 2.2 retry periods.
3. `OnStartedLeading` runs in a goroutine of its own, so the elector does not wait for it.

### Task 9: The election

**Files:**
- Create: `examples/system/leader.go`
- Test: `examples/system/leader_test.go`
- Modify: `examples/system/settings.go`, `settings_test.go`, `main.go`
- Modify: `examples/system/chart/values.yaml`, `templates/deployment.yaml`; create
  `templates/election.yaml`
- Modify: `examples/go.mod`, `examples/go.sum` (`k8s.io/client-go`, `k8s.io/api` and
  `k8s.io/apimachinery`, each at the root module's version)

**Interfaces:**
- Consumes: `settings`, `readSettings` and `work` (Task 5); the chart (Task 6).
- Produces: `func lead(ctx context.Context, client kubernetes.Interface, s settings, work func(context.Context) error) error`
  Holds the election for the lease until ctx ends, and runs work while
  this pod is the leader. At the stop it lets work return and then gives
  up the lease; with the fault keep-lease it keeps it. It returns work's
  error, or an error when the lease is lost while ctx lives.
- Produces: `chart values leader, lease.duration, lease.renewDeadline, lease.retryPeriod`
  leader, false by default, makes each pod consume only while it holds
  the lease named as the release, and adds what the pod needs to hold it:
  a service account with the right to read and write leases in the
  namespace. The three timings default to 15s, 10s and 500ms.

`settings` gains `leader` (a boolean), `leaseName`, `podName`, `podNamespace` (strings) and
`leaseDuration`, `renewDeadline`, `retryPeriod` (durations).

- [ ] **Step 1: Write the tests.** New rows of `TestReadSettings`, on `base` of Task 5:

  | Input | Asserted |
  | --- | --- |
  | `LEADER=true`, `LEASE_NAME=orders`, `POD_NAME=orders-1`, `POD_NAMESPACE=orders` | no error; the timings are 15 s, 10 s and 500 ms |
  | The same without `LEASE_NAME`; without `POD_NAME`; without `POD_NAMESPACE` | an error that holds the variable's name |
  | The same with `RETRY_PERIOD=soon` | an error that holds `RETRY_PERIOD` |
  | The same with `FAULT=keep-lease` | no error |
  | The same with `FAULT=ack-on-receipt` | an error that holds `FAULT` and `LEADER` |
  | `LEADER=yes` | an error that holds `LEADER`, `true` and `false` |

  In `leader_test.go`, the tests run in real time on `fake.NewClientset()` of
  `k8s.io/client-go/kubernetes/fake`, with a lease of 2 s, a renew deadline of 1 s and a retry
  period of 100 ms, the lease `orders` in the namespace `orders`. `holder(t, client)` reads the
  lease's `holderIdentity`, and `""` when it has none.

  | Test | Events | Asserted |
  | --- | --- | --- |
  | `TestLeadRunsWorkAsLeader` | one pod, `pod-a`; `work` reports that it started and waits for its `ctx` | `work` starts within 2 s; `holder` is `pod-a` |
  | `TestLeadLetsWorkReturnBeforeItGivesUpTheLease` | as above; when its `ctx` ends, `work` reads `holder` and returns; then the test's `ctx` is cancelled | `work` read `pod-a`; `lead` returns nil; afterwards `holder` is `""` |
  | `TestLeadKeepsTheLeaseWithTheFault` | the same with `s.fault` as `keep-lease` | `lead` returns nil; afterwards `holder` is `pod-a` |
  | `TestAWaitingPodTakesALeaseThatWasGivenUp` | `pod-a` leads and `pod-b` waits, on one client; `pod-a`'s `ctx` is cancelled | `pod-b`'s `work` starts within 1 s of `pod-a`'s `lead` returning |
  | `TestLeadReturnsWorksError` | `work` returns `errors.New("the queue closed")` at once | `lead` returns an error that holds `the queue closed` |

  Run `go -C examples test ./system/`. The tests fail to compile.

- [ ] **Step 2: Write `lead` and the settings**, `lead` with its interface comment from the
  Interfaces block. The lock is a `LeaseLock` with the pod's name as its identity and no event
  recorder. The stop has an order: `work` gets a `ctx` of its own, which ends at the stop or when
  the lease is lost; the elector's `ctx` ends only when `work` has returned. `ReleaseOnCancel` is
  true unless the fault is `keep-lease`. The tests pass, also with `-race -count=5`.

- [ ] **Step 3: Use it in `main.go`.** With `s.leader`, `run` makes a client from the pod's own
  service account (`rest.InClusterConfig`) and calls `lead` with `work`. Every pod opens its
  connection to the broker at its start, leader or not, so `/readyz` answers 200 for a pod that
  waits. Keep `run` small enough for the floor.

- [ ] **Step 4: The chart.** `values.yaml` gains `leader` and `lease`, each with a comment line.
  With `leader`, `templates/election.yaml` renders a ServiceAccount, a Role with `get`, `create`
  and `update` on `leases` of `coordination.k8s.io`, and a RoleBinding, each named as the
  release. The pod then uses that account with its token, and gets `LEADER`, `LEASE_NAME`,
  `POD_NAME` and `POD_NAMESPACE` (the last two from the downward API) and the three timings.
  Without `leader`, the chart renders what it rendered before. For `<helm>` as each major:
  ```
  <helm> template orders examples/system/chart --namespace orders --set image.repository=example.test/system --set image.digest=sha256:0000000000000000000000000000000000000000000000000000000000000000 --set leader=true --set trace=call --set callUrl=http://orders-downstream.rollproof-probe/handled
  <helm> template orders examples/system/chart --namespace orders --set image.repository=example.test/system --set image.digest=sha256:0000000000000000000000000000000000000000000000000000000000000000
  ```
  The first prints four objects, and its pod has `LEADER` as `true`, `RETRY_PERIOD` as `500ms` and
  `CALL_URL`. The second prints the Deployment alone, with no service account token.

- [ ] **Step 5: Build the image again, and commit.**
  ```
  env CGO_ENABLED=0 go -C examples build -trimpath -ldflags "-s -w" -o ../bin/system ./system
  ENGINE build -t rollproof-example-system:dev -f examples/system/Dockerfile bin
  go tool floor fix
  go tool floor check
  printf '%s\n' 'Add the election to the sample system: one pod consumes while it holds a Lease' > WORK/msg-election
  git add examples/go.mod examples/go.sum examples/system
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-election
  ```
  The floor ends `Result: PASS`. Its check `tidy` shows that the three modules of Kubernetes have
  the root module's versions; when `go mod tidy` picks others, report it.

### Task 10: Example 2, `amqp-leader`

**Files:**
- Create: `examples/amqp-leader/probe/main.go`, `Dockerfile`
- Test: `examples/amqp-leader/probe/main_test.go`
- Create: `examples/amqp-leader/rollproof.yaml`, `rollproof-bad.yaml`
- Modify: `e2e/examples_test.go` (one more image, two more tests)
- Modify: `PLAN/record.md` ("The cluster runs", "Open point 2", "Open point 3")

**Interfaces:**
- Consumes: the core (Task 4); the sample system with its election (Task 9); the charts
  `./broker` (Task 6) and `./probe-service` (Task 2); `runExample`, `expectPass` and
  `expectLateInTheDeploy` (Task 8), and `prepareExamples`, which gains one image.
- Produces: `module examples/amqp-leader/probe`
  Example 2's probe, and the file that a team starts from when its system
  shows a handled message by a call to another service. The probe is that
  service. It reads AMQP_URL, and listens on port 8080.
- Produces: `func send(ch publisher, queue, url string) msgprobe.Send`
  The same as example 1's, with its publisher and its brokerError: each
  example's folder stands alone (decision 18).
- Produces: `func handled(seen func(id string)) http.Handler`
  The service that the system calls. A POST to /handled with the header
  X-Message-Id calls seen with the header's value and answers 204. Any
  other request gets an answer from 400 to 499, and calls nothing.
- Produces: `func watch(addr string) msgprobe.Watch`
  A Watch that serves handled on addr until ctx ends, then shuts the
  server down and returns nil. A server that cannot listen is an error.
  The server writes no log.

- [ ] **Step 1: Write the tests of the two parts.** `TestSend`,
  `TestSendNamesTheBrokerWithoutItsLogin` and `TestBrokerError` are example 1's. The new ones:

  | Test | Events | Asserted |
  | --- | --- | --- |
  | `TestHandled` | `POST /handled` with `X-Message-Id: a-1`, through `httptest` | the status is 204; `seen` got `a-1` |
  | `TestHandledRefusesWhatIsNotTheCall` (Review Focus 5) | `GET /`; `GET /handled` with the header; `POST /handled` with no header; `POST /other` with the header | each status is from 400 to 499; `seen` got no call |
  | `TestWatchServesUntilTheStop` | `watch` on a free port of `127.0.0.1`; one call as in `TestHandled`; then `ctx` is cancelled | the call's status is 204; `seen` got `a-1`; `watch` returns nil within 2 s |
  | `TestWatchFailsWhenItCannotListen` | `watch` on a port that the test holds open | an error, at once |

  Run `go -C examples test ./amqp-leader/probe/`. The tests fail to compile.

- [ ] **Step 2: Write `main.go` and the Dockerfile.** The parts carry their interface comments
  from the Interfaces block. `main` reads `AMQP_URL`, dials, opens a channel, declares
  `orders.new`, and ends with
  `os.Exit(msgprobe.Main(send(ch, "orders.new", url), watch(":8080")))`. The server's `ErrorLog`
  discards. The Dockerfile is example 1's. The tests pass.

- [ ] **Step 3: Write the two configurations.** `examples/amqp-leader/rollproof.yaml` is example
  1's file with these differences, and comments that say them:
  - The first comment: of two pods, the one that holds a Kubernetes Lease consumes, and it calls
    another service for each message; the probe stands in for that service.
  - `images.probe.local` is `rollproof-example-amqp-leader-probe:dev`.
  - `setup` has a second command, after the broker's:
    `[helm, upgrade, --install, probe-service, ./probe-service, --namespace, rollproof-probe, --wait]`.
  - Each release's values gain `leader: true`, `trace: call` and
    `callUrl: http://orders-downstream.rollproof-probe/handled`.

  `rollproof-bad.yaml` is that file with a first comment that says the leader keeps its lease
  when it is stopped, and with `fault: keep-lease` in each release's values.

- [ ] **Step 4: Build, and run both once by hand**, with `WORK/helm-only` of Task 7.
  ```
  env CGO_ENABLED=0 go -C examples build -trimpath -ldflags "-s -w" -o ../bin/probe ./amqp-leader/probe
  ENGINE build -t rollproof-example-amqp-leader-probe:dev -f examples/amqp-leader/probe/Dockerfile bin
  env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0 PATH=<work>/helm-only:/usr/local/bin:/usr/bin:/bin ./bin/rollproof run -f examples/amqp-leader/rollproof.yaml --out <work>/leader
  env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0 PATH=<work>/helm-only:/usr/local/bin:/usr/bin:/bin ./bin/rollproof run -f examples/amqp-leader/rollproof-bad.yaml --out <work>/leader-bad
  tail -n 1 <work>/leader/evidence/probe.log
  jq -c "[.verdict, (.windows[] | [.name, .result, .failed_by_class])]" <work>/leader-bad/result.json
  ```
  The first run prints `rollproof: PASS`, and its note has `slowest_in_time_ms` below 2500. The
  second prints `rollproof: FAIL`, with `late` in the deploy's window and the rollback `not-run`.

  | What a run gave | What it means | What to do |
  | --- | --- | --- |
  | The first run fails with `late` in the rollback's window, and the note has `undecided=0` | A message in flight at the stop was not seen | Read Task 2's record again: this is open point 1 in an example. Report it |
  | The first run is not verified, and the sample system's pods are not ready | A pod needs something that the install does not bring | Read the events in the evidence. The system must become ready without the probe (spec, 8) |
  | The second run passes | The lease was given up, or it ran out within the deadline | Read `FAULT` in the pod's render and the three timings; report |

- [ ] **Step 5: Add example 2 to the cluster runs.** In `prepareExamples`, build
  `rollproof-example-amqp-leader-probe:dev`. Add `TestExampleAMQPLeader`, as
  `TestExampleAMQPWorkers` with `examples/amqp-leader/rollproof.yaml`, and
  `TestExampleAMQPLeaderBad`, whose one subtest `helm-4` calls
  `expectLateInTheDeploy(t, runExample(t, "examples/amqp-leader/rollproof-bad.yaml", "helm-4"))`.
  ```
  go vet -tags examples ./e2e/
  env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0 go test -tags examples -p 1 -count=1 ./e2e/ -run "^TestExampleAMQPLeader" -v -timeout 40m
  ```
  Expected: `--- PASS` for `TestExampleAMQPLeader/helm-3`, `TestExampleAMQPLeader/helm-4` and
  `TestExampleAMQPLeaderBad/helm-4`. Keep the output as `WORK/runs-leader`.

- [ ] **Step 6: Record.** Under "The cluster runs": the three runs, as in Task 8. Under "Open
  point 3": each run's `broker:` line. Under "Open point 2": the `slowest_in_time_ms` of the two
  runs that pass, as a first reading; Task 13 gives the workstation's number and Task 14 the
  hosted runner's.

- [ ] **Step 7: Commit.**
  ```
  go tool floor fix
  go tool floor check
  printf '%s\n' 'Add example 2: a probe that stands in for the service that a leader calls, its configuration and its variant with a fault' > WORK/msg-leader
  git add examples/amqp-leader/probe examples/amqp-leader/rollproof.yaml examples/amqp-leader/rollproof-bad.yaml e2e/examples_test.go PLAN/record.md
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-leader
  ```
