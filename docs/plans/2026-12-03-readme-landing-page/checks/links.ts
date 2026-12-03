import { posix } from "node:path";
import { blocks, linksOf, slug } from "./markdown";
import type { Checked, Finding, Read } from "./result";

// The check links. A finding is a relative link or an anchor that names no
// file or no heading. It counts links.
export function links(files: string[], read: Read): Checked {
  const findings: Finding[] = [];
  let counted = 0;
  let otherSites = 0;
  const anchorsOf = anchorReader(read);
  for (const file of files) {
    for (const { target, line } of blocks(read(file)).flatMap(linksOf)) {
      if (/^https?:/i.test(target)) {
        otherSites++;
        continue;
      }
      counted++;
      const fault = linkFault(file, target, anchorsOf);
      if (fault !== undefined) {
        findings.push({ where: `${file}:${line}`, what: fault });
      }
    }
  }
  if (otherSites > 0) {
    console.log(`Skipped: ${otherSites} links to other sites`);
  }
  return { counted, findings };
}

// For a path, the anchors of its headings in order, or undefined when read
// cannot give the file. It reads each file once.
function anchorReader(read: Read): (path: string) => string[] | undefined {
  const known = new Map<string, string[] | undefined>();
  return (path) => {
    if (!known.has(path)) {
      let text: string | undefined;
      try {
        text = read(path);
      } catch {
        text = undefined;
      }
      const seen = new Map<string, number>();
      known.set(path, text === undefined ? undefined : blocks(text)
        .filter((block) => block.kind === "heading")
        .map((block) => slug(block.heading, seen)));
    }
    return known.get(path);
  };
}

// The fault of a link of file to target, or undefined. The path of the
// target starts at file's folder; a target with no path is file itself.
function linkFault(file: string, target: string,
  anchorsOf: (path: string) => string[] | undefined): string | undefined {
  if (target === "") {
    return "The link has no target.";
  }
  const hash = target.indexOf("#");
  const pathPart = hash < 0 ? target : target.slice(0, hash);
  const path = pathPart === "" ? file : posix.join(posix.dirname(file), pathPart);
  // A path from the root, or one above it, is no path within the repository's files.
  if (pathPart.startsWith("/") || path === ".." || path.startsWith("../")) {
    return `The link ${target} names a place that is not a path from its file's folder.`;
  }
  const anchors = anchorsOf(path);
  if (anchors === undefined) {
    return `The link ${target} names ${path}, which is not there.`;
  }
  if (hash >= 0 && !anchors.includes(target.slice(hash + 1))) {
    return `The link ${target} names no heading of ${path}.`;
  }
  return undefined;
}
