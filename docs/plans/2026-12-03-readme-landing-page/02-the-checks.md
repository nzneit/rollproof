# Tasks 5 and 6: the map's checks and the page's checks

Read the plan's `README.md` and the spec's sections 6 to 8 first. Task 5 rests on Task 4, and
Task 6 on Task 5. Task 1 left `PLAN/checks/check.ts`, `result.ts`, `markdown.ts` (`fences`) and
`job.ts`. A check is one file with one exported function, a test file beside it, and one line in
`check.ts` like that of `job`. In a test, `read` looks a path up in an object of texts and throws
for a path it lacks, and `spyOn(console, "log")` sees a printed line. Besides its table, each
check has a test `<check> empty` (no rows, no files, every text `""`; counted 0) and a test
`<check> right` (the right input of its step; no finding). A test step ends with
`bun test PLAN/checks/<name>.test.ts` failing; a code step ends with it passing.

### Task 5: the map's checks

**Files:**
- Create: `PLAN/checks/movemap.ts`, `cover.ts`, `placed.ts`, `fresh.ts`, `pages.ts`, each with a
  `.test.ts` file beside it
- Modify: `PLAN/checks/markdown.ts`, `markdown.test.ts`, `check.ts`
- Test: `bun test PLAN/checks`

**Interfaces:**
- Consumes: Task 1's `Finding`, `Checked`, `report`, `Read`, `fences`; Task 4's merge.
- Produces: `module docs/plans/2026-12-03-readme-landing-page/checks/movemap.ts`
  The move map's rows and loaders, the pages, and a file at BASE.
- Produces: `type Unit = { n: number; section: string; kind: "heading"|"sentence"|"item"|"row"|"code"; text: string; lead?: number; outcome?: "stays"|"short"|"moves"|"copied"|"there"|"retired"; in?: string; page?: string; heading?: string; full?: "moves"|"there"; short?: string; now?: string; changed?: ("citation"|"pointer"|"reference"|"form")[]; quote?: string; cite?: "beside"|"closing"|"none"; why?: "points"|"false"|"heading"; instead?: string }`
  One row of move-map.jsonl, with the fields of the plan's table.
- Produces: `type NewSentence = { file: string; text: string; kind: "job"|"authority"|"opening"|"row"|"connects"|"corrects"|"amends"|"restates"; source: string; replaces?: string }`
  One row of new-sentences.jsonl, with the fields of the plan's table.
- Produces: `loadMap(path: string): Unit[]`
  The map's rows in order. It throws when the file is not there, on a
  line that is not JSON, on a row with no n, kind or text, and when n does
  not run from 1 with no gap.
- Produces: `loadNew(path: string): NewSentence[]`
  The rows of new-sentences.jsonl. It throws when the file is not there
  and on a line that is not JSON.
- Produces: `const PAGES: string[]`
  The seven pages of the plan's table "The headings of the pages".
- Produces: `atBase(path: string): string`
  A Read of the file at commit cfd7e76, by git show.
- Produces: `type Block = { kind: "heading"|"paragraph"|"item"|"row"|"code"; line: number; text: string; heading: string }`
  A block of Markdown: its first line, its lines as written, and the
  words of the nearest heading above, of any level, without the # marks.
  A heading's heading is its own words.
- Produces: `blocks(text: string): Block[]`
  The blocks in order. A code block is one block with its fences, and
  holds no heading. A table's first two lines are one row. An item is a
  line that begins with -, * or a number and a full stop, with the lines
  below it that are not blank and have no marker. A line that holds only
  the > of a quotation is blank.
- Produces: `sentences(block: Block): string[]`
  A sentence ends at ., ? or ! when white space and then a capital, a
  backtick, a quote, a bracket, a digit or an asterisk follows. The
  marker of an item ends none. A heading, a row or a code block gives one
  string.
- Produces: `plain(text: string): string`
  The text with white space made uniform, without the marker that begins
  an item or a line of a quotation, and with each bar of a row made a
  space.
- Produces: `wellFormed(units: Unit[], news: NewSentence[], read: Read): Checked`
  The check map. A finding is a row with a field missing for its outcome,
  a place that is not a heading of its page, or a quote that is not on its
  page. It counts rows.
