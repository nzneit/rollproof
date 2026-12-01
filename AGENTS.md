## Quality floor
Before every commit, run `go tool floor check` and make it pass.
- Run `go tool floor fix` first. It tidies `go.mod` and `go.sum` and formats the code.
- Never weaken the floor to get to green. Do not edit `floor.json` or delete a test.
- A suppression is `//nolint:<rule> // <reason>` on the one line it is for.
  The reason says why the rule is wrong here.
- Exit code 2 means the check could not run. Do not change code to fix it.
  Report the output.
- If `go tool floor check` prints no `Result:` line, it did not start. Do not change
  code to fix it. Report the output.
- `crap` names a function with too many branches for the share of it that tests
  run. Add tests that run those branches and check their results, or split the
  function. From 30 branches, split it.
