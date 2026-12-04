#!/usr/bin/env bash
# REQ-801 GREEN probe: make-manifests.py is gone, integrator guide section 9
# builds the finalization manifest with finalize --auto-manifest, and
# prep-payloads.py writes a release-manifest.json whose payload digests match.
# Expected to fail at base, where make-manifests.py still exists.
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root"
references=$(git grep -n make-manifests -- _dev skills || true)
if [ -n "$references" ]; then
  printf '%s\n' "$references"
  echo "make-manifests is still referenced or present" >&2
  exit 1
fi
section_nine=$(awk '/^## 9\./{inside=1; next} /^## 10\./{inside=0} inside' _dev/coordinated-runs/INTEGRATOR-GUIDE.md)
for needle in 'finalize --auto-manifest' 'prep-payloads.py' '--emit <out>/finalization-manifest.json'; do
  if ! grep -qF -- "$needle" <<<"$section_nine"; then
    echo "guide section 9 does not name: $needle" >&2
    exit 1
  fi
done
if grep -qF NO_RELEASE <<<"$section_nine"; then
  echo "guide section 9 still names NO_RELEASE" >&2
  exit 1
fi
fixture=$(mktemp -d)
trap 'rm -rf "$fixture"' EXIT
mkdir -p "$fixture/tree/skills/do-work/actions" "$fixture/out"
for release_file in VERSION CHANGELOG.md skills/do-work/VERSION skills/do-work/CHANGELOG.md skills/do-work/actions/version.md; do
  cp "$release_file" "$fixture/tree/$release_file"
done
old_version=$(tr -d '[:space:]' < VERSION)
new_version="${old_version%.*}.$(( ${old_version##*.} + 1 ))"
printf '## %s — Probe Entry For REQ-801 (2026-12-04)\n\nProbe text.\n' "$new_version" > "$fixture/entry.md"
printed=$(python3 _dev/coordinated-runs/helpers/prep-payloads.py "$fixture/tree" "$fixture/out" "$fixture/entry.md")
if [ "$printed" != "$old_version $new_version" ]; then
  echo "prep-payloads.py printed '$printed', expected '$old_version $new_version'" >&2
  exit 1
fi
python3 - "$fixture/out/release-manifest.json" "$new_version" <<'PY'
import hashlib, json, sys
manifest = json.load(open(sys.argv[1]))
release = manifest["release"]
assert manifest["operation"] == "release" and release["new_version"] == sys.argv[2], manifest
payloads = [t[k] for t in release["targets"] + release["changelogs"] for k in ("expected_payload", "new_payload")]
assert len(release["targets"]) == 3 and len(release["changelogs"]) == 2, release
for payload in payloads:
    digest = hashlib.sha256(open(payload["source_path"], "rb").read()).hexdigest()
    assert digest == payload["sha256"], payload
PY
echo "REQ-801 GREEN probe: no make-manifests reference, guide section 9 uses auto-manifest, release manifest digests match"
