// One fenced code block of a Markdown text. lang is the first word after
// the opening fence, or "". line is the opening fence's line, from 1.
// body is the lines between the fences, without the fence's indentation.
export type Fence = { lang: string; line: number; body: string };

// The fenced code blocks of a Markdown text, in order. A fence inside
// another fence's body is part of that body, and is not a block.
export function fences(text: string): Fence[] {
  const lines = text.split("\n");
  if (text.endsWith("\n")) {
    lines.pop();
  }
  const found: Fence[] = [];
  let i = 0;
  while (i < lines.length) {
    const opening = /^( *)(`{3,}|~{3,})(.*)$/.exec(lines[i]);
    if (opening === null) {
      i++;
      continue;
    }
    const [, indent, marker, info] = opening;
    const closing = new RegExp(`^ *${marker[0]}{${marker.length},} *$`);
    const body: string[] = [];
    let j = i + 1;
    while (j < lines.length && !closing.test(lines[j])) {
      body.push(lines[j].replace(new RegExp(`^ {0,${indent.length}}`), ""));
      j++;
    }
    found.push({ lang: info.trim().split(/\s+/)[0], line: i + 1, body: body.join("\n") });
    i = j + 1;
  }
  return found;
}

// A block of Markdown: its first line, its lines as written, and the
// words of the nearest heading above, of any level, without the # marks.
// A heading's heading is its own words.
export type Block = {
  kind: "heading" | "paragraph" | "item" | "row" | "code";
  line: number;
  text: string;
  heading: string;
};

const BLANK = /^\s*(>\s*)*$/;
const HEADING = /^#{1,6}(\s|$)/;
const ITEM = /^\s*([-*]|\d+\.)\s/;
// The marker that begins an item, with the white space around it.
const ITEM_MARKER = /^\s*([-*]|\d+\.)\s+/;
const ROW = /^\s*\|/;
const DELIMITER = /^\s*\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)*\|?\s*$/;

// The blocks in order. A code block is one block with its fences, and
// holds no heading. A table's first two lines are one row. An item is a
// line that begins with -, * or a number and a full stop, with the lines
// below it that are not blank and have no marker. A line that holds only
// the > of a quotation is blank.
export function blocks(text: string): Block[] {
  const lines = text.split("\n");
  if (text.endsWith("\n")) {
    lines.pop();
  }
  // codeEnd: for each line that opens a code block, the index of its last line
  const codeEnd = new Map<number, number>();
  for (const fence of fences(text)) {
    codeEnd.set(fence.line - 1, lastLineOf(fence, lines));
  }
  const marked = (i: number) =>
    codeEnd.has(i) || HEADING.test(lines[i]) || ITEM.test(lines[i]) || ROW.test(lines[i]);
  const found: Block[] = [];
  let heading = "";
  let i = 0;
  while (i < lines.length) {
    const add = (kind: Block["kind"], last: number) => {
      found.push({ kind, line: i + 1, text: lines.slice(i, last + 1).join("\n"), heading });
      i = last + 1;
    };
    const end = codeEnd.get(i);
    if (end !== undefined) {
      add("code", end);
    } else if (BLANK.test(lines[i])) {
      i++;
    } else if (HEADING.test(lines[i])) {
      heading = lines[i].replace(/^#+/, "").trim();
      add("heading", i);
    } else if (ROW.test(lines[i])) {
      add("row", i + 1 < lines.length && DELIMITER.test(lines[i + 1]) ? i + 1 : i);
    } else {
      let last = i;
      while (last + 1 < lines.length && !BLANK.test(lines[last + 1]) && !marked(last + 1)) {
        last++;
      }
      add(ITEM.test(lines[i]) ? "item" : "paragraph", last);
    }
  }
  return found;
}

// The index of a fence's closing line, or of the text's last line when the
// fence is not closed. Each line of the body is one line of the text.
function lastLineOf(fence: Fence, lines: string[]): number {
  const opening = fence.line - 1;
  const after = lines[opening + 1];
  const bodyLines = fence.body !== "" ? fence.body.split("\n").length
    : after !== undefined && after.trim() === "" ? 1 : 0;
  return Math.min(opening + bodyLines + 1, lines.length - 1);
}

// A sentence ends at ., ? or ! when white space and then a capital, a
// backtick, a quote, a bracket, a digit or an asterisk follows. The
// marker of an item ends none. A heading, a row or a code block gives one
// string.
export function sentences(block: Block): string[] {
  if (block.kind === "heading" || block.kind === "row" || block.kind === "code") {
    return [block.text];
  }
  // The marker, as written, stays with the first sentence.
  const marker = block.kind === "item" ? (ITEM_MARKER.exec(block.text)?.[0] ?? "") : "";
  // A split at the end of a line of a quotation takes the > of the next.
  const found = block.text.slice(marker.length)
    .split(/(?<=[.?!])(?:[ \t]*\n[ \t]*(?:>[ \t]*)+|\s+)(?=[A-Z`"'“‘[(0-9*])/);
  found[0] = marker + found[0];
  return found;
}

// The text with white space made uniform, without the marker that begins
// an item or a line of a quotation, and with each bar of a row made a
// space.
export function plain(text: string): string {
  return text
    .replace(/^[ \t]*(>[ \t]?)+/gm, "")
    .replace(ITEM_MARKER, "")
    .replaceAll("|", " ")
    .replace(/\s+/g, " ")
    .trim();
}

// Each sentence of a block, as sentences gives it, with the line on which
// it begins.
export function sentencesWithLines(block: Block): { text: string; line: number }[] {
  let from = 0;
  return sentences(block).map((text) => {
    const at = block.text.indexOf(text, from);
    from = at + text.length;
    return { text, line: block.line + block.text.slice(0, at).split("\n").length - 1 };
  });
}

// The lines of the first code block of a text, fences left out, or
// undefined when the text holds no code block.
export function codeLines(text: string): string | undefined {
  return fences(text)[0]?.body;
}