- Produces: `cover(units: Unit[], base: string): Checked`
  The check cover. A finding is the first place where the units, joined in
  order, differ from the README at BASE. It counts units.
- Produces: `placed(units: Unit[], read: Read, only?: string): Checked`
  The check placed. A finding is a unit whose words are not under the
  heading that its row names, in the README or on its page, or are in that
  file twice. It counts the units looked for. With only, it looks at that
  file's side of each row alone.
- Produces: `fresh(units: Unit[], news: NewSentence[], read: Read): Checked`
  The check fresh. A finding is a sentence or a code block of the README
  or of a new page that no row of either file of the map places in that
  file. It counts them.
- Produces: `pages(units: Unit[], news: NewSentence[], base: Read, read: Read): Checked`
  The check pages. A finding is a difference between a page and its text
  at BASE that neither file of the map holds. It counts the sentences that
  differ.

- [ ] **Step 0: Make the branch.** Pull request 1 is merged and its run is done.
  ```
  git fetch origin
  git switch -c readme-landing-page-2 origin/main
  ```
  `bun test PLAN/checks` passes. All of pull request 2 is built here.

- [ ] **Step 1: Test the blocks.** In `markdown.test.ts`:

  | Test | Input | Expected |
  | --- | --- | --- |
  | `blocks` | `"# T\n\nOne. Two.\n\n- a\n  b\n\n\| x \|\n\| --- \|\n\| 1 \|\n\n```sh\nls\n```\n"` | kinds heading, paragraph, item, row, row, code; lines 1, 3, 5, 8, 10, 12; item `"- a\n  b"`; first row `"\| x \|\n\| --- \|"`; each heading `"T"` |
  | `blocks quote` | `"> A a. B b.\n>\n> C c.\n"` | two paragraphs, at lines 1 and 3 |
  | `sentences` | ``"It ran. `go` builds it. See 1.27. Done"`` | ``["It ran.", "`go` builds it.", "See 1.27.", "Done"]`` |
  | `plain` | `"  - a   b"`; `"\| x \| y \|"`; `"1. Set up."`; `"> A a."` | `"a b"`; `"x y"`; `"Set up."`; `"A a."` |

- [ ] **Step 2: Write the blocks** in `markdown.ts`: `Block`, `blocks` (code from `fences`),
  `sentences` and `plain`, each with its interface comment from the Interfaces block.

- [ ] **Step 3: Test `movemap.ts`.** On files from `fs.mkdtempSync`: rows `n` 1 and 2 give two
  units; `{"n":1,`, `{"n":1,"text":"x"}`, and `n` 1 then 3, each throw; `loadNew` of `{` throws.
  For `wellFormed`, `read` holds `docs/testing.md` as `"# T\n\n## 2. S\n\nIt ran.\n"`. The right
  rows, which give no finding and counted 3: unit 1, `sentence`, `"It ran."`, `there`, that page,
  heading `"2. S"`, quote `"It ran."`, cite `none`; unit 2, `heading`, `"## Status"`, `retired`,
  why `heading`, instead `""`; news `README.md`, `"New."`, `opening`, source `"1"`.

  | Test | Change | Expected |
  | --- | --- | --- |
  | `map field` | unit 1 without `cite` | 1 finding, `map:1` |
  | `map now` | unit 1 with now `"It ran today."` | 1 finding, `map:1` |
  | `map quote` | unit 1 with quote `"It walked."` | 1 finding, `map:1` |

- [ ] **Step 4: Write `movemap.ts`,** each entry with its interface comment from the Interfaces
  block. `atBase` runs `git show cfd7e76:<path>`, and throws on a non-zero exit. `wellFormed`
  gives a finding per broken rule, at `map:<n>`, or `new:<k>` for line `k` of the second file:
  - Each unit has an `outcome`. `stays` needs `in`, and `cite` unless the kind is `heading` or
    `code`. `short` needs `in`, `short`, `full`, `page`, `heading`, `cite`, and `quote` if `full`
    is `there`. `moves` needs `page`, `heading`, `cite`; `copied`, those and `in`; `there`,
    `page`, `heading`, `cite` and `quote`; `retired`, `why` and `instead`. `now` and `changed`
    come together.
  - `page` is in `PAGES`. `heading` is a heading of it, or, on `docs/github-actions.md`,
    `9. A job without the action, and its run`. `quote` is a sentence under `heading`.
  - For a page that `read` cannot give, print `Skipped: the headings of <page>, which is not
    written`; a `quote` there is a finding.
  - A `NewSentence` needs `file`, `text`, `kind`, `source`. A `corrects` needs `replaces`, not
    empty. The `source` of a `restates` is the `n` of a unit.

