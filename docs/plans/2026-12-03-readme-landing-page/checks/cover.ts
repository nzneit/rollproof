import type { Unit } from "./movemap";
import type { Checked, Finding } from "./result";

const SHOWN = 40;

function uniform(text: string): string {
  return text.replace(/\s+/g, " ").trim();
}

// The check cover. A finding is the first place where the units, joined in
// order, differ from the README at BASE. It counts units.
export function cover(units: Unit[], base: string): Checked {
  const findings: Finding[] = [];
  // starts: the place in joined where each unit's text begins
  const starts: number[] = [];
  let joined = "";
  for (const unit of units) {
    starts.push(joined === "" ? 0 : joined.length + 1);
    joined = uniform(`${joined} ${unit.text}`);
  }
  const readme = uniform(base);
  if (joined !== readme && units.length > 0) {
    let at = 0;
    while (at < joined.length && at < readme.length && joined[at] === readme[at]) {
      at++;
    }
    // The space that joins two units belongs to the second.
    const holder = starts.findLastIndex((start) => start <= at + 1);
    findings.push({
      where: `map:${units[holder].n}`,
      what: `The units read ${JSON.stringify(joined.slice(at, at + SHOWN))} where the README`
        + ` at BASE reads ${JSON.stringify(readme.slice(at, at + SHOWN))}.`,
    });
  }
  for (const unit of units) {
    if (unit.kind === "code" && !base.includes(unit.text)) {
      findings.push({
        where: `map:${unit.n}`,
        what: "Its code is not in the README at BASE byte for byte.",
      });
    }
  }
  return { counted: units.length, findings };
}
