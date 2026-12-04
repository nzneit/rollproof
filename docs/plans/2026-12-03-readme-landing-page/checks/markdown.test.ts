import { expect, test } from "bun:test";
import {
  blockReader, blocks, codeLines, fences, isOneBlock, linksOf, plain, sentences,
  sentencesWithLines, slug, words,
} from "./markdown";
import type { Block } from "./markdown";

test("fences finds each block in order, with its language and line", () => {
  expect(fences("# T\n\n```yaml\na: 1\n```\n\ntext\n\n```\nb\nc\n```\n")).toEqual([
    { lang: "yaml", line: 3, body: "a: 1" }, { lang: "", line: 9, body: "b\nc" }]);
});

test("fences keeps a fence inside a longer fence as part of the body", () => {
  expect(fences("````markdown\n```yaml\njobs: {}\n```\n````\n")).toEqual([
    { lang: "markdown", line: 1, body: "```yaml\njobs: {}\n```" }]);
});

test("fences takes the indentation of an indented fence off its body", () => {
  expect(fences("- item\n\n  ```yaml\n  a: 1\n  ```\n")).toEqual([
    { lang: "yaml", line: 3, body: "a: 1" }]);
});

test("blocks", () => {
  const found = blocks("# T\n\nOne. Two.\n\n- a\n  b\n\n| x |\n| --- |\n| 1 |\n\n```sh\nls\n```\n");
  expect(found.map((block) => block.kind))
    .toEqual(["heading", "paragraph", "item", "row", "row", "code"]);
  expect(found.map((block) => block.line)).toEqual([1, 3, 5, 8, 10, 12]);
  expect(found[2].text).toBe("- a\n  b");
  expect(found[3].text).toBe("| x |\n| --- |");
  expect(found[5].text).toBe("```sh\nls\n```");
  expect(found.map((block) => block.heading)).toEqual(["T", "T", "T", "T", "T", "T"]);
});

test("blocks quote", () => {
  const found = blocks("> A a. B b.\n>\n> C c.\n");
  expect(found.map((block) => [block.kind, block.line]))
    .toEqual([["paragraph", 1], ["paragraph", 3]]);
});

test("blocks keeps a heading inside a code block out of the headings", () => {
  const found = blocks("# T\n\n```md\n# Not\n```\n\nIt ran.\n\n## U\n\n```\n\n```\n");
  expect(found.map((block) => [block.kind, block.line, block.heading])).toEqual([
    ["heading", 1, "T"], ["code", 3, "T"], ["paragraph", 7, "T"], ["heading", 9, "U"],
    ["code", 11, "U"]]);
  expect(found[4].text).toBe("```\n\n```");
});

test("blocks ends an item at the next marker", () => {
  const found = blocks("- a\n- b\n1. c\nd\n");
  expect(found.map((block) => block.text)).toEqual(["- a", "- b", "1. c\nd"]);
});

test("sentences", () => {
  const block: Block = {
    kind: "paragraph", line: 1, text: "It ran. `go` builds it. See 1.27. Done", heading: "",
  };
  expect(sentences(block)).toEqual(["It ran.", "`go` builds it.", "See 1.27.", "Done"]);
});

test("sentences gives a heading, a row or a code block whole", () => {
  for (const kind of ["heading", "row", "code"] as const) {
    expect(sentences({ kind, line: 1, text: "A. B.", heading: "" })).toEqual(["A. B."]);
  }
});

test("plain", () => {
  expect(plain("  - a   b")).toBe("a b");
  expect(plain("| x | y |")).toBe("x y");
  expect(plain("1. Set up.")).toBe("Set up.");
  expect(plain("> A a.")).toBe("A a.");
});

test("sentencesWithLines gives the line on which each sentence begins", () => {
  const block: Block = { kind: "paragraph", line: 3, text: "A a. B b.\nC c.", heading: "" };
  expect(sentencesWithLines(block)).toEqual(
    [{ text: "A a.", line: 3 }, { text: "B b.", line: 3 }, { text: "C c.", line: 4 }]);
});

test("codeLines gives a code block's lines without its fences", () => {
  expect(codeLines("  ```sh\n  ls\n  ```")).toBe("ls");
  expect(codeLines("No code.")).toBeUndefined();
});

test("blocks runs a code block that is not closed to the end of the text", () => {
  expect(blocks("# T\n\n```sh\nls\n")).toEqual([
    { kind: "heading", line: 1, text: "# T", heading: "T" },
    { kind: "code", line: 3, text: "```sh\nls", heading: "T" }]);
});

// A block of the given kind and text, at line 1, under no heading.
function block(kind: Block["kind"], text: string): Block {
  return { kind, line: 1, text, heading: "" };
}

test("sentences begins a sentence at emphasis", () => {
  expect(sentences(block("paragraph", "A *transition* is one. *A window* is two.")))
    .toEqual(["A *transition* is one.", "*A window* is two."]);
});

