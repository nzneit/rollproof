# Tasks 5 and 6: the sample system and its charts

Read the plan's `README.md` ("The sample system's settings" and "Names"), and the spec's section 7
first. The sample system plays a team's consumer. A team never copies it, so it is written for
its tests and for its two faults, and not as a model of a consumer.

**Before code rests on the client.** Read, in `github.com/rabbitmq/amqp091-go` v1.17.0, the
comments of `Channel.Consume`, `Channel.Cancel`, `Channel.Qos` and `Delivery.Nack`. This file
assumes three things of them. When a comment says otherwise, stop and report it.

1. After `Cancel`, the deliveries that the client already holds still arrive on the channel of
   `Consume`, and the channel is then closed.
2. A consumer that acknowledges by itself (`autoAck`) is not held back by `Qos`.
3. `Delivery.Nack(false, true)` puts one message back into its queue.

### Task 5: The sample system as consumers

**Files:**
- Create: `examples/system/main.go`, `settings.go`, `trace.go`, `consume.go`, `Dockerfile`
- Test: `examples/system/settings_test.go`, `trace_test.go`, `consume_test.go`
- Modify: `examples/go.mod`, and create `examples/go.sum` (`go -C examples get github.com/rabbitmq/amqp091-go@v1.17.0`)

**Interfaces:**
- Consumes: nothing of an earlier task. It does not import the core.
- Produces: `module examples/system`
  The sample system: one program that plays a team's consumer in every
  example. One instance is one pod. Its environment says which queue it
  consumes, where a handled message shows, and which fault it has. It
  hides the client's calls. It connects once and ends when the broker goes.
- Produces: `func readSettings(env func(string) string) (settings, error)`
  Reads the variables of the README's table into settings. An error names
  the variable and the values that it takes, and never quotes AMQP_URL.
- Produces: `func messageID(d amqp.Delivery, from string) (string, error)`
  The id that a message carries. from is correlation-id, or field:NAME
  for the string field NAME of a JSON body. An error means that the
  message carries no id there.
- Produces: `type publisher interface { PublishWithContext(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp.Publishing) error }`
  The one call of the client's channel that publishes, so that a test can
  stand in for a broker.
- Produces: `type trace func(ctx context.Context, d amqp.Delivery, id string) error`
  Shows one handled message where the example reads it. An error means
  that nothing was shown and the message is to be put back.
- Produces: `func publishTrace(ch publisher, queue, from string) trace`
  A trace that publishes a result to queue through the default exchange.
  The result has the message's body, and its CorrelationId when from is
  correlation-id.
- Produces: `func callTrace(client *http.Client, url, from string) trace`
  A trace that sends one POST to url. With correlation-id the header
  X-Message-Id holds the id. With field:NAME the request's body is the
  message's body. An answer outside 200 to 299 is an error.
- Produces: `func consume(ctx context.Context, deliveries <-chan amqp.Delivery, show trace, s settings) error`
  Handles each delivery until ctx ends, and then returns nil. It shows a
  message and then acknowledges it. A message with no id is dropped. A
  message that show fails for is put back, and consume waits 100 ms. A
  closed channel while ctx lives is an error.
- Produces: `func putBack(deliveries <-chan amqp.Delivery)`
  Puts back every delivery that still arrives, until the channel closes.
  Call it after the consumer was cancelled.
- Produces: `func takeAndDrop(deliveries <-chan amqp.Delivery, d time.Duration)`
  The fault ack-on-receipt at the stop: reads deliveries for d and handles
  none of them.
- Produces: `type consumer interface { Consume(queue, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp.Table) (<-chan amqp.Delivery, error); Cancel(consumer string, noWait bool) error }`
  The two calls of the client's channel that start and end a consumer, so
  that a test can stand in for a broker.
