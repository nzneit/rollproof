// The one command for this plan's checks. One run is one check, named by
// the first argument. It prints its findings, what it counted, and a last
// line that begins "Result:". It exits 0 for a pass, 1 for a fail and 2
// when the check is not verified.
import { readFileSync } from "node:fs";
import { cover } from "./cover";
import { fresh } from "./fresh";
import { job } from "./job";
import { atBase, loadMap, loadNew, wellFormed } from "./movemap";
import type { NewSentence, Unit } from "./movemap";
import { pages } from "./pages";
import { placed } from "./placed";
import { report } from "./result";
import type { Checked, Read } from "./result";

const WORKFLOW = ".github/workflows/rollproof-go-install.yml";
const PLAN = "docs/plans/2026-12-03-readme-landing-page";
const MAP = `${PLAN}/move-map.jsonl`;
const NEW = `${PLAN}/new-sentences.jsonl`;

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

// The map's rows that a check looks at, and what it may read. Given a
// path, the units placed in that file and the new sentences of that file,
// and a narrow that makes a Read give "" for every other path.
type Scope = { units: Unit[]; news: NewSentence[]; narrow: (read: Read) => Read };

function scope(path: string | undefined): Scope {
  const units = loadMap(MAP);
  const news = loadNew(NEW);
  if (path === undefined) {
    return { units, news, narrow: (read) => read };
  }
  console.log(`Skipped: every file but ${path}`);
  return {
    units: units.filter((unit) =>
      unit.page === path || (path === "README.md" && unit.in !== undefined)),
    news: news.filter((sentence) => sentence.file === path),
    narrow: (read) => (wanted) => (wanted === path ? read(wanted) : ""),
  };
}

const checks: Record<string, (args: string[]) => Checked> = {
  job: (args) => {
    const at = args.indexOf("--at");
    if (at >= 0 && args[at + 1] === undefined) {
      throw new Error("--at needs a commit");
    }
    const read = at < 0 ? readFile : readAt(args[at + 1]);
    return job(readFile(args[0]), read(WORKFLOW));
  },
  map: () => wellFormed(loadMap(MAP), loadNew(NEW), readFile),
  cover: () => cover(loadMap(MAP), atBase("README.md")),
  placed: (args) => placed(scope(args[0]).units, readFile),
  fresh: (args) => {
    const { units, news, narrow } = scope(args[0]);
    return fresh(units, news, narrow(readFile));
  },
  pages: (args) => {
    const { units, news, narrow } = scope(args[0]);
    return pages(units, news, narrow(atBase), narrow(readFile));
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
  // One line, so that the last line printed begins "Result:".
  const message = (error instanceof Error ? error.message : String(error))
    .replace(/\s+/g, " ").trim();
  console.log(`Result: NOT VERIFIED (${name}): ${message}`);
  process.exit(2);
}
