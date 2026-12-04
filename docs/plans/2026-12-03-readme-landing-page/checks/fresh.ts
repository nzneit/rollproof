import { blocks, codeLines, plain, sentencesWithLines } from "./markdown";
import { movesTo, shortIsCode } from "./movemap";
import type { NewSentence, Unit } from "./movemap";
import type { Checked, Finding, Read } from "./result";

const README = "README.md";

// The README and the three new pages, whose every sentence the map holds.
const FILES = [README, "docs/first-run.md", "docs/configuration.md", "docs/background.md"];

// The words that a unit has in a file, and whether they are code, or
// undefined when its row places none there. In README.md: X for stays and
// copied, and the short of a short, which is code when it is one fenced
// block and nothing else, and words otherwise, for any unit. On a page: X
// when it moves or is copied there, or is short with its full form moved
// there. X is now, or else text, and is code for a code unit.
function wordsIn(unit: Unit, file: string): { text: string; code: boolean } | undefined {
  const x = { text: unit.now ?? unit.text, code: unit.kind === "code" };
  if (file === README) {
    return unit.outcome === "stays" || unit.outcome === "copied" ? x
      : unit.outcome === "short" && unit.short !== undefined
        ? { text: unit.short, code: shortIsCode(unit) } : undefined;
  }
  return movesTo(unit, file) ? x : undefined;
}

// The check fresh. A finding is a sentence or a code block of the README
// or of a new page that no row of either file of the map places in that
// file. It counts them.
export function fresh(units: Unit[], news: NewSentence[], read: Read): Checked {
  const findings: Finding[] = [];
  let counted = 0;
  for (const file of FILES) {
    const words = new Set<string>();
    const code = new Set<string>();
    const addCode = (text: string) => {
      const lines = codeLines(text);
      if (lines !== undefined) {
        code.add(lines);
      }
    };
    for (const unit of units) {
      const placed = wordsIn(unit, file);
      if (placed?.code === true) {
        addCode(placed.text);
      } else if (placed !== undefined) {
        words.add(plain(placed.text));
      }
    }
    for (const sentence of news.filter((row) => row.file === file)) {
      words.add(plain(sentence.text));
      addCode(sentence.text);
    }
    for (const block of blocks(read(file))) {
      if (block.kind === "heading") {
        continue;
      }
      if (block.kind === "code") {
        counted++;
        // A code block of blocks opens with its fence, so it has lines.
        if (!code.has(codeLines(block.text) as string)) {
          findings.push({
            where: `${file}:${block.line}`,
            what: "No row of the map places this code block in this file.",
          });
        }
        continue;
      }
      for (const sentence of sentencesWithLines(block)) {
        counted++;
        if (!words.has(plain(sentence.text))) {
          findings.push({
            where: `${file}:${sentence.line}`,
            what: `No row of the map places the sentence ${JSON.stringify(sentence.text)}`
              + " in this file.",
          });
        }
      }
    }
  }
  return { counted, findings };
}