- Produces: `func work(ctx context.Context, c consumer, s settings, show trace) error`
  Consumes s.queue until ctx ends. When it returns nil, it has stopped
  consuming and put back what it had not handled. With the fault
  ack-on-receipt it has instead taken messages for s.faultTake and dropped
  them. An error means that the queue closed while ctx lived.
- Produces: `GET /readyz on port 8080`
  Answers 200 when the broker's connection is open, and 503 before.

`settings` holds a field for each variable of the table: `url`, `queue`, `idFrom`, `trace`,
`resultQueue`, `callURL`, `fault` (strings) and `faultTake` (a duration). Task 9 adds the
election's.

- [ ] **Step 1: Write the tests of the settings, the id and the traces.** `base` is the
  environment `AMQP_URL=amqp://guest:guest@rabbitmq.mq:5672/`, `QUEUE=orders.new`,
  `TRACE=publish`, `RESULT_QUEUE=orders.done`.

  | Test | Input | Asserted |
  | --- | --- | --- |
  | `TestReadSettings` | `base` | no error; `idFrom` is `correlation-id`, `faultTake` is 2 s, `fault` is empty |
  | | `base` without `AMQP_URL`; without `QUEUE`; without `RESULT_QUEUE` | an error that holds the variable's name |
  | | `TRACE=log` | an error that holds `TRACE`, `publish` and `call` |
  | | `TRACE=call` with no `CALL_URL` | an error that holds `CALL_URL` |
  | | `ID_FROM=header`; `ID_FROM=field:` | an error that holds `ID_FROM`, `correlation-id` and `field:NAME` |
  | | `FAULT=slow` | an error that holds `FAULT`, `ack-on-receipt` and `keep-lease` |
  | | `FAULT=keep-lease` | an error that holds `FAULT` and `LEADER` |
  | | `FAULT_TAKE=soon` | an error that holds `FAULT_TAKE` |
  | | every row with an error | the error's text does not hold `guest` |
  | `TestMessageID` | `{CorrelationId: "a-1"}`, `correlation-id` | `a-1` |
  | | `{}`, `correlation-id` | an error |
  | | body `{"invoice":"a-1","sum":3}`, `field:invoice` | `a-1` |
  | | body `{"invoice":7}`; body `not json`; `field:invoice` | an error |
  | `TestPublishTrace` | a stand-in `publisher`; `d` with `CorrelationId` `a-1` and a body; queue `orders.done` | `correlation-id`: one call with exchange `""`, key `orders.done`, and a `Publishing` whose `CorrelationId` is `a-1`, whose `Body` is `d`'s and whose `ContentType` is `application/json`. `field:invoice`: the same with an empty `CorrelationId`. The stand-in's error is returned |
  | `TestCallTrace` | an `httptest.Server` that records each request | `correlation-id`: one `POST` with the header `X-Message-Id: a-1`. `field:invoice`: one `POST` whose body is `d`'s, with `Content-Type: application/json` and no `X-Message-Id`. An answer of 500 is an error that holds `500`. A closed server is an error |

  Run `go -C examples test ./system/`. The tests fail to compile.

- [ ] **Step 2: Write `settings.go` and `trace.go`**, each operation with its interface comment
  from the Interfaces block. The command passes for these tests.

