import { expect, test } from "bun:test";
import { fences } from "./markdown";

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