- [ ] **Step 5: Test `cover`.** Units are given by their texts. Units `"# T"`, `"It ran."`,
  `"It stopped."`, with `base` `"# T\n\nIt ran. It stopped.\n"`, give no finding and counted 3.

  | Test | Change | Expected |
  | --- | --- | --- |
  | `cover gap` | units `"# T"`, `"It stopped."` | 1 finding, `map:2` |
  | `cover order` | units `"# T"`, `"It stopped."`, `"It ran."` | 1 finding, `map:2` |
  | `cover code` | units `"# T"`, `"```sh\nls  -l\n```"`; `base` `"# T\n\n```sh\nls -l\n```\n"` | 1 finding, `map:2` |

- [ ] **Step 6: Write `cover`,** with its interface comment from the Interfaces block. Join the
  units' `text` with one space, make white space uniform there and in `base`, and find the first
  character that differs. The finding is at the unit that holds it, or the last unit, and gives
  40 characters of each side. A `code` unit not in `base` byte for byte is a finding.

- [ ] **Step 7: Test `placed`.** `read` holds `README.md` as `"# R\n\nIt ran.\n"` and
  `docs/testing.md` as `"# T\n\n## 2. S\n\nIt went.\n\n## 3. O\n\nIt stopped.\n\n```sh\nls\n```\n"`.
  The right units, which give no finding and counted 3: 1,
  `"It ran ([design, section 4](d.md#4))."`, `stays`, in `"R"`, now `"It ran."`, changed
  `["citation"]`;
  2, `"It stopped."`, `moves`, that page, heading `"3. O"`; 3, `code`, `"```sh\nls\n```"`, the
  same place.

  | Test | Change | Expected |
  | --- | --- | --- |
  | `placed heading` | unit 2's heading `"2. S"` | 1 finding, `map:2` |
  | `placed twice` | `" It stopped."` after `"It went."` | 1 finding, `map:2` |
  | `placed code` | the page's `ls` made `ls -l` | 1 finding, `map:3` |
  | `placed citation` | unit 1's now and the README's sentence `"It walked."` | 1 finding, `map:1` |