- [ ] **Step 3: Write the tests of `consume`, `putBack`, `takeAndDrop` and `work`.** `acks` is a stand-in
  for `amqp.Acknowledger` that records each call with its tag and its `requeue`; a delivery is
  made with `Acknowledger: acks` and a `DeliveryTag`. `s` is `base`'s settings.

  | Test | Events | Asserted |
  | --- | --- | --- |
  | `TestConsumeShowsThenAcknowledges` | one delivery, tag 1, id `a-1` | `show` got `a-1`, and then `acks` got `Ack(1, false)` |
  | `TestConsumePutsBackWhenShowFails` | `show` returns an error | `acks` got `Nack(1, false, true)` and no `Ack`; in a bubble, the next delivery is handled 100 ms later |
  | `TestConsumeDropsAMessageWithNoID` | a delivery with no `CorrelationId` | `show` was not called; `acks` got `Nack(1, false, false)` |
  | `TestConsumeReturnsNilAtTheStop` | `ctx` is cancelled | `consume` returns nil |
  | `TestConsumeFailsWhenItsQueueCloses` | the channel is closed while `ctx` lives | `consume` returns an error |
  | `TestConsumeWithAckOnReceipt` | `s.fault` is `ack-on-receipt`; one delivery | `show` got the id; `acks` got no call |
  | `TestPutBack` | a channel that holds three deliveries and is then closed | `acks` got three `Nack` with `requeue` true; `putBack` returns |
  | `TestTakeAndDrop` | in a bubble: deliveries at 0.5 s and 1.5 s, `d` of 2 s | it returns after 2 s; both were read; `acks` got no call |
  | `TestWorkStopsThenPutsBack` | a stand-in `consumer` whose `Cancel` closes the channel; two deliveries wait when `ctx` is cancelled | `Consume` got `orders.new` with `autoAck` false; `Cancel` was called once; `acks` got two `Nack` with `requeue` true; `work` returns nil |
  | `TestWorkWithAckOnReceipt` | in a bubble; `s.fault` is `ack-on-receipt`; `ctx` is cancelled | `Consume` got `autoAck` true; `Cancel` was not called; `work` returns nil 2 s after the stop |
  | `TestWorkFailsWhenItsQueueCloses` | the stand-in closes the channel while `ctx` lives | `work` returns an error |

  A test with `amqp.Delivery` in a bubble needs no broker: a delivery is a struct.

- [ ] **Step 4: Write `consume.go`.** The tests pass.

- [ ] **Step 5: Write `main.go` and the Dockerfile.** `main` calls `os.Exit(run(...))`, and `run`
  is small enough for the floor without a broker: split it until `crap` passes.
  - It reads the settings; a bad one is printed to standard error, and the exit code is 1.
  - It dials, opens one channel, declares `queue`, and `resultQueue` when the trace is `publish`,
    both durable (`record.md`, "Open point 3"), and sets `Qos(10, 0, false)`.
  - It serves `/readyz` on `:8080`.
  - It calls `work` with the channel, with a `ctx` that ends on SIGTERM. When `work` returns nil,
    it closes the connection, and the exit code is 0.
  - When `work` returns an error, or the connection closes by itself (`NotifyClose`), the exit
    code is 1.

  Every text that it prints names the broker as host and port, without the login. The Dockerfile
  is the fixtures': `FROM scratch`, `COPY system /system`, `USER 65532:65532`,
  `ENTRYPOINT ["/system"]`.

- [ ] **Step 6: Build the image.**
  ```
  env CGO_ENABLED=0 go -C examples build -trimpath -ldflags "-s -w" -o ../bin/system ./system
  ENGINE build -t rollproof-example-system:dev -f examples/system/Dockerfile bin
  ENGINE run --rm rollproof-example-system:dev
  ```
  The last command prints one line that names `AMQP_URL` and exits with 1.

- [ ] **Step 7: Commit.**
  ```
  go tool floor fix
  go tool floor check
  printf '%s\n' 'Add the sample system of the examples, as pods that consume from a queue' > WORK/msg-system
  git add examples/go.mod examples/go.sum examples/system
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-system
  ```
  The floor ends `Result: PASS`. Its check `vulnerabilities` now reads the client's module; a
  finding there is reported and not suppressed.

### Task 6: The two charts

**Files:**
- Create: `examples/system/chart/Chart.yaml`, `values.yaml`, `templates/deployment.yaml`
- Create: `examples/amqp-workers/broker/Chart.yaml`, `values.yaml`, `templates/deployment.yaml`,
  `templates/service.yaml`, and the same four files under `examples/amqp-leader/broker/`
- Create: `examples/doc.go`
- Test: `examples/layout_test.go`

