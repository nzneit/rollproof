// One fault that a check found. where is its place: a file and a line, as
// README.md:12; a row of the map, as map:41; or a step, as workflow step 3.
// what is one sentence.
export type Finding = { where: string; what: string };

// What one check saw. counted is the number of things that it looked at,
// in the check's own unit. A check that looked at nothing has counted 0.
export type Checked = { counted: number; findings: Finding[] };

// The text of a file of the repository, by its path from the root. It
// throws when the file is not there, and the program then prints
// NOT VERIFIED with the path.
export type Read = (path: string) => string;

// Prints each finding as "where: what", then "Counted: n", then the Result
// line: PASS for no finding, FAIL for any, NOT VERIFIED when counted is 0.
// Returns the exit code of that line. It never throws.
export function report(check: string, checked: Checked): 0 | 1 | 2 {
  for (const finding of checked.findings) {
    console.log(`${finding.where}: ${finding.what}`);
  }
  console.log(`Counted: ${checked.counted}`);
  if (checked.counted === 0) {
    console.log(`Result: NOT VERIFIED (${check}): counted nothing`);
    return 2;
  }
  if (checked.findings.length > 0) {
    console.log(`Result: FAIL (${check})`);
    return 1;
  }
  console.log(`Result: PASS (${check})`);
  return 0;
}
