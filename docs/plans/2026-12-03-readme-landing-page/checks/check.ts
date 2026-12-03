// The one command for this plan's checks. One run is one check, named by
// the first argument. It prints its findings, what it counted, and a last
// line that begins "Result:". It exits 0 for a pass, 1 for a fail and 2
// when the check is not verified.
import { readFileSync } from "node:fs";
import { job } from "./job";
import { report } from "./result";
import type { Checked, Read } from "./result";

const WORKFLOW = ".github/workflows/rollproof-go-install.yml";

const readFile: Read = (path) => readFileSync(path, "utf8");

// A Read of the repository as it stood at a commit, through git show.
function readAt(commit: string): Read {
  return (path) => {
    const shown = Bun.spawnSync(["git", "show", `${commit}:${path}`]);
    if (shown.exitCode !== 0) {
      throw new Error(shown.stderr.toString().trim());
    }
    return shown.stdout.toString();
  };
}

const checks: Record<string, (args: string[]) => Checked> = {
  job: (args) => {
    const at = args.indexOf("--at");
    const read = at < 0 ? readFile : readAt(args[at + 1]);
    return job(readFile(args[0]), read(WORKFLOW));
  },
};

const [name = "", ...args] = process.argv.slice(2);
const check = Object.hasOwn(checks, name) ? checks[name] : undefined;
if (check === undefined) {
  console.log(`Result: NOT VERIFIED (${name}): no such check`);
  process.exit(2);
}
try {
  process.exit(report(name, check(args)));
} catch (error) {
  const message = error instanceof Error ? error.message : String(error);
  console.log(`Result: NOT VERIFIED (${name}): ${message}`);
  process.exit(2);
}