**Interfaces:**
- Consumes: the sample system's variables and `/readyz` (Task 5); the names of the README.
- Produces: `module examples/system/chart`
  The sample system's chart, named orders: one Deployment of two pods and
  nothing else. Its values are the middle column of the README's table.
  It fails to render without image.repository and image.digest.
- Produces: `module examples/amqp-workers/broker`
  A chart, named rabbitmq, for a broker that lives for one run: one pod of
  RabbitMQ with no stored data, and the Service rabbitmq on port 5672. Its
  one value, image, is required. The folder under amqp-leader is a copy.
- Produces: `func TestTheTwoBrokerChartsAreTheSame(t *testing.T)`
  Fails when the two broker folders differ in a file's name or in a byte,
  and when either holds fewer than four files.

- [ ] **Step 1: Write the test, and see it fail.** `examples/doc.go` is `package examples` with
  one comment: what the module holds, and that its core is copied and not imported (spec, 5). In
  `layout_test.go`, `TestTheTwoBrokerChartsAreTheSame` walks `amqp-workers/broker` and
  `amqp-leader/broker` and compares the sorted relative paths and each file's bytes. Run
  `go -C examples test .`; it fails, because the folders are not there.

- [ ] **Step 2: Write the broker's chart, and copy it.**
  - The Deployment `rabbitmq` has one replica, the label `app.kubernetes.io/name: rabbitmq`, and
    one container whose image is the value `image`, made required with `required`.
  - The container has the port 5672 and a readiness probe on that TCP port, every second.
  - It has no volume, no security context and no limit. Task 8 measures its memory.
  - The Service `rabbitmq` sends port 5672 to the pod.

  Copy the folder to `examples/amqp-leader/broker`. The test passes. Change one byte of one copy,
  see the test fail, and put the byte back.

- [ ] **Step 3: Write the sample system's chart.**
  - `Chart.yaml` names it `orders`. `values.yaml` holds each value of the README's table with its
    default and one comment line, without `leader` and `lease`, which Task 9 adds.
  - The Deployment has the release's name, `replicas` pods, the label
    `app.kubernetes.io/name` with the release's name, and the annotation
    `rollproof.example/revision` on the pod's template.
  - The container's image is `repository@digest`; each of the two is made required.
  - The container gets one variable for each row of the table that names one, and a readiness
    probe of `GET /readyz` on port 8080, every second.
  - The pod's security settings are the fixture chart's (`fixtures/chart/templates/_pod.tpl`):
    not root, user 65532, no privilege escalation, every capability dropped, the runtime's
    default seccomp profile, and no service account token.

- [ ] **Step 4: Render every chart under both majors.** For `<helm>` as `.tools/helm-3/helm` and
  as `.tools/helm-4/helm`:
  ```
  <helm> template rabbitmq examples/amqp-workers/broker --namespace mq --set image=example.test/rabbitmq@sha256:0000000000000000000000000000000000000000000000000000000000000000
  <helm> template rabbitmq examples/amqp-workers/broker --namespace mq
  <helm> template orders examples/system/chart --namespace orders --set image.repository=example.test/system --set image.digest=sha256:0000000000000000000000000000000000000000000000000000000000000000 --set revision=candidate --set fault=ack-on-receipt
  <helm> template orders examples/system/chart --namespace orders
  ```
  The first prints a Deployment and a Service. The third prints one Deployment whose pod has
  `QUEUE` as `orders.new`, `TRACE` as `publish`, `FAULT` as `ack-on-receipt` and the annotation's
  value `candidate`. The second and the fourth exit non-zero and name the value that is missing.

- [ ] **Step 5: Commit.**
  ```
  go tool floor fix
  go tool floor check
  printf '%s\n' 'Add the charts of the sample system and of the broker, and the test that holds the two broker folders to each other' > WORK/msg-charts
  git add examples/doc.go examples/layout_test.go examples/system/chart examples/amqp-workers/broker examples/amqp-leader/broker
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-charts
  ```
