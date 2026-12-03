import type { Read } from "./result";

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

// Whether a text is one fenced block and nothing else: its first line
// opens the fence, and its last line closes it. One newline at the very
// end is allowed; a blank line before the opening fence or after the
// closing one makes the text no block, nor does a fence that is not closed.
export function isOneBlock(text: string): boolean {
  const lines = text.split("\n");
  if (text.endsWith("\n")) {
    lines.pop();
  }
  const opening = /^ *(`{3,}|~{3,})/.exec(lines[0]);
  if (opening === null || lines.length < 2 || fences(text).length !== 1) {
    return false;
  }
  const marker = opening[1];
  return new RegExp(`^ *${marker[0]}{${marker.length},} *$`).test(lines[lines.length - 1]);
}

// The lines of the first code block of a text, fences left out, or
// undefined when the text holds no code block.
export function codeLines(text: string): string | undefined {
  return fences(text)[0]?.body;
}

// GitHub's anchor: lower case, each character but a letter, digit, space,
// hyphen or underscore removed, each space a hyphen. seen counts one
// file's anchors; a repeat gets -1, then -2.
export function slug(heading: string, seen: Map<string, number>): string {
  const first = heading.toLowerCase().replace(/[^\p{L}\p{N} _-]/gu, "").replaceAll(" ", "-");
  let anchor = first;
  // As GitHub does, a number is added until the anchor is one not yet given.
  while (seen.has(anchor)) {
    const repeats = (seen.get(first) ?? 0) + 1;
    seen.set(first, repeats);
    anchor = `${first}-${repeats}`;
  }
  seen.set(anchor, 0);
  return anchor;
}

// The text of each link of a text, as [text](target) or ![text](target).
const LINK = /!?\[([^\]]*)\]\(([^)]*)\)/g;

// The parts of the plain sentence, a link as its text, that hold a letter
// or a digit.
export function words(sentence: string): number {
  return plain(sentence.replace(LINK, "$1")).split(" ")
    .filter((part) => /[\p{L}\p{N}]/u.test(part)).length;
}

// One link of a Markdown text: its target, and the line on which it begins.
export type Link = { target: string; line: number };

// The links of a block, [text](target) or ![text](target), in order. A
// title after the target's white space is left out. A code block has
// none. A link inside a code span is taken as a link, so that no link
// that renders is lost to a code span read wrong.
export function linksOf(block: Block): Link[] {
  if (block.kind === "code") {
    return [];
  }
  return [...block.text.matchAll(LINK)].map((match) => ({
    target: match[2].trim().split(/\s+/)[0],
    line: block.line + block.text.slice(0, match.index).split("\n").length - 1,
  }));
}

// The blocks of a file through read, each file read once, or undefined
// for a file that read cannot give; missing is then called, once for
// that file.
export function blockReader(read: Read, missing: (path: string) => void):
  (path: string) => Block[] | undefined {
  const known = new Map<string, Block[] | undefined>();
  return (path) => {
    if (!known.has(path)) {
      try {
        known.set(path, blocks(read(path)));
      } catch {
        missing(path);
        known.set(path, undefined);
      }
    }
    return known.get(path);
  };
}
