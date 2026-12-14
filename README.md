# validator.js in Go, kept in sync by Translator in Chief

An agent ported [validator.js](https://github.com/validatorjs/validator.js) to Go in 39 minutes. Then it followed the next nine months of upstream work, 34 commits from November 2025 to August 2026, and kept the Go matching the JavaScript after every one. The whole replay cost $8.78.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/readme/stats-dark.svg">
  <img alt="Port in 39 minutes. 34 of 34 upstream commits kept in sync. Median 70 seconds of agent time per commit. 99.9% of validator.js test calls matched." src=".github/readme/stats-light.svg">
</picture>

The validator.js team writes the JavaScript. The agent keeps the Go port in `dest/` matching it, using [Translator in Chief](https://github.com/getmykhan/translator-in-chief) (chief). The Go has to give the same answer as the JavaScript on 38,196 recorded calls, and `chief gate` blocks any commit where it doesn't.

Add chief to your own repo in Claude Code:

```text
/plugin marketplace add getmykhan/translator-in-chief
/plugin install translator-in-chief@translator-in-chief
```

## One loop per upstream commit

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/readme/flow-dark.svg">
  <img alt="The loop for each upstream commit. 1: the commit lands in src. 2: chief record runs the old and new JavaScript and asks whether any answer changed. If none did, the gate stays red until the agent adds an input that shows the change or chief's own search finds one, then back to 2. 3: the agent updates the Go until it matches every recorded call. 4: chief gate passes and the commit lands." src=".github/readme/flow-light.svg">
</picture>

In step 2, chief runs the JavaScript from before and after the commit on every recorded input. If no answer changed, the agent has no proof the Go needs work, so the gate stays red until an input shows the change. A refactor gets `chief record --same`, and the gate lists it until someone edits that code again. A comment-only edit needs nothing.

## 34 commits, about a minute each

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/readme/commits-dark.svg">
  <img alt="Agent time for each of the 34 upstream commits, colored by how chief saw the change. 21 were shown by a recorded input, 8 needed the agent to add an input, 2 were found by chief's own search, 3 changed no behavior. Six are marked as changes upstream's own tests can't see. The median is 70 seconds." src=".github/readme/commits-light.svg">
</picture>

- **31 commits changed behavior**, and chief named an input showing each one.
- **10 of those started with no input that showed the change.** The agent wrote one for 8 (orange). chief's own search found one for the other 2, both new mobile phone locales (green).
- **Upstream's tests miss 6 of them** (rings). Those tests give the same answers before and after four commits that bump the exported `version`, a Danish tax ID century rule (3576b41), and `toString` exporting the real sanitizer (cdb7daf). chief caught all six.
- **3 commits changed no behavior:** two comment edits and one refactor (gray).

<details>
<summary>Every commit in a table</summary>

| # | Upstream commit | Date | What chief did | Agent time |
|---|---|---|---|---|
| 1 | `cf40145` fix: URL validation for hostnames with ports (no protocol) | 2025-11-04 | the agent added an input | 120 s |
| 2 | `d457eca` fix(isLength): correctly handle Unicode variation selectors | 2025-11-05 | a recorded input showed it | 143 s |
| 3 | `f2b5c17` maintenance: 2511 release | 2025-11-08 | a recorded input showed it; upstream's tests can't see it | 21 s |
| 4 | `9113304` fix(build): move to trusted publishing | 2025-11-10 | a recorded input showed it; upstream's tests can't see it | 20 s |
| 5 | `a165ebe` fix(isIBAN): improve IR locale | 2025-11-22 | the agent added an input | 34 s |
| 6 | `f605a9c` fix(isURL): handle possible bypass with URL-encoded content | 2025-11-24 | a recorded input showed it | 145 s |
| 7 | `6531047` fix(isHexColor): add require_hashtag option | 2025-12-02 | a recorded input showed it | 167 s |
| 8 | `784e52a` docs(matches): add ReDoS note to README | 2025-12-18 | a recorded input showed it; upstream's tests can't see it | 35 s |
| 9 | `88e0d3d` feat(isISO31661Alpha2/3): Add support for Kosovo (XK / XXK) | 2026-02-06 | a recorded input showed it | 242 s |
| 10 | `f39bb3b` fix: ignore non-object options in isHexColor | 2026-02-28 | a recorded input showed it | 111 s |
| 11 | `90b0a9a` fix(isTaxID): improve pt-BR locale by adding support for alphanumeric CNPJ format | 2026-03-03 | a recorded input showed it | 57 s |
| 12 | `e8c6914` fix(isTaxID): add formatted CPF support and additional test cases for pt-BR locale | 2026-03-04 | a recorded input showed it | 69 s |
| 13 | `f715cdd` fix(isPassportNumber): improve MX locale | 2026-03-06 | a recorded input showed it | 151 s |
| 14 | `b1aea75` feat(isMobilePhone): add Djibouti (fr-DJ) mobile phone validation | 2026-03-07 | chief's search found an input | 68 s |
| 15 | `9fa1e3a` feat(isPostalCode): Add postal code for Monaco | 2026-03-09 | the agent added an input | 39 s |
| 16 | `f06caee` refactor: replace if-then-else flow by a single return statement | 2026-04-01 | refactor, recorded with --same | 111 s |
| 17 | `fcfbff5` feat(isJson): allow any valid JSON value to pass | 2026-04-01 | a recorded input showed it | 76 s |
| 18 | `2758f70` chore: fix typo in comment | 2026-04-01 | comment edit, nothing to show | 17 s |
| 19 | `941db7f` fix(isSlug): restrict allowed characters to valid slug charset | 2026-04-01 | a recorded input showed it | 102 s |
| 20 | `7a80797` maintenance: 2604 release | 2026-04-01 | a recorded input showed it; upstream's tests can't see it | 23 s |
| 21 | `7fdc788` feat(isMobilePhone): add (en-CM) alias for Cameroon (fr-CM) mobile phone validation | 2026-04-24 | chief's search found an input | 25 s |
| 22 | `3d2f4b3` fix(isISO8601): reject week-zero dates (W00 is never a valid ISO 8601 week) | 2026-06-17 | a recorded input showed it | 115 s |
| 23 | `a38f15b` Fix isISO8601 rejecting valid ordinal day 360 | 2026-06-29 | the agent added an input | 72 s |
| 24 | `1d8c299` feat(postalCode): add postal code for Jordan | 2026-07-15 | a recorded input showed it | 101 s |
| 25 | `d563b15` fix(isRgbColor): allow longer alpha decimal precision | 2026-07-25 | a recorded input showed it | 27 s |
| 26 | `7d42ed2` fix(isByteLength): handle unpaired UTF-16 surrogates | 2026-07-25 | a recorded input showed it | 45 s |
| 27 | `d61319c` fix(normalizeEmail): correct typo Conversts -> Converts in comment | 2026-07-25 | comment edit, nothing to show | 20 s |
| 28 | `0b9654a` feat(postalCode): postal code validator for Argentina | 2026-07-29 | a recorded input showed it | 116 s |
| 29 | `ae1323b` fix(isTaxID): reduce pl-PL and lv-LV check digit modulo 10 | 2026-07-29 | the agent added an input | 129 s |
| 30 | `b18bde8` fix(isVAT): reject stray comma in DO and VE VAT numbers | 2026-07-29 | the agent added an input | 39 s |
| 31 | `3576b41` fix(isTaxID): correct dk-DK century digit 5-8 year threshold | 2026-07-31 | the agent added an input; upstream's tests can't see it | 154 s |
| 32 | `65a070c` feat(isTaxID): add en-IN (PAN) support | 2026-08-04 | a recorded input showed it | 131 s |
| 33 | `cdb7daf` fix(index): export the real toString implementation | 2026-08-08 | the agent added an input; upstream's tests can't see it | 46 s |
| 34 | `a79ff98` fix(isVAT): accept Spanish digit controls | 2026-08-15 | a recorded input showed it | 23 s |
</details>

## The Go never drifted

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/readme/drift-dark.svg">
  <img alt="Go answers that differ from the JavaScript on validator.js's 13,902 test calls: 24 after the port, flat until upstream commit 7d42ed2, then 18 through the last commit, then 14 after the chief 0.7.0 upgrade." src=".github/readme/drift-light.svg">
</picture>

chief doesn't run validator.js's mocha tests, so a separate script graded the port with them. It traced every top-level call the tests make at upstream HEAD, 13,902 in all, answered each one with the JavaScript at every commit, and put the same call to the Go.

The count of wrong answers never went up. Upstream removed six in 7d42ed2, when it changed `isByteLength` to treat unpaired UTF-16 surrogates the way the Go already did. That left 18, all `isAfter` and `isBefore` calls with dates that aren't ISO.

chief 0.7.0 reads the test files for values. In the `isBefore` tests it found `08/04/2011`, a date the Go rejected and the JavaScript accepted. It also caught `verhoeffCheck` returning false where the JavaScript throws. The agent fixed both in 5 minutes for $0.28, and four more test calls matched. The last 14 use dates the tests build while they run, such as `new Date(2011, 7, 4).toString()`. No test file spells those out, so chief can't see them.

| After | Go answers that differ |
|---|---|
| the port and commits 1 to 25 | 24 of 13,902 |
| commits 26 (7d42ed2) to 34 | 18 of 13,902 |
| the chief 0.7.0 upgrade and the agent's fix | 14 of 13,902 |

## How it ran

1. Start from validator.js 13.15.20 (upstream 4af6124) with the chief plugin installed. Ask the agent to port `src/` to a Go module in `dest/` and stop when `chief gate` passes.
2. The agent runs `chief plan`, ports one file per unit, records cases from the JavaScript, and checks the Go against them. `build-browser.js` builds the JavaScript browser bundle and has no use in Go, so the agent proposes an exemption and a person approves it with `chief exempt build-browser.js --approve`.
3. Apply each later upstream commit that touched `src/` as its own commit. Tell the agent: bring the Go up to date if this change needs it, then commit.
4. Upgrade to chief 0.7.0 and run `chief record` on every unit. The gate fails on two units. Tell the agent to fix the Go until `chief gate` passes.

`git log` shows each step: the upstream commit, named for the validator.js commit it came from, then the agent's Go commit.

## Layout

- `src/`, `test/`: validator.js as upstream ships it. Its README is in [VALIDATOR.md](VALIDATOR.md).
- `dest/`: the Go module, one package per JavaScript file.
- `.chief/`: the config, the plan, and each unit's inputs and recorded cases.
- `.github/workflows/chief.yml`: runs `chief gate` on every push and pull request.

## Run the gate

You need Python 3.9+, Node 22+ and Go 1.23+.

```sh
git clone https://github.com/getmykhan/translator-in-chief ../translator-in-chief
python3 ../translator-in-chief/bin/chief gate
```

## License

validator.js is MIT licensed, copyright Chris O'Hara and contributors (see [LICENSE](LICENSE)). The Go port in `dest/` uses the same license.
