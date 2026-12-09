# Task 2: the Service that leads to the probe, and open points 1 and 4

Read the plan's `README.md`, the spec's sections 7 ("Example 2") and 9 ("Open points"), and the
contract's sections 7, 9 and 10 first. The task builds no Go code. One run with a stock busybox as
the probe settles both points before any example rests on them (decision 9).

**What the run shows.** A caller in a namespace of its own connects to the Service every 0.2 s.
The probe logs each connection with its second. When the tool asks the probe to stop, the probe
goes on listening for 7 s and then writes one last line.

- Open point 1 holds when connections arrive before the stop, and also in the seconds after it.
- Open point 4 holds when that last line is in `evidence/probe.log`.

busybox 1.37.0's `nc` listens with `-l -p` as user 65532 (run on 2026-12-09, in the image that
the suite keeps as `rollproof-fixture-busybox:1.37.0`).

### Task 2: The probe's Service; open points 1 and 4

**Files:**
- Create: `examples/amqp-leader/probe-service/Chart.yaml`, `values.yaml`,
  `templates/service.yaml`
- Create: `PLAN/open-points/service-and-note.yaml`
- Create: `PLAN/record.md`

**Interfaces:**
- Consumes: the tool as it is; `fixtures/chart` and `fixtures/service`; `.tools/` from
  `go run ./hack/fetchhelm`.
- Produces: `module examples/amqp-leader/probe-service`
  A chart with one Service, in the release's namespace. The Service selects
  every probe pod by the tool's label and sends its port to a numbered port
  of the pod. It hides the label from the configuration that installs it.
- Produces: `values name, port, targetPort`
  name is the Service's name, orders-downstream by default. port is what a
  caller names, 80 by default. targetPort is the port the probe's program
  listens on, 8080 by default; a number below 1024 fails the render.
- Produces: `PLAN/record.md, "Open point 1" and "Open point 4"`
  What the run showed: the command, the engine and the versions, the counts
  of connections before and after the stop, whether the last line is in
  probe.log, and the date.

- [ ] **Step 1: The branch.** Run `git fetch origin`. When pull request 1 is merged, run
  `git switch -c message-system-examples-2 origin/main`. When the maintainer said to go on before
  the merge, run `git switch -c message-system-examples-2 message-system-examples`.

- [ ] **Step 2: Write the chart.** `Chart.yaml`: `apiVersion: v2`, `name: probe-service`,
  `type: application`, `version: 0.1.0`, and a description of one sentence. The Service has the
  name of the value `name`, the selector `app.kubernetes.io/name: rollproof-probe`, and one port
  named `http` from `port` to `targetPort`, written as a number. The template calls `fail` with a
  sentence that names 1024 when `targetPort` is below it. Check the render under both majors:
  ```
  .tools/helm-3/helm template probe-service examples/amqp-leader/probe-service --namespace rollproof-probe
  .tools/helm-4/helm template probe-service examples/amqp-leader/probe-service --namespace rollproof-probe
  .tools/helm-4/helm template probe-service examples/amqp-leader/probe-service --set targetPort=80
  ```
  The first two print one Service with `targetPort: 8080`. The third exits non-zero with the
  sentence.

- [ ] **Step 3: Write the run's configuration**, `PLAN/open-points/service-and-note.yaml`:
  ```yaml
  # Open points 1 and 4 of docs/specs/2026-12-06-message-system-examples-design.md, section 9.
  # A caller in a namespace of its own connects to the probe's Service every 0.2 s. The probe is
  # a stock busybox: it logs each connection, goes on listening for 7 s after the tool asked it
  # to stop, and then writes one last line. Every path is relative to this file.
  version: 1
  images:
    previous:  { local: rollproof-fixture:previous }
    candidate: { local: rollproof-fixture:candidate }
    busybox:   { archive: ../../../../.tools/busybox-1.37.0.tar }
  setup:
    - [helm, upgrade, --install, probe-service, ../../../../examples/amqp-leader/probe-service,
       --namespace, rollproof-probe, --wait]
    - [kubectl, create, namespace, caller]
    - [kubectl, run, caller, --namespace, caller, --image, "${images.busybox.ref}",
       --restart=Never, --command, --, sh, -c,
       "while true; do nc -z -w1 orders-downstream.rollproof-probe 80; sleep 0.2; done"]
  deploy:
    namespace: orders
    helm:
      release: orders
      previous:
        chart: ../../../../fixtures/chart
        values:
          - image: { repository: "${images.previous.repository}", digest: "${images.previous.digest}" }
      candidate:
        chart: ../../../../fixtures/chart
        values:
          - image: { repository: "${images.candidate.repository}", digest: "${images.candidate.digest}" }
  probe:
    custom:
      image: "${images.busybox.ref}"
      command:
        - sh
        - -c
        - |
          stop=""
          trap 'stop=$(date +%s); echo "stop asked at $stop"' TERM
          ( while true; do echo '{"ok":true}'; sleep 0.1; done ) &
          while true; do
            nc -l -p 8080 </dev/null >/dev/null
            echo "call at $(date +%s)"
            if [ -n "$stop" ] && [ $(( $(date +%s) - stop )) -ge 7 ]; then
              echo "msgprobe: done sent=0"
              exit 0
            fi
          done
  ```
  The shell runs its trap when `nc` returns, which is at the next connection.

