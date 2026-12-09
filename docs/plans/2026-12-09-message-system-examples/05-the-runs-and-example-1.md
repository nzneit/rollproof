# Tasks 7 and 8: example 1, and the cluster runs

Read the plan's `README.md` ("Names", "The closing note" and "The cluster runs"), the spec's
sections 7 and 9, and `e2e/harness_test.go` from `runFixture` to its end first. Task 7 builds
example 1 and runs it once by hand, as a reader would. Task 8 makes that run, and its variant with
the fault, tests.

### Task 7: Example 1, `amqp-workers`

**Files:**
- Create: `examples/amqp-workers/probe/main.go`, `Dockerfile`
- Test: `examples/amqp-workers/probe/main_test.go`
- Create: `examples/amqp-workers/rollproof.yaml`, `rollproof-bad.yaml`
- Modify: `PLAN/record.md` ("Open point 3", "Open point 4")

**Interfaces:**
- Consumes: `msgprobe.Send`, `msgprobe.Watch`, `msgprobe.Main` (Task 4); the image
  `rollproof-example-system:dev` (Task 5); the charts `../system/chart` and `./broker` (Task 6);
  the names of the README.
- Produces: `module examples/amqp-workers/probe`
  Example 1's probe, and the file that a team starts from: the two parts
  for a system that takes messages from a queue and publishes a result.
  It reads AMQP_URL. The two queues' names are constants at its top.
- Produces: `type publisher interface { PublishWithContext(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp.Publishing) error }`
  The one call of the client's channel that send uses, so that a test can
  stand in for a broker.
- Produces: `func send(ch publisher, queue, url string) msgprobe.Send`
  A Send that publishes one test message to queue through the default
  exchange: CorrelationId is the id, and the body is {"order":"ID"}. Its
  error is a brokerError.
- Produces: `func watch(results <-chan amqp.Delivery, url string) msgprobe.Watch`
  A Watch that calls seen with the CorrelationId of each result until ctx
  ends, and then returns nil. When results closes first, it returns a
  brokerError.
- Produces: `func brokerError(url string, err error) error`
  An error that names the broker of url as host and port and carries
  err's text, with url's login taken out of that text.
- Produces: `rollproof-example-rabbitmq:dev, and its reference in PLAN/record.md`
  RabbitMQ's image in the engine, tagged for the examples. The record has
  the reference with the digest of the tag's index, the broker's version
  and the two commands that gave them.

- [ ] **Step 1: Write the tests of the two parts.** `url` is
  `amqp://guest:guest@rabbitmq.mq:5672/`.

  | Test | Events | Asserted |
  | --- | --- | --- |
  | `TestSend` | a stand-in `publisher`; `send(ch, "orders.new", url)(ctx, "a-1")` | one call: exchange `""`, key `orders.new`, a `Publishing` with `CorrelationId` `a-1`, `Body` `{"order":"a-1"}` and `ContentType` `application/json` |
  | `TestSendNamesTheBrokerWithoutItsLogin` (Review Focus 3) | the stand-in returns `errors.New("write amqp://guest:guest@rabbitmq.mq:5672/: broken pipe")` | the error holds `rabbitmq.mq:5672` and `broken pipe`, and does not hold `guest` |
  | `TestWatch` | a channel with results `a-1` and `a-2`; then `ctx` is cancelled | `seen` got `a-1` and `a-2`; `watch` returns nil |
  | `TestWatchFailsWhenItsQueueCloses` (Review Focus 3) | the channel is closed while `ctx` lives | an error that holds `rabbitmq.mq:5672` and does not hold `guest` |
  | `TestBrokerError` | `brokerError("not a url", errors.New("x"))` | an error that holds `x`, and no panic |

  Run `go -C examples test ./amqp-workers/probe/`. The tests fail to compile.