- [ ] **Step 8: Write `placed`,** with its interface comment from the Interfaces block. "F holds
  X": a sentence of F has the `plain` text of X, or, for a `code` unit, a code block has its
  lines, fences left out. X is `now`, or else `text`. A unit gives one finding at most.
  - `stays`: `README.md` holds X once, in a block whose `heading` is the row's `in`. `copied`:
    the same, and as `moves`.
  - `moves`: `page` holds X once, in a block whose `heading` is the row's.
  - `there`: `page` holds `quote` under `heading`.
  - `short`: `README.md` holds `short` once, under `in`, and the full unit is placed as `full` says.
    A `short` that is one fenced block and nothing else is code, and is compared by its lines.
  - `retired`: a non-empty `instead` is in the `plain` text of `README.md`, of `PAGES`, of the
    tool's design, of the workflow or of `hack/actioncheck/main.go`. Other retired units are not
    counted.
  - When `changed` is `["citation"]`, one of two holds, by `plain`, with each link read as its text:
    `text` equals `now` (the citation is kept, in the page's form), or `text` with each parenthesis
    that holds "design" removed, and the space before it, equals `now` (the citation is removed).

- [ ] **Step 9: Test `fresh`.** `read` holds `README.md` as `"# R\n\nIt ran. It is new.\n"` and
  `""` for the new pages; unit 1 is `"It ran."`, `stays`; news `README.md`, `"It is new."`. That
  gives no finding and counted 2. Test `fresh new`: `" It flies."` added gives 1 finding,
  `README.md:3`.

- [ ] **Step 10: Write `fresh`,** with its interface comment from the Interfaces block. It reads
  `README.md`, `docs/first-run.md`, `docs/configuration.md` and `docs/background.md`. Each sentence
  of a block that is no heading is, by `plain` text, the words that a unit has in that file, or the
  `text` of a `NewSentence` of that file. A unit's words in `README.md` are X when its outcome is
  `stays` or `copied`, and its `short` when it is `short`. On a new page they are X when the page is
  its `page` and its outcome is `moves` or `copied`, or `short` with full `moves`. X is `now`, or
  else `text`. Code is compared as in `placed`. A `short` that is one fenced block and nothing else
  is code; any other `short` is words.

- [ ] **Step 11: Test `pages`.** `base` holds `docs/testing.md` as
  `"# T\n\n## 2. S\n\nOld one. Kept.\n"`, and `read` as
  `"# T\n\n## 2. S\n\nNew one. Kept. It stopped.\n"`; both hold `"x"` for the other pages. Unit
  2 is `"It stopped."`, `moves`, that page, `"2. S"`; news that page, `"New one."`, `corrects`,
  replaces `"Old one."`. That gives no finding and counted 3.

  | Test | Change | Expected |
  | --- | --- | --- |
  | `pages added` | `" It flies."` at the end | 1 finding, `docs/testing.md:5` |
  | `pages removed` | the news without its `replaces` | 1 finding, `"Old one."` |

- [ ] **Step 12: Write `pages`,** with its interface comment from the Interfaces block. Its pages:
  `docs/how-it-works.md`, `docs/github-actions.md`, `docs/registries.md`, `docs/testing.md`, the
  tool's design. Compare the `plain` sentences of blocks that are no heading, at `base` and at
  `read`. A code block is compared by its lines, byte for byte, as in `placed`. One added is X of a
  unit of that page whose outcome is `moves`, `copied`, or `short` with full `moves`, or a
  `NewSentence` of that file. One removed is the `replaces` of a `NewSentence` of that file. A page
  with no difference prints `Skipped: <page> has no difference`.

- [ ] **Step 13: Name the checks in `check.ts`.** The map is `PLAN/move-map.jsonl` and
  `PLAN/new-sentences.jsonl`; `cover` gets `atBase("README.md")`, `pages` gets `atBase`. Given a
  path, `placed`, `fresh` and `pages` get the units placed in that file and its news, `fresh`
  and `pages` a `Read` that gives `""` for other paths, and `check.ts` prints
  `Skipped: every file but <path>`. `placed` also gets the path, and looks at that file's side of
  each row alone. `bun test PLAN/checks` passes; `check.ts map` ends `Result: NOT VERIFIED`, as
  the map is not made yet.

- [ ] **Step 14: Commit.** `go tool floor fix`, then `go tool floor check`, which ends
  `Result: PASS`.
  ```
  printf '%s\n' 'Add the checks that read the move map' > WORK/msg-task5
  git add PLAN/checks/markdown.ts PLAN/checks/markdown.test.ts PLAN/checks/movemap.ts PLAN/checks/movemap.test.ts PLAN/checks/cover.ts PLAN/checks/cover.test.ts PLAN/checks/placed.ts PLAN/checks/placed.test.ts PLAN/checks/fresh.ts PLAN/checks/fresh.test.ts PLAN/checks/pages.ts PLAN/checks/pages.test.ts PLAN/checks/check.ts
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task5
  ```
  The diff lists those 13 paths alone.

**Done when:** `bun test PLAN/checks` passes, each planted fault's test failed first, and the
commit is made.

### Task 6: the page's checks

**Files:**
- Create: `PLAN/checks/top.ts`, `links.ts`, `sections.ts`, `style.ts`, each with a `.test.ts`
  file beside it; outside the repository, `WORK/checks-before`
- Modify: `PLAN/checks/markdown.ts`, `markdown.test.ts`, `check.ts`
- Test: `bun test PLAN/checks`

**Interfaces:**
- Consumes: Task 5's `blocks`, `sentences`, `plain`, `Unit`, `loadMap`, `PAGES`, `atBase`.
- Produces: `slug(heading: string, seen: Map<string, number>): string`
  GitHub's anchor: lower case, each character but a letter, digit, space,
  hyphen or underscore removed, each space a hyphen. seen counts one
  file's anchors; a repeat gets -1, then -2.
- Produces: `words(sentence: string): number`
  The parts of the plain sentence, a link as its text, that hold a letter
  or a digit.
- Produces: `top(readme: string): Checked`
  The check top. A finding is a contents list that ends after line 25, or
  lacks a link for a section. It counts sections.
- Produces: `links(files: string[], read: Read): Checked`
  The check links. A finding is a relative link or an anchor that names no
  file or no heading. It counts links.
- Produces: `sections(files: string[], base: Read, read: Read): Checked`
  The check sections. A finding is a citation of a page and a section by
  number whose heading is not the one of BASE. It counts citations.
- Produces: `style(units: Unit[], read: Read): Checked`
  The check style. A finding is a sentence over its limit, a paragraph or
  an item of more than three sentences, or a section of the README with no
  closing line. It counts sentences.

- [ ] **Step 1: Test `slug` and `words`.** In `markdown.test.ts`:

  | Test | Input | Expected |
  | --- | --- | --- |
  | `slug` | `"What you need, and what it cannot test yet"` | `"what-you-need-and-what-it-cannot-test-yet"` |
  | `slug dash` | ``"`rollproof run` — exits"`` | `"rollproof-run--exits"` |
  | `slug repeats` | `"Windows"` three times, one `seen` | `"windows"`, `"windows-1"`, `"windows-2"` |
  | `words` | `"It runs [the tool](a.md) now."`; `"- a · b"` | 5; 2 |

- [ ] **Step 2: Write `slug` and `words`** in `markdown.ts`, each with its interface comment from
  the Interfaces block. A letter or a digit is one of any script.

- [ ] **Step 3: Test `top`.** The input
  `"# R\n\n- [A](#a)\n- [Use it in CI](#use-it-in-ci)\n\n## A\n\nx\n\n## Use it in CI\n\ny\n"`
  gives no finding and counted 2.

  | Test | Change | Expected |
  | --- | --- | --- |
  | `top line 26` | 22 blank lines after `"# R\n"` | 1 finding, `README.md:26` |
  | `top missing` | `"- [A](#a)"` removed | 1 finding, naming `A` |
  | `top order` | the items swapped | 1 finding |
  | `top no CI` | that heading and item named `"B"`, `#b` | 1 finding |

- [ ] **Step 4: Write `top`,** with its interface comment from the Interfaces block. The contents
  are the first run of item blocks, ending at or before line 25. Each `## ` heading has a link to
  its `slug`, one `seen` serving all the file's headings. If all have one, anchors out of the
  headings' order are one finding. No `## ` heading "Use it in CI" is a finding.

- [ ] **Step 5: Test `links`.** The files `README.md`, as
  `"# R\n\n[a](docs/a.md#x) [b](#r) [c](https://e.org)\n"`, and `docs/a.md`, as `"# A\n\n## X\n"`,
  give no finding, counted 2, and print `Skipped: 1 links to other sites`.

  | Test | Change | Expected |
  | --- | --- | --- |
  | `links file` | `[a](docs/b.md)` | 1 finding, `README.md:3` |
  | `links anchor` | `#y` for `#x` | 1 finding |
  | `links repeat` | a second `"## X"`; `#x-1` | no finding |
  | `links repeat absent` | the same, with `#x-2` | 1 finding |
  | `links code` | `docs/a.md` as `"# A\n\n```\n## X\n```\n"` | 1 finding |

- [ ] **Step 6: Write `links`,** with its interface comment from the Interfaces block. A link is
  `[text](target)` outside code; a relative path starts at its file's folder. A file of `files`
  that `read` cannot give stops the check; a target it cannot give is a finding. A file's anchors
  are the `slug` of its headings in order. An `http:` or `https:` target is only counted in the
  `Skipped:` line.

- [ ] **Step 7: Test `sections`.** With `files` `["README.md"]`, `base` and `read` holding
  `docs/h.md` as `"# H\n\n## 5. Report\n"`, and `read` holding `README.md` as
  ``"# R\n\nSee it (`docs/h.md`, section 5).\n"``: no finding, counted 1.

  | Test | Change | Expected |
  | --- | --- | --- |
  | `sections changed` | `read`'s heading `"## 5. The report"` | 1 finding, `README.md:3` |
  | `sections absent` | `section 6` | 1 finding |
  | `sections new` | cites `docs/n.md`, held by `read` alone as `"# N\n\n## 5. S\n"` | no finding |

- [ ] **Step 8: Write `sections`,** with its interface comment from the Interfaces block. A
  citation is a path from the root in code font, which may be the text of a link, a comma, and
  "section" or "sections" with numbers joined by commas and "and"; each page and number is one.
  Its heading is the page's heading whose words begin `<number>. `. If `base` has it, `read` has
  the same words; if not, or the page was not there, `read` has one.

- [ ] **Step 9: Test `style`.** `read` holds `docs/first-run.md` as `"# F\n"` and `README.md` as
  `"# R\n\nIt ran.\n\n## A\n\nIt ran.\n\nMore: [x](x.md)\n\n## Documentation\n\nx\n"`. W(k) is
  `"w ".repeat(k - 1) + "w."`. "It" is the sentence on line 7; made W(25), it gives no finding.

  | Test | Change | Expected |
  | --- | --- | --- |
  | `style 26` | it made W(26) | 1 finding, `README.md:7` |
  | `style first run` | it, and a unit of section `"First run"`, made W(21) | 1 finding |
  | `style item` | `"- A a. B b. C c. D d."` before `More:` | 1 finding |
  | `style closing` | the `More:` line removed | 1 finding |
  | `style listed` | it made `"Not in the first release."` | no finding; prints `Listed: README.md:7: Not in the first release.` |

- [ ] **Step 10: Write `style`,** with its interface comment from the Interfaces block. Sentences
  come from paragraphs and items. In `README.md` and in `docs/first-run.md` one has 25 `words` at
  most; one whose `plain` text is the `now`, `short` or `text` of a unit of the section
  "First run" has 20, in both. A paragraph or an item of `README.md` has three sentences at most.
  Each `## ` section of `README.md` but "Documentation" has as its last line that is not blank
  one that begins `More:` or `Sources:`. Each sentence there with "first release", in any case,
  prints `Listed: README.md:<line>: <sentence>`.

- [ ] **Step 11: Name the checks in `check.ts`.** `top` gets `README.md`'s text; `links` gets
  `README.md` and `PAGES`; `sections` too, with `atBase`. It reads `README.md` with `atBase`
  first, so that a base that cannot be read stops the check. `style` gets the units.

- [ ] **Step 12: Record each check on today's files.** For each of `map`, `cover`, `placed`,
  `fresh`, `pages`, `top`, `links`, `sections` and `style`, in that order:
  ```
  bun PLAN/checks/check.ts <check> >> WORK/checks-before 2>&1
  ```
  Expect nine `Result:` lines: `top` `FAIL`, the rest `NOT VERIFIED`, as the map and the new
  pages are not written. Record another result as it is. Report a run with no `Result:` line by
  name.

- [ ] **Step 13: Commit.** `go tool floor fix`, then `go tool floor check`, which ends
  `Result: PASS`.
  ```
  printf '%s\n' 'Add the checks that read the finished pages' > WORK/msg-task6
  git add PLAN/checks/markdown.ts PLAN/checks/markdown.test.ts PLAN/checks/top.ts PLAN/checks/top.test.ts PLAN/checks/links.ts PLAN/checks/links.test.ts PLAN/checks/sections.ts PLAN/checks/sections.test.ts PLAN/checks/style.ts PLAN/checks/style.test.ts PLAN/checks/check.ts
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task6
  ```
  The diff lists those 11 paths alone.

**Done when:** `bun test PLAN/checks` passes, each planted fault's test failed first,
`WORK/checks-before` holds nine `Result:` lines, and the commit is made.