- [ ] **Step 4: Build what the run needs.** From the repository's root:
  ```
  go run ./hack/fetchhelm
  env CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o bin/rollproof ./cmd/rollproof
  env CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=previous" -o bin/svc ./fixtures/service
  ENGINE build -t rollproof-fixture:previous -f fixtures/service/Dockerfile bin
  env CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=candidate" -o bin/svc ./fixtures/service
  ENGINE build -t rollproof-fixture:candidate -f fixtures/service/Dockerfile bin
  ```
  When `.tools/busybox-1.37.0.tar` is not there, make it as the suite does, with the reference
  `busyboxRef` of `e2e/harness_test.go`:
  ```
  ENGINE pull --platform linux/amd64 <busyboxRef>
  ENGINE tag <busyboxRef> rollproof-fixture-busybox:1.37.0
  ENGINE save -o .tools/busybox-1.37.0.tar rollproof-fixture-busybox:1.37.0
  ```
  Make `WORK/path` with two links, `helm` to `.tools/helm-4/helm` and `kubectl` to
  `.tools/kubectl`, each by its absolute path.

- [ ] **Step 5: Run.** `<work>` is the absolute path of `WORK`.
  ```
  env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0 PATH=<work>/path:/usr/local/bin:/usr/bin:/bin ./bin/rollproof run -f PLAN/open-points/service-and-note.yaml --name op1 --out <work>/op1
  ```
  Expected: `rollproof: PASS`, and exit code 0. Any other verdict is read from the report and
  `<work>/op1/evidence` before anything is changed; a `setup-failed` shows the command's output in
  `evidence/commands/`.

- [ ] **Step 6: Read what the run showed.** In `<work>/op1/evidence/probe.log`:
  ```
  grep -c "call at" <work>/op1/evidence/probe.log
  grep "stop asked at" <work>/op1/evidence/probe.log
  grep -c "msgprobe: done sent=0" <work>/op1/evidence/probe.log
  ```
  `S` is the number in the line `stop asked at S`. Count the lines `call at N` with `N` above `S`,
  and the distinct values of `N` among them. Then apply this table.

  | What `probe.log` holds | What it means | What to do |
  | --- | --- | --- |
  | 100 calls or more in all; 10 or more with `N` above `S`, in 5 distinct seconds or more | Open point 1 holds: the Service reaches the pod, also while it stops | Go on |
  | Calls before `S`, and no `stop asked` line or no call above `S` | The Service leaves a pod that stops | Add `publishNotReadyAddresses: true` to the chart's Service, run again, and record both runs (decision 20) |
  | The same after that change | Example 2's trace needs another design | Stop and report to the maintainer |
  | No call at all | The Service, the label or the caller is wrong | Read `evidence/commands/` and the Service's render; this is a fault of the run, not a finding |
  | The line `msgprobe: done sent=0` is there | Open point 4 holds: a line written 7 s after the stop is in `probe.log` | Go on |
  | `stop asked` is there, and that line is not | The tool's evidence loses lines of the stop | Write it under "Needs of the tool", stop and report |

- [ ] **Step 7: Write the record.** Make `PLAN/record.md` with the headings of "Files that pass
  between tasks". Under "Open point 1" and "Open point 4" write: what was checked, in one
  sentence; the command of Step 5 with `<work>` left as it stands; the engine and its version,
  the Helm version, the Kubernetes version from the report's first line; the three counts and `S`;
  what the table says; `DATE`. Under "Needs of the tool", write the one need that the spec names
  already (section 11): a deadline above 8 s needs a tool whose time for a probe to stop can be
  set. Every other heading gets the line "To come in Task N", with the task's number.

- [ ] **Step 8: Commit.**
  ```
  go tool floor fix
  go tool floor check
  printf '%s\n' 'Add the Service that leads to the probe, and record what a run showed of open points 1 and 4' > WORK/msg-open-points
  git add examples/amqp-leader/probe-service PLAN/open-points/service-and-note.yaml PLAN/record.md
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-open-points
  ```
  The floor ends `Result: PASS`; it judges no file of this commit, because none is Go.