- [ ] **Step 2: Write `main.go` and the Dockerfile.** Write `publisher`, `send`, `watch` and
  `brokerError` with their interface comments from the Interfaces block. `main` is the wiring,
  and a team reads it, so it stays one screen:
  - It reads `AMQP_URL`, dials, opens a channel, and declares `orders.new` and `orders.done`,
    both durable (`record.md`, "Open point 3"), as the sample system does.
  - It starts `Consume` on `orders.done`, acknowledged by the broker itself.
  - It ends with `os.Exit(msgprobe.Main(send(ch, "orders.new", url), watch(results, url)))`.
  - A failure before `Main` prints one line to standard error that begins `probe:` and carries a
    `brokerError`, and the exit code is 1.

  The Dockerfile is the fixtures', with `COPY probe /probe` and `ENTRYPOINT ["/probe"]`. The tests
  pass.

- [ ] **Step 3: Write the two configurations.** `examples/amqp-workers/rollproof.yaml`:
  ```yaml
  # Example 1: two pods take messages from a queue on RabbitMQ, and each publishes a result.
  # docs/message-systems.md says how to run this file and how to copy it.
  # Every path is relative to this file.
  version: 1
  images:                       # built on the runner; the tool stores each in the run's registry
    system: { local: rollproof-example-system:dev }
    probe:  { local: rollproof-example-amqp-workers-probe:dev }
    broker: { local: rollproof-example-rabbitmq:dev }
  setup:                        # the broker, in a namespace of its own, before the install
    - [helm, upgrade, --install, rabbitmq, ./broker, --namespace, mq, --create-namespace,
       --set, "image=${images.broker.ref}", --wait]
  deploy:
    namespace: orders
    helm:
      release: orders
      previous:
        chart: ../system/chart
        values:
          - image: { repository: "${images.system.repository}", digest: "${images.system.digest}" }
            revision: previous  # the two releases are one image; this value replaces every pod
      candidate:
        chart: ../system/chart
        values:
          - image: { repository: "${images.system.repository}", digest: "${images.system.digest}" }
            revision: candidate
  probe:
    custom:
      image: "${images.probe.ref}"
      env:
        - { name: PROBE_DEADLINE, value: 5s }   # how long the system may take for a message
        - { name: AMQP_URL, value: "amqp://guest:guest@rabbitmq.mq:5672/" }
  limits:
    silence: 8s                 # above the deadline plus the time from one send to the next
  ```
  `rollproof-bad.yaml` is the same file with two changes. Its first comment says that the pods
  acknowledge a message when they receive it, and that the run fails. Each release's values gain
  the line `fault: ack-on-receipt`.

- [ ] **Step 4: Get RabbitMQ's image, and record it.**
  ```
  ENGINE pull --platform linux/amd64 docker.io/library/rabbitmq:4-alpine
  ENGINE image inspect --format "{{index .RepoDigests 0}}" docker.io/library/rabbitmq:4-alpine
  ENGINE run --rm docker.io/library/rabbitmq:4-alpine rabbitmqctl version
  ENGINE tag docker.io/library/rabbitmq:4-alpine rollproof-example-rabbitmq:dev
  ```
  The second command prints the reference with the digest; the third prints the version, which
  the image's variable `RABBITMQ_VERSION` also holds. Write
  both, the commands and `DATE` into `PLAN/record.md` under "Open point 3". Task 8 puts the
  reference into the harness, and Task 11 onto the page.

- [ ] **Step 5: Build, and run once by hand.** Make `WORK/helm-only` with one link, `helm` to the
  absolute path of `.tools/helm-4/helm`. `<work>` is the absolute path of `WORK`.
  ```
  env CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o bin/rollproof ./cmd/rollproof
  env CGO_ENABLED=0 go -C examples build -trimpath -ldflags "-s -w" -o ../bin/probe ./amqp-workers/probe
  ENGINE build -t rollproof-example-amqp-workers-probe:dev -f examples/amqp-workers/probe/Dockerfile bin
  env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0 PATH=<work>/helm-only:/usr/local/bin:/usr/bin:/bin ./bin/rollproof run -f examples/amqp-workers/rollproof.yaml --out <work>/workers
  ```
  Expected: `rollproof: PASS`. Otherwise:

  | What the run gave | What it means | What to do |
  | --- | --- | --- |
  | Not verified, `setup-failed` | The broker did not become ready within `limits.timeout` | Read `evidence/commands/setup`, record it, and report |
  | Not verified; `probe.log` holds a line that begins `probe:` and names a refused login | The official image does not let `guest` in from another pod | Add to the broker's chart, in both folders, a ConfigMap whose one file is mounted as `/etc/rabbitmq/conf.d/20-guest.conf` and holds `loopback_users.guest = false`. Run again and record both runs. When the login is refused again, stop and report (decision 19) |
  | Fail, with `late` in the steady window | A message took more than 5 s with no rollout | Read the closing note and the sample system's log before any value is changed; report |

