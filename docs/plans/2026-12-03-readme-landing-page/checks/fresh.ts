import { blocks, codeLines, plain, sentencesWithLines } from "./markdown";
import type { NewSentence, Unit } from "./movemap";
import type { Checked, Finding, Read } from "./result";

// The README and the three new pages, whose every sentence the map holds.
const FILES = ["README.md", "docs/first-run.md", "docs/configuration.md", "docs/background.md"];

function given(value: string | undefined): value is string {
  return value !== undefined;
}

// The check fresh. A finding is a sentence or a code block of the README
// or of a new page that neither file of the map holds. It counts them.
export function fresh(units: Unit[], news: NewSentence[], read: Read): Checked {
  const unitWords = units.flatMap((unit) => [unit.text, unit.now, unit.short])
    .filter(given).map(plain);
  const unitCode = units.filter((unit) => unit.kind === "code")
    .flatMap((unit) => [unit.text, unit.now]).filter(given).map(codeLines).filter(given);
  const findings: Finding[] = [];
  let counted = 0;
  for (const file of FILES) {
    const own = news.filter((sentence) => sentence.file === file).map((sentence) => sentence.text);
    const words = new Set([...unitWords, ...own.map(plain)]);
    const code = new Set([...unitCode, ...own.map(codeLines).filter(given)]);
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
            what: "Neither file of the map holds this code block.",
          });
        }
        continue;
      }
      for (const sentence of sentencesWithLines(block)) {
        counted++;
        if (!words.has(plain(sentence.text))) {
          findings.push({
            where: `${file}:${sentence.line}`,
            what: `Neither file of the map holds the sentence ${JSON.stringify(sentence.text)}.`,
          });
        }
      }
    }
  }
  return { counted, findings };
}
