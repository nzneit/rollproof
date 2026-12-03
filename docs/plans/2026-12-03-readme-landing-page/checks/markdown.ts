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