- [ ] **Step 6: Read the closing note, and run the variant.**
  ```
  tail -n 1 <work>/workers/evidence/probe.log
  env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0 PATH=<work>/helm-only:/usr/local/bin:/usr/bin:/bin ./bin/rollproof run -f examples/amqp-workers/rollproof-bad.yaml --out <work>/workers-bad
  jq -c "[.verdict, (.windows[] | [.name, .result, .failed_by_class])]" <work>/workers-bad/result.json
  tail -n 1 <work>/workers-bad/evidence/probe.log
  ```
  The first line begins `msgprobe: done` and has `send_failed=0` and `undecided=0`. The second run
  prints `rollproof: FAIL`. Its `jq` line has the verdict `fail`, the steady window `pass`, the
  deploy's window `fail` with a count for `late`, and the rollback `not-run`. Its note has
  `never_handled` above 0. Write both notes and both verdicts into the record: the login under
  "Open point 3", and under "Open point 4" that the core's own note, written at the stop, is in
  `probe.log`.

- [ ] **Step 7: Commit.**
  ```
  go tool floor fix
  go tool floor check
  printf '%s\n' 'Add example 1: a probe for pods that consume from RabbitMQ, its configuration and its variant with a fault' > WORK/msg-workers
  git add examples/amqp-workers PLAN/record.md
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-workers
  ```

### Task 8: The harness, and example 1's three cluster runs

**Files:**
- Create: `e2e/tools_test.go` (`//go:build e2e || mirror || examples`)
- Modify: `e2e/harness_test.go` (eight helpers leave it), `e2e/doc.go` (one paragraph)
- Create: `e2e/examples_helpers_test.go` (no build tag), with its tests
- Create: `e2e/examples_test.go` (`//go:build examples`)
- Modify: `PLAN/record.md` ("Open point 3", "The cluster runs")

**Interfaces:**
- Consumes: the two configurations and the images of Task 7; `runEnv`, `readMarks` and `mark` of
  the `e2e` package's files that carry no tag; the record's reference of RabbitMQ's image.
- Produces: `e2e/tools_test.go`
  The helpers that the suite, the mirror job and the examples' runs share:
  root, engine, pickEngine, helmEnv, checkHelmMajor, goBuild, engineDo and
  outDir, each moved from harness_test.go with its comment and unchanged.
- Produces: `const rabbitmqRef = "docker.io/library/rabbitmq@sha256:<digest>"`
  RabbitMQ's image as the examples run it, by the digest of its tag's
  index. Its comment names the version, the day and the two commands that
  gave it. The page names the same reference.
- Produces: `func readNote(probeLog []byte) (map[string]int64, error)`
  The twelve fields of the core's closing note in a probe's log, from the
  last line that begins msgprobe: done. An error when no line does, when a
  field is missing, or when a value is no whole number.
- Produces: `func probeDeadline(config []byte) (time.Duration, error)`
  The value of PROBE_DEADLINE in a configuration's probe.custom.env. An
  error when the entry is not there or is no duration.
- Produces: `func brokerReady(pods []byte) (time.Duration, error)`
  From the JSON list of a namespace's pods, how long the first pod took
  from its creation to its Ready condition. An error when the list is
  empty or that pod is not ready.
- Produces: `type exampleResult struct { verdict string; windows map[string]string; lateInDeploy int; note map[string]int64; deadline time.Duration }`
  What one cluster run of an example gave: the verdict, each window's
  result by name, the deploy's window's failures of the class late, the
  closing note's fields, and the configuration's deadline.
- Produces: `func readExample(out string, config []byte) (exampleResult, error)`
  Reads a results folder. An error names what is missing: result.json, a
  final verdict in it, evidence/probe.log, the closing note, or the
  deadline. It never returns a result beside an error.
