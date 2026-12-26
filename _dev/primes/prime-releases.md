# Prime: Releases

Read the [suite release rules](../../docs/product-requirements/suite-releases.md) when a change touches shipped files. The [changelog procedure](../../skills/do-work/actions/work-reference.md#changelog-entry-procedure-step-9) explains how to prepare the payload. Eligibility is checked in `internal/finalization/finalization_release_guard.go`, publication in `internal/publication/release.go`, both under `skills/do-work/tools/do-work-cli/`.

## Traps

Moved to [suite-releases requirements](../../docs/product-requirements/suite-releases.md#keep-release-history-reachable-after-a-move). The failure examples remain in the lessons below.

## Stakes

- Release ownership and mirrored metadata
  Req: [Release eligibility](../../docs/product-requirements/suite-releases.md#release-a-delivered-change-to-the-suite) and [ownership of release targets](../../docs/product-requirements/suite-releases.md#account-for-every-owned-target-exactly-once).
  Value: consumers receive an identifiable, reproducible suite update.
  Risk: stale mirrors misidentify installed content; incorrect ownership can rewrite another package. See `skills/do-work/tools/do-work-cli/internal/publication/release.go` and `skills/do-work/tools/do-work-cli/internal/finalization/finalization_release_guard.go`.

## Changelog cut

Cut the next archive whenever the root `CHANGELOG.md` holds more than 30 release entries: move every entry after the newest 30 into a new `CHANGELOG-<date>-up-to-v<version>.md` under `docs/changelog/`, link it at the top of the archive list, and cut both changelog copies in one commit.

## Lessons

See [`lessons-releases.md`](lessons-releases.md) — read it before changing release ownership, history links or mirrors.
