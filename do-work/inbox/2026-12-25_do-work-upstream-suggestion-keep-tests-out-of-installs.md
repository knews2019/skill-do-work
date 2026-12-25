# Upstream suggestion for `knews2019/skill-do-work` — test files must not be installed into every project

**How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
consumer repo it was authored in. Observed against **v0.355.3**; all line numbers are from that tag. Still
present in v0.359.0.

---

## Request

Every install copies the suite's own Go tests into the project: 222 test files and 6 test data files, 95,366 of
221,136 lines. They test the suite, not the project, and an installed copy must not be edited. They also change
with almost every update. In one consumer repo they were 97,022 changed lines in four months, about 43 percent
of all lines the updates touched. v0.359.0 ships 95,872 such lines.

Please keep them in the suite repo and out of the package:

1. **C1, prepare the consumers that run them.** Do this first. Two consumers call the tests in their installed
   copy (see below). Name them in the changelog entry, or give them one release of notice.
2. **C2, package** (`.gitattributes:76`): add two lines and remove the single-file rule they replace.
3. **C3, references**: change the text that sends a reader of an installed copy to a test file
   (`actions/work-reference.md:96` and the places below).

Nothing here changes a test, the suite's own gate or the programs.

## What happened, in several consumer repos

- Consumer A has a gate that runs `go vet` and `go test` in both installed modules. It selects two board tests by
  name, `TestMaintainerStrictJavaScriptBehaviorLane` and `TestMaintainerStrictBrowserBehaviorLane`. An earlier
  suite update dropped those two. **94 tests stopped running while the gate still printed ALL GREEN**, because
  `go test -run` with no match exits 0. The suite brought them back in 0.305.41.
- Consumer B has a recipe that runs `go test ./...` in the installed board.
- In 30 days of session logs, agents ran `go test` inside an installed copy 12 times, in three projects. No
  installed action asks for it.

So the tests are rarely useful there, but removing them without notice repeats the silent failure of consumer A.

## Where the behaviour lives today

- `.gitattributes:76` excludes one file:
  `/skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_maintainer_tree_test.go export-ignore`.
  Its comment says why: "In an installed copy ... every one of them fails". The rule was needed because the other
  tests are shipped.
- `actions/work-reference.md:96`: "Pinned by `../../do-work-board/tools/queue-kanban/frontmatter_test.go`". The
  link has no target once the tests stay out.
- `tools/do-work-cli/lessons-do-work-cli.md` (the lesson on shipped tests that must be self-contained) and
  `tools/do-work-cli/prime-do-work-cli.md`: they explain a rule that is no longer needed.
- `TestConsumerCheckoutRunsCitationFenceAndShippedPayloadInvariants`
  (`skills/do-work-board/tools/queue-kanban/citations_test.go`): it checks that a consumer checkout can run the
  tests.

## Proposed direction

**`.gitattributes`, replace line 76 and its comment:**

> `# Tests stay in this repository. An installed copy must not be edited, so nothing there can fix a red test.`
> `/skills/**/*_test.go export-ignore`
> `/skills/**/testdata/** export-ignore`

Tried on a clone of v0.359.0: the package goes from 730 files to 502. Only tests and test data are gone, and both
programs still build. No program reads a test file or a testdata folder. One empty folder entry
(`internal/repositorymodel/testdata/`) stays in the archive.

**Changelog entry, add:**

> If a gate or recipe in your project runs `go test` inside `.claude/skills/`, remove that step. Without test files
> `go test` prints "no test files" and exits 0, so the step would stay green and check nothing.

## Acceptance check

- `git archive HEAD skills | tar -t | grep -v '/$' | grep -c -e '_test.go$' -e '/testdata/'` prints 0.
- `go build ./...` passes in both modules of an extracted package.
- `do-work update` in a consumer removes the test files that an older version installed.
- Unchanged: the suite's own gate runs every test it runs today.

## Out of scope

- Which tests the suite needs. The consumers' gates are theirs to change.
