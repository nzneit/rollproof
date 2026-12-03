import { blocks, plain, sentencesWithLines } from "./markdown";
import type { NewSentence, Unit } from "./movemap";
import type { Checked, Finding, Read } from "./result";

// The pages that existed at BASE, and the tool's design.
const OLD_PAGES = [
  "docs/how-it-works.md", "docs/github-actions.md", "docs/registries.md", "docs/testing.md",
  "docs/specs/2026-11-13-rollproof-design.md",
];

type Sentence = { text: string; line: number };

// The plain sentences of the blocks of a text that are no heading.
function plainSentences(text: string): Sentence[] {
  return blocks(text).filter((block) => block.kind !== "heading")
    .flatMap(sentencesWithLines).map(({ text, line }) => ({ text: plain(text), line }));
}

// The sentences of from that to lacks, each taken once for each time that
// it stands in from more often than in to.
function without(from: Sentence[], to: Sentence[]): Sentence[] {
  const left = new Map<string, number>();
  for (const { text } of to) {
    left.set(text, (left.get(text) ?? 0) + 1);
  }
  return from.filter(({ text }) => {
    const count = left.get(text) ?? 0;
    left.set(text, count - 1);
    return count <= 0;
  });
}

// A unit whose words a page gains: one that moves to it, is copied to it,
// or is short in the README with its full form moved to it.
function addsTo(unit: Unit, page: string): boolean {
  return unit.page === page && (unit.outcome === "moves" || unit.outcome === "copied"
    || (unit.outcome === "short" && unit.full === "moves"));
}

// The check pages. A finding is a difference between a page and its text
// at BASE that neither file of the map holds. It counts the sentences that
// differ.
export function pages(units: Unit[], news: NewSentence[], base: Read, read: Read): Checked {
  const findings: Finding[] = [];
  let counted = 0;
  for (const page of OLD_PAGES) {
    const before = plainSentences(base(page));
    const after = plainSentences(read(page));
    const added = without(after, before);
    const removed = without(before, after);
    if (added.length + removed.length === 0) {
      console.log(`Skipped: ${page} has no difference`);
      continue;
    }
    counted += added.length + removed.length;
    const own = news.filter((sentence) => sentence.file === page);
    const gained = new Set([
      ...units.filter((unit) => addsTo(unit, page)).map((unit) => plain(unit.now ?? unit.text)),
      ...own.map((sentence) => plain(sentence.text)),
    ]);
    const replaced = new Set(own.map((sentence) => sentence.replaces).filter(
      (replaces) => replaces !== undefined).map(plain));
    for (const { text, line } of added.filter(({ text }) => !gained.has(text))) {
      findings.push({
        where: `${page}:${line}`,
        what: `Neither file of the map holds the added sentence ${JSON.stringify(text)}.`,
      });
    }
    for (const { text, line } of removed.filter(({ text }) => !replaced.has(text))) {
      findings.push({
        where: `${page}:${line} at BASE`,
        what: `No new sentence of the map replaces the removed sentence ${JSON.stringify(text)}.`,
      });
    }
  }
  return { counted, findings };
}
