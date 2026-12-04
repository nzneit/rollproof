import { blocks, codeLines, plain, sentencesWithLines } from "./markdown";
import { movesTo } from "./movemap";
import type { NewSentence, Unit } from "./movemap";
import type { Checked, Finding, Read } from "./result";

// The pages that existed at BASE, and the tool's design.
const OLD_PAGES = [
  "docs/how-it-works.md", "docs/github-actions.md", "docs/registries.md", "docs/testing.md",
  "docs/specs/2026-11-13-rollproof-design.md",
];

// One part of a page that is compared: a sentence by its plain text, or a
// code block by its lines, fences left out. id tells the two apart.
type Part = { id: string; shown: string; line: number; code: boolean };

function idOf(code: boolean, key: string): string {
  return JSON.stringify([code, key]);
}

// The parts of the blocks of a text that are no heading.
function parts(text: string): Part[] {
  return blocks(text).filter((block) => block.kind !== "heading").flatMap((block): Part[] => {
    if (block.kind === "code") {
      // A code block of blocks opens with its fence, so it has lines.
      const lines = codeLines(block.text) as string;
      return [{ id: idOf(true, lines), shown: lines, line: block.line, code: true }];
    }
    return sentencesWithLines(block).map(({ text, line }) =>
      ({ id: idOf(false, plain(text)), shown: plain(text), line, code: false }));
  });
}

// The ids of a text taken as a sentence, and, when it holds a code
// block, as that code block.
function idsOf(text: string): string[] {
  const lines = codeLines(text);
  return lines === undefined ? [idOf(false, plain(text))]
    : [idOf(false, plain(text)), idOf(true, lines)];
}

// The parts of from that to lacks, each taken once for each time that it
// stands in from more often than in to.
function without(from: Part[], to: Part[]): Part[] {
  const left = new Map<string, number>();
  for (const { id } of to) {
    left.set(id, (left.get(id) ?? 0) + 1);
  }
  return from.filter(({ id }) => {
    const count = left.get(id) ?? 0;
    left.set(id, count - 1);
    return count <= 0;
  });
}

// The check pages. A finding is a difference between a page and its text
// at BASE that neither file of the map holds. It counts the sentences that
// differ.
export function pages(units: Unit[], news: NewSentence[], base: Read, read: Read): Checked {
  const findings: Finding[] = [];
  let counted = 0;
  for (const page of OLD_PAGES) {
    const before = parts(base(page));
    const after = parts(read(page));
    const added = without(after, before);
    const removed = without(before, after);
    if (added.length + removed.length === 0) {
      console.log(`Skipped: ${page} has no difference`);
      continue;
    }
    counted += added.length + removed.length;
    const own = news.filter((sentence) => sentence.file === page);
    const gained = new Set([
      ...units.filter((unit) => movesTo(unit, page)).flatMap((unit) => {
        const x = unit.now ?? unit.text;
        if (unit.kind !== "code") {
          return [idOf(false, plain(x))];
        }
        // A code unit with no fence holds no code block, and accepts none.
        const lines = codeLines(x);
        return lines === undefined ? [] : [idOf(true, lines)];
      }),
      ...own.flatMap((sentence) => idsOf(sentence.text)),
    ]);
    const replaced = new Set(own.flatMap((sentence) =>
      sentence.replaces === undefined ? [] : idsOf(sentence.replaces)));
    const kind = (part: Part) => (part.code ? "code block" : "sentence");
    for (const part of added.filter(({ id }) => !gained.has(id))) {
      findings.push({
        where: `${page}:${part.line}`,
        what: `Neither file of the map holds the added ${kind(part)} ${JSON.stringify(part.shown)}.`,
      });
    }
    for (const part of removed.filter(({ id }) => !replaced.has(id))) {
      findings.push({
        where: `${page}:${part.line} at BASE`,
        what: `No new sentence of the map replaces the removed ${kind(part)}`
          + ` ${JSON.stringify(part.shown)}.`,
      });
    }
  }
  return { counted, findings };
}
