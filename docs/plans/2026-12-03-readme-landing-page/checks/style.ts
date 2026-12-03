import { blocks, plain, sentencesWithLines, words } from "./markdown";
import type { Block } from "./markdown";
import type { Unit } from "./movemap";
import type { Checked, Finding, Read } from "./result";

const README = "README.md";
const FIRST_RUN_PAGE = "docs/first-run.md";

// The section of the README at BASE whose sentences keep their own limit.
const FIRST_RUN = "First run";

// The most words of a sentence of the README, and of one from "First run".
const LIMIT = 25;
const FIRST_RUN_LIMIT = 20;

// The most sentences of a paragraph or an item of the README.
const MOST_SENTENCES = 3;

// The section of the README that needs no closing line.
const NO_CLOSING = "Documentation";

const CLOSING = /^(More|Sources):/;

// The check style. A finding is a sentence over its limit, a paragraph or
// an item of more than three sentences, or a section of the README with no
// closing line. It counts sentences.
export function style(units: Unit[], read: Read): Checked {
  const findings: Finding[] = [];
  let counted = 0;
  const fromFirstRun = new Set(units.filter((unit) => unit.section === FIRST_RUN)
    .flatMap((unit) => [unit.now, unit.short, unit.text])
    .filter((x) => typeof x === "string").map(plain));
  for (const file of [README, FIRST_RUN_PAGE]) {
    const found = blocks(read(file));
    const add = (line: number, what: string) => findings.push({ where: `${file}:${line}`, what });
    for (const block of found.filter((one) => one.kind === "paragraph" || one.kind === "item")) {
      const each = sentencesWithLines(block);
      counted += each.length;
      if (file === README && each.length > MOST_SENTENCES) {
        add(block.line, `This ${block.kind} has ${each.length} sentences, where`
          + ` ${MOST_SENTENCES} at most are wanted.`);
      }
      for (const { text, line } of each) {
        const limit = fromFirstRun.has(plain(text)) ? FIRST_RUN_LIMIT
          : file === README ? LIMIT : Infinity;
        const count = words(text);
        if (count > limit) {
          add(line, `The sentence ${JSON.stringify(plain(text))} has ${count} words, where`
            + ` ${limit} at most are wanted.`);
        }
      }
    }
    if (file === README) {
      closingFaults(found, add);
      listUses(found);
    }
  }
  return { counted, findings };
}

// Each ## section but "Documentation" ends with its closing line: a
// paragraph whose first and last lines begin More: or Sources:. A ###
// heading does not end a ## section. The top of the page needs none.
function closingFaults(found: Block[], add: (line: number, what: string) => void) {
  found.forEach((block, i) => {
    if (block.kind !== "heading" || !/^##(\s|$)/.test(block.text) || block.heading === NO_CLOSING) {
      return;
    }
    let end = i + 1;
    const endsSection = (next: Block) => next.kind === "heading" && /^#{1,2}(\s|$)/.test(next.text);
    while (end < found.length && !endsSection(found[end])) {
      end++;
    }
    // A heading, a row, a code block or an item begins with no More: or Sources:.
    const lines = found[end - 1].text.split("\n");
    if (!CLOSING.test(lines[0]) || !CLOSING.test(lines[lines.length - 1])) {
      add(block.line, `The section "${block.heading}" does not end with a line that begins`
        + " More: or Sources:.");
    }
  });
}

// Prints one Listed line for each sentence of a heading, a paragraph, an
// item or a row of the README that holds "first release", in any case.
function listUses(found: Block[]) {
  for (const block of found.filter((one) => one.kind !== "code")) {
    for (const { text, line } of sentencesWithLines(block)) {
      if (/first release/i.test(plain(text))) {
        console.log(`Listed: ${README}:${line}: ${plain(text)}`);
      }
    }
  }
}