- Produces: `func prepareExamples(t *testing.T)`
  Makes ready, once for the test run, what every example's run needs: the
  engine, both Helm binaries, the tool, each image of the examples, and
  RabbitMQ's image under its tag. A failure ends the test run. runExample
  calls it; a test does not.
- Produces: `func runExample(t *testing.T, config, helm string) exampleResult`
  Runs the tool once on config, a path from the repository's root, as a
  reader does, with helm (helm-3 or helm-4) first on the PATH, after
  prepareExamples. It fails the test when readExample gives an error or
  the exit code does not fit the verdict. It logs the closing note and
  the broker's start and memory.
- Produces: `func expectPass(t *testing.T, got exampleResult)`
  Fails the test unless the verdict is pass, every window passed, and
  slowest_in_time_ms is below half the deadline.
- Produces: `func expectLateInTheDeploy(t *testing.T, got exampleResult)`
  Fails the test unless the verdict is fail, the steady window passed, the
  deploy's window failed with one failure or more of the class late, and
  the rollback did not run.

- [ ] **Step 1: Move the eight helpers.** Cut `root`, `engine`, `pickEngine`, `helmEnv`,
  `checkHelmMajor`, `goBuild`, `engineDo` and `outDir` from `e2e/harness_test.go`, each with its
  comment, and paste them into `e2e/tools_test.go` under its constraint. Change no line of them.
  Mend the imports of both files.
  ```
  go vet -tags e2e ./e2e/
  go vet -tags mirror ./e2e/
  git diff --stat e2e/harness_test.go
  ```
  Both `go vet` commands print nothing. The diff shows deletions and the lines of the imports
  alone.

- [ ] **Step 2: Write the tests of the helpers that carry no tag.** In
  `e2e/examples_helpers_test.go`:

  | Test | Input | Asserted |
  | --- | --- | --- |
  | `TestRabbitmqRefNamesADigest` | `rabbitmqRef` | it matches `^docker\.io/library/rabbitmq@sha256:[0-9a-f]{64}$` |
  | `TestReadNote` | a log of contract lines, the core's start line and one note with `sent=1200 in_time=1198 late=2` | twelve fields; `sent` 1200, `late` 2 |
  | | the same log with a second note after it | the second note's fields |
  | | no note; a note with eleven fields; a note with `sent=many` | an error each |
  | `TestProbeDeadline` | the text of `examples/amqp-workers/rollproof.yaml`, read from the file | 5 s |
  | | a configuration with no `PROBE_DEADLINE`; one with `value: soon` | an error each |
  | `TestBrokerReady` | a list with one pod, created at `10:00:00Z`, whose Ready condition is `True` since `10:00:09Z` | 9 s |
  | | an empty list; a pod whose Ready condition is `False` | an error each |
  | `TestReadExample` | a folder made in the test: a final `result.json` with the verdict `fail`, the windows `steady` `pass`, `deploy` `fail` with `failed_by_class` `{"late":12}` and `rollback` `not-run`; an `evidence/probe.log` with a note | verdict `fail`; the three windows; `lateInDeploy` 12; the note's `sent`; `deadline` 5 s |
  | | the folder without `result.json`; with `"final": false`; without `evidence/probe.log`; with a `probe.log` that has no note | an error each, which names what is missing, and a zero result |

  Run `go test ./e2e/ -run "TestRabbitmqRef|TestReadNote|TestProbeDeadline|TestBrokerReady|TestReadExample"`.
  The tests fail to compile.

- [ ] **Step 3: Write the helpers**, each with its interface comment from the Interfaces block.
  `rabbitmqRef` takes the reference of the record. The YAML is read with `go.yaml.in/yaml/v3`,
  which the root module has. The command of Step 2 passes.