test("sentences ends no sentence at the marker of an item", () => {
  expect(sentences(block("item", "1. Set up. Next one."))).toEqual(["1. Set up.", "Next one."]);
  expect(sentences(block("item", "1. **Set up.** The tool starts.")))
    .toEqual(["1. **Set up.** The tool starts."]);
  expect(sentences(block("item", "- **Pass.** All four hold. The list is below.")))
    .toEqual(["- **Pass.** All four hold.", "The list is below."]);
});

test("sentences splits an item with no marker as a paragraph", () => {
  expect(sentences(block("item", "Set up. Next one."))).toEqual(["Set up.", "Next one."]);
});

test("sentences ends no sentence at a stop with ** straight after it", () => {
  expect(sentences(block("paragraph", "**Five words.** A *transition* is one.")))
    .toEqual(["**Five words.** A *transition* is one."]);
});

test("sentences begins a sentence at a quote or a bracket", () => {
  expect(sentences(block("paragraph", 'It ran. "Go" ran. (Then) it stopped. [See](x) more.')))
    .toEqual(["It ran.", '"Go" ran.', "(Then) it stopped.", "[See](x) more."]);
});

test("sentences takes the > of the next line of a quotation", () => {
  const quoted = block("paragraph", "> A a.\n> B b.");
  expect(sentences(quoted)).toEqual(["> A a.", "B b."]);
  expect(sentencesWithLines(quoted)).toEqual([{ text: "> A a.", line: 1 }, { text: "B b.", line: 2 }]);
});

test("slug", () => {
  expect(slug("What you need, and what it cannot test yet", new Map()))
    .toBe("what-you-need-and-what-it-cannot-test-yet");
});

test("slug dash", () => {
  expect(slug("`rollproof run` — exits", new Map())).toBe("rollproof-run--exits");
});

test("slug repeats", () => {
  const seen = new Map<string, number>();
  expect(["Windows", "Windows", "Windows"].map((heading) => slug(heading, seen)))
    .toEqual(["windows", "windows-1", "windows-2"]);
});

test("words", () => {
  expect(words("It runs [the tool](a.md) now.")).toBe(5);
  expect(words("- a · b")).toBe(2);
});

test("slug keeps a letter or a digit of any script", () => {
  expect(slug("Café № 2 — Привет_1", new Map())).toBe("café--2--привет_1");
});

test("slug adds a number past an anchor that a heading already gave", () => {
  const seen = new Map<string, number>();
  expect(["A", "A 1", "A", "A 1"].map((heading) => slug(heading, seen)))
    .toEqual(["a", "a-1", "a-2", "a-1-1"]);
});

test("words takes a link as its text, and a letter or a digit of any script", () => {
  expect(words("See [→](a.md) now.")).toBe(2);
  expect(words("Это работает 2 раза.")).toBe(4);
});

test("words leaves out the marker of an item", () => {
  expect(words("1. Set it up.")).toBe(3);
});

test("linksOf gives each link's target and line, a title left out", () => {
  const text = 'See [a](a.md#x) and\n![b](b.png "B") or `[c](c.md)`.';
  expect(linksOf({ kind: "paragraph", line: 4, text, heading: "" })).toEqual([
    { target: "a.md#x", line: 4 }, { target: "b.png", line: 5 }, { target: "c.md", line: 5 }]);
  expect(linksOf({ kind: "code", line: 1, text: "```\n[d](d.md)\n```", heading: "" })).toEqual([]);
});

test("blockReader gives a file's blocks, reading it once, and undefined for a file read cannot give", () => {
  const asked: string[] = [];
  const missed: string[] = [];
  const blocksOf = blockReader((path) => {
    asked.push(path);
    if (path !== "a.md") {
      throw new Error(`${path} is not there`);
    }
    return "# A\n\nIt ran.\n";
  }, (path) => missed.push(path));
  expect(blocksOf("a.md")?.map((block) => block.kind)).toEqual(["heading", "paragraph"]);
  expect(blocksOf("a.md")).toHaveLength(2);
  expect(blocksOf("b.md")).toBeUndefined();
  expect(blocksOf("b.md")).toBeUndefined();
  expect(asked).toEqual(["a.md", "b.md"]);
  expect(missed).toEqual(["b.md"]);
});

test("isOneBlock takes one closed fenced block and nothing else", () => {
  expect(isOneBlock("```text\na\n```")).toBe(true);
  expect(isOneBlock("```text\na\n```\n")).toBe(true);
  expect(isOneBlock("```\n```")).toBe(true);
  expect(isOneBlock("```text\na\n```\nThen run it.")).toBe(false);
  expect(isOneBlock("```text\na")).toBe(false);
  expect(isOneBlock("````text\na\n```")).toBe(false);
  expect(isOneBlock("Run ls.")).toBe(false);
  expect(isOneBlock("Run:\n```sh\nls\n```")).toBe(false);
});

test("isOneBlock takes no block with a blank line before or after it", () => {
  expect(isOneBlock("\n```text\na\n```")).toBe(false);
  expect(isOneBlock("```text\na\n```\n\n")).toBe(false);
});
