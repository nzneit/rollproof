import { blocks } from "./markdown";
import type { Checked, Finding, Read } from "./result";

// A citation: a path in code font, a comma, and "section" or "sections"
// with numbers joined by commas and "and". The path is group 1, and the
// numbers are in group 2.
const CITATION = /`([^`\n]+)`,\s+sections?\s+(\d+(?:\s*,\s*\d+)*(?:\s*,?\s+and\s+\d+)?)/gi;

// The check sections. A finding is a citation of a page and a section by
// number whose heading is not the one of BASE. It counts citations.
export function sections(files: string[], base: Read, read: Read): Checked {
  const findings: Finding[] = [];
  let counted = 0;
  const before = headingReader(base, (page) => {
    console.log(`Skipped: the comparison with BASE for ${page}, which BASE does not hold`);
  });
  const now = headingReader(read, () => {});
  for (const file of files) {
    for (const block of blocks(read(file)).filter((found) => found.kind !== "code")) {
      // A quotation's > marks are left out, so that a citation may run across its lines.
      const text = block.text.replace(/^[ \t]*(>[ \t]?)+/gm, "");
      for (const match of text.matchAll(CITATION)) {
        const line = block.line + text.slice(0, match.index).split("\n").length - 1;
        for (const number of match[2].match(/\d+/g) ?? []) {
          counted++;
          const fault = headingFault(match[1], number, before, now);
          if (fault !== undefined) {
            findings.push({ where: `${file}:${line}`, what: fault });
          }
        }
      }
    }
  }
  return { counted, findings };
}

// For a page, the words of its headings in order, or undefined when read
// cannot give it; then missing is called, once for the page.
function headingReader(read: Read, missing: (page: string) => void):
  (page: string) => string[] | undefined {
  const known = new Map<string, string[] | undefined>();
  return (page) => {
    if (!known.has(page)) {
      try {
        known.set(page, blocks(read(page)).filter((block) => block.kind === "heading")
          .map((block) => block.heading));
      } catch {
        missing(page);
        known.set(page, undefined);
      }
    }
    return known.get(page);
  };
}

// The fault of a citation of page and section number, or undefined. Its
// heading is the page's heading whose words begin "<number>. ". If BASE
// has it, the page now has the same words; if not, or the page was not
// there, the page now has one.
function headingFault(page: string, number: string,
  before: (page: string) => string[] | undefined,
  now: (page: string) => string[] | undefined): string | undefined {
  const begins = (heading: string) => heading.startsWith(`${number}. `);
  const is = now(page)?.filter(begins);
  if (is === undefined) {
    return `It cites ${page}, section ${number}, and ${page} is not there.`;
  }
  const was = before(page)?.filter(begins) ?? [];
  if (was.length > 0) {
    return JSON.stringify(is) === JSON.stringify(was) ? undefined
      : `It cites ${page}, section ${number}, whose heading at BASE is ${JSON.stringify(was)}`
        + ` and now is ${JSON.stringify(is)}.`;
  }
  return is.length === 1 ? undefined
    : `It cites ${page}, section ${number}, and ${page} has ${is.length} headings`
      + ` that begin "${number}. ", where one is wanted.`;
}
