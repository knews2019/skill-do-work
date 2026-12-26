#!/usr/bin/env bash
# Fixture execution proofs for protected-inventory.
# shellcheck source=_dev/tests/prescribed-shell-harness.sh
source "$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/prescribed-shell-harness.sh"

# protected-inventory: once a secret path is quarantined it stays out of association.
inventory_repo="$fixture_root/inventory-repo"
fixture_repo_init "$inventory_repo"
mkdir -p "$inventory_repo/do-work/archive/UR-001"
printf '%s\n' '---' 'id: REQ-001' 'status: completed' '---' '' '## Implementation Summary' '' '- `safe.txt` — fixture' '- `.env` — fixture' > "$inventory_repo/do-work/archive/UR-001/REQ-001-fixture.md"
printf 'base\n' > "$inventory_repo/safe.txt"
fixture_repo_commit_all "$inventory_repo" base
printf 'change\n' >> "$inventory_repo/safe.txt"
printf 'secret\n' > "$inventory_repo/.env"
inventory_output="$(cd "$inventory_repo" && "$core_cli" protected-inventory start --output-rows)" || fail_case 'protected-inventory start case returned nonzero'
grep -Fxq $'X\t.env' <<<"$inventory_output" || fail_case 'protected-inventory start case did not quarantine the secret path'
association_output="$(cd "$inventory_repo" && "$core_cli" protected-inventory associate --output-rows)" || fail_case 'protected-inventory associate case returned nonzero'
grep -Fxq $'REQ-001\tsafe.txt' <<<"$association_output" || fail_case 'protected-inventory associate case lost the safe owner'
grep -Fq '.env' <<<"$association_output" && fail_case 'protected-inventory associate case leaked the quarantined path'

# protected-inventory: select the same repository from outside it.
outside_output="$(cd "$fixture_root" && "$core_cli" --repo-root "$inventory_repo" protected-inventory associate --output-rows)" \
  || fail_case 'protected-inventory --repo-root case returned nonzero from outside the repository'
[ "$outside_output" = "$association_output" ] \
  || fail_case 'protected-inventory --repo-root case did not produce the in-repository association'

prescribed_shell_finish