- [ ] **Step 4: Write `prepareExamples` and `runExample`.** `runExample` follows `runFixture`, and
  differs in what this list names.
  - `runExample` calls `prepareExamples` first. `prepareExamples` works once, through a
    `sync.Once`. It sets `engine`, checks both Helm
    binaries with `checkHelmMajor` and that `.tools/kubectl` is a file, and builds
    `bin/rollproof` as `TestMain` of the suite does.
  - It builds each image with `goBuild(ctx, "-C", "examples", "build", ...)` into a temporary
    folder and `engineDo(ctx, ..., "build", "-t", TAG, "-f", DOCKERFILE, FOLDER)`: the sample
    system, and example 1's probe. Task 10 adds example 2's.
  - It pulls `rabbitmqRef` for `linux/amd64` and tags it `rollproof-example-rabbitmq:dev`.
  - `runExample` gives the tool the file under `examples/` itself, never a copy, with
    `--out outDir(t)` and `--name examples`, and a folder first on the `PATH` that links `helm`
    alone.
  - While the tool runs, it reads `evidence/windows.json` once a second with `readMarks`. When
    the steady window has begun, it asks the cluster once, with `.tools/kubectl` and the
    kubeconfig `rollproof-examples/kubeconfig` under the system's temporary folder: the pods of
    `mq` as JSON, for `brokerReady`, and `exec deploy/rabbitmq -- cat
    /sys/fs/cgroup/memory.current` in `mq`. It logs
    `broker: ready 9s after its pod was created; 148123648 bytes of memory`, or
    `broker: not measured: ` and the reason. A measurement that fails does not fail the test.
  - After the run it logs the tool's two streams, keeps them as `console.txt` and `stderr.txt`,
    and logs the closing note's line.
  - The exit code fits the verdict when it is 0 for `pass`, 1 for `fail` and 2 for
    `not-verified`.

- [ ] **Step 5: Write example 1's two tests.**
  ```go
  func TestExampleAMQPWorkers(t *testing.T) {
      for _, helm := range []string{"helm-3", "helm-4"} {
          t.Run(helm, func(t *testing.T) {
              expectPass(t, runExample(t, "examples/amqp-workers/rollproof.yaml", helm))
          })
      }
  }

  func TestExampleAMQPWorkersBad(t *testing.T) {
      t.Run("helm-4", func(t *testing.T) {
          got := runExample(t, "examples/amqp-workers/rollproof-bad.yaml", "helm-4")
          expectLateInTheDeploy(t, got)
          if got.note["never_handled"] == 0 {
              t.Errorf("never_handled is 0; the fault loses messages, so it is above 0")
          }
      })
  }
  ```
  Add one paragraph to `e2e/doc.go`: the examples' runs carry the build tag `examples`, share
  `tools_test.go` with the suite, prepare on first use, and run with the command of the README's
  "The cluster runs".

- [ ] **Step 6: Build under every tag.**
  ```
  go test ./e2e/
  go vet -tags e2e ./e2e/
  go vet -tags mirror ./e2e/
  go vet -tags examples ./e2e/
  go vet -tags "e2e examples" ./e2e/
  ```
  The first passes. The four others print nothing.

- [ ] **Step 7: The three runs.**
  ```
  env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0 go test -tags examples -p 1 -count=1 ./e2e/ -run "^TestExampleAMQPWorkers" -v -timeout 40m
  ```
  Expected: `--- PASS` for `TestExampleAMQPWorkers/helm-3`, `TestExampleAMQPWorkers/helm-4` and
  `TestExampleAMQPWorkersBad/helm-4`. Keep the output as `WORK/runs-workers`. A run that fails is
  read from its results folder, whose path the test logs, before any value is changed.

- [ ] **Step 8: Record.** Under "The cluster runs": the command, `DATE`, the engine, and for each
  of the three runs its time and its closing note. Under "Open point 3": each run's `broker:`
  line, as the workstation's numbers; a run with `not measured` is named, and the number is then
  not verified for that run.

- [ ] **Step 9: Commit.**
  ```
  go tool floor fix
  go tool floor check
  printf '%s\n' 'Add the cluster runs of the examples under a build tag of their own, and move the helpers that they share with the suite' > WORK/msg-runs
  git add e2e/tools_test.go e2e/harness_test.go e2e/doc.go e2e/examples_helpers_test.go e2e/examples_test.go PLAN/record.md
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-runs
  ```
  The floor ends `Result: PASS`, and its line of `build` for the root module names the tag set
  `examples` beside `cluster`, `e2e` and `mirror`.
