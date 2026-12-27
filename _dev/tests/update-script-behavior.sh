#!/usr/bin/env bash
# Hermetic behavioral probes for the current four-module suite updater.
set -uo pipefail

if [ "${DO_WORK_MAINTAINER_TIER:-}" != heavy ]; then
  printf 'update-script behavior probes are heavy-only; run _dev/tests/maintainer-verify.sh --heavy after user permission.\n' >&2
  exit 2
fi

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
# shellcheck source=_dev/tests/fixture-repo.sh
source "$repo_root/_dev/tests/fixture-repo.sh"
suite_installer="$repo_root/skills/do-work/tools/install-do-work-suite.sh"
do_work_cli_launcher="$repo_root/skills/do-work/tools/do-work-cli.sh"
do_work_cli_module="$repo_root/skills/do-work/tools/do-work-cli"
fail_count=0

fixture_root="${DO_WORK_TEST_FIXTURE_ROOT:-$(mktemp -d)}"
cleanup_fixture() {
	if [ -n "${archive_server_pid:-}" ]; then
		kill "$archive_server_pid" 2>/dev/null || true
		wait "$archive_server_pid" 2>/dev/null || true
	fi
  [ -z "${DO_WORK_TEST_FIXTURE_ROOT:-}" ] || return 0
  chmod -R u+rwX "$fixture_root" 2>/dev/null || true
  rm -rf "$fixture_root"
}
trap cleanup_fixture EXIT

for required_command in bash git tar diff; do
  if ! command -v "$required_command" >/dev/null 2>&1; then
    printf 'SKIP: %s unavailable — update-script behavior probes not run.\n' "$required_command"
    exit 0
  fi
done
if [ ! -x "$do_work_cli_launcher" ] || [ ! -x "$suite_installer" ]; then
  printf 'FAIL: the CLI and installer must exist and be executable.\n' >&2
  exit 1
fi

export GIT_CONFIG_GLOBAL=/dev/null
export GIT_CONFIG_SYSTEM=/dev/null
export GIT_TERMINAL_PROMPT=0

probe_output=''
probe_status=0

record_failure() {
  printf 'FAIL: %s\n' "$1" >&2
  fail_count=$((fail_count + 1))
}

assert_status() {
  local expected_status="$1" probe_name="$2"
  if [ "$probe_status" -ne "$expected_status" ]; then
    record_failure "$probe_name — expected exit $expected_status, got $probe_status. Output: $probe_output"
  fi
}

assert_status_nonzero() {
  local probe_name="$1"
  if [ "$probe_status" -eq 0 ]; then
    record_failure "$probe_name — expected a non-zero exit. Output: $probe_output"
  fi
}

# Both matchers feed grep a herestring rather than `printf ... | grep`. `grep -q` exits at the
# first match, so on a probe output larger than the pipe capacity the writer is still writing
# when the reader leaves and dies on SIGPIPE — and under `set -o pipefail` that death became
# the pipeline's status. A herestring is a temp-file redirect, so there is no writer process
# and the status is grep's verdict alone.
assert_output_matches() {
  local pattern_text="$1" probe_name="$2"
  if ! grep -Eq -- "$pattern_text" <<<"$probe_output"; then
    record_failure "$probe_name — output did not match /$pattern_text/. Output: $probe_output"
  fi
}

assert_output_lacks() {
  local pattern_text="$1" probe_name="$2"
  if grep -Eq -- "$pattern_text" <<<"$probe_output"; then
    record_failure "$probe_name — output unexpectedly matched /$pattern_text/. Output: $probe_output"
  fi
}

assert_file_contains() {
  local candidate_path="$1" pattern_text="$2" probe_name="$3"
  if [ ! -f "$candidate_path" ] || ! grep -Eq -- "$pattern_text" "$candidate_path"; then
    record_failure "$probe_name — $candidate_path did not contain /$pattern_text/."
  fi
}

assert_path_absent() {
  local candidate_path="$1" probe_name="$2"
  if [ -e "$candidate_path" ] || [ -L "$candidate_path" ]; then
    record_failure "$probe_name — expected $candidate_path to be absent."
  fi
}

# The updater probes print the whole reviewed install diff, so probe_output routinely runs to
# tens of kilobytes and the pattern usually sits on an early line — the exact shape that lost
# the race above, silently reporting a match as a miss and swallowing a pattern
# assert_output_lacks should have flagged. This self-check drives the two shipped matchers over
# a quarter-megabyte output with the pattern on line 1, which puts the writer far enough behind
# the reader that a pipeline form fails every time rather than occasionally.
verify_output_matchers_read_greps_verdict() {
  local marker_pattern='matcher-self-check-marker' filler_text
  # Bash dynamic scope: the matchers below read these two names, so the self-check exercises
  # the shipped functions rather than a copy of them, and restores both on return.
  local probe_output fail_count=0
  printf -v filler_text '%*s' 262144 ''
  probe_output="$marker_pattern"$'\n'"$filler_text"
  # record_failure's own FAIL line is suppressed: one of the two calls below is supposed to
  # record a failure, and only the resulting count is this check's verdict.
  assert_output_matches "$marker_pattern" 'matcher self-check' 2>/dev/null
  local misses_a_present_pattern="$fail_count"
  fail_count=0
  assert_output_lacks "$marker_pattern" 'matcher self-check' 2>/dev/null
  local flags_a_present_pattern="$fail_count"
  [ "$misses_a_present_pattern" -eq 0 ] && [ "$flags_a_present_pattern" -eq 1 ]
}

if ! verify_output_matchers_read_greps_verdict; then
  record_failure "output matchers: on a 256 KiB probe output a matcher reported the writer's exit status instead of grep's verdict"
fi

init_project() {
  local project_path="$1"
  git -c init.defaultBranch=main init -q "$project_path"
  git -C "$project_path" config user.name 'Fixture Runner'
  git -C "$project_path" config user.email 'fixture@example.invalid'
}

commit_project() {
  local project_path="$1" message_text="$2"
  git -C "$project_path" add -A
  git -C "$project_path" commit -qm "$message_text"
}

# copy_do_work_cli_module places the launcher and the module sources beside each other in a
# fixture. The launcher runs `go tool` against the module's go.mod, so the sources must be
# present; the Go build cache makes every fixture after the first reuse one compiled command.
copy_do_work_cli_module() {
  local tools_directory="$1"
  cp "$do_work_cli_launcher" "$tools_directory/do-work-cli.sh"
  chmod +x "$tools_directory/do-work-cli.sh"
  rm -rf "$tools_directory/do-work-cli"
  cp -R "$do_work_cli_module" "$tools_directory/do-work-cli"
  rm -f "$tools_directory/do-work-cli/do-work-cli"
}

build_suite_install() {
  local project_path="$1" module_name module_path
  mkdir -p "$project_path/do-work/queue" "$project_path/kb" "$project_path/.claude/skills"
  for module_name in do-work do-work-board do-work-knowledge do-work-toolbox; do
    module_path="$project_path/.claude/skills/$module_name"
    mkdir -p "$module_path"
    printf '# %s\n\nOld module.\n' "$module_name" > "$module_path/SKILL.md"
    printf 'old %s payload\n' "$module_name" > "$module_path/payload.txt"
  done
  mkdir -p "$project_path/.claude/skills/do-work/actions" \
    "$project_path/.claude/skills/do-work/tools"
  printf '# Version Action\n\n**Current version**: 0.0.1\n' \
    > "$project_path/.claude/skills/do-work/actions/version.md"
  cp "$suite_installer" \
    "$project_path/.claude/skills/do-work/tools/install-do-work-suite.sh"
  copy_do_work_cli_module "$project_path/.claude/skills/do-work/tools"
  chmod +x "$project_path/.claude/skills/do-work/tools/"*.sh
  printf 'queue sentinel\n' > "$project_path/do-work/queue/sentinel.txt"
  printf 'kb sentinel\n' > "$project_path/kb/sentinel.txt"
  printf 'project-recipe:\n    echo project\n' > "$project_path/Justfile"
  printf '{"hooks":{}}\n' > "$project_path/.claude/settings.json"
}

build_suite_tree() {
  local tree_root="$1" module_name module_path
  mkdir -p "$tree_root/suite" "$tree_root/skills"
  printf '0.0.2\n' > "$tree_root/VERSION"
  cp "$repo_root/suite/modules.tsv" "$tree_root/suite/modules.tsv"
  for module_name in do-work do-work-board do-work-knowledge do-work-toolbox; do
    module_path="$tree_root/skills/$module_name"
    mkdir -p "$module_path"
    printf '# %s\n\nNew module.\n' "$module_name" > "$module_path/SKILL.md"
    printf 'new %s payload\n' "$module_name" > "$module_path/payload.txt"
  done
  mkdir -p "$tree_root/skills/do-work/actions" "$tree_root/skills/do-work/tools" \
    "$tree_root/skills/do-work/hooks" "$tree_root/skills/do-work-board"
  printf '# Version Action\n\n**Current version**: 0.0.2\n' \
    > "$tree_root/skills/do-work/actions/version.md"
  printf '0.0.2\n' > "$tree_root/skills/do-work/VERSION"
  cp "$suite_installer" \
    "$tree_root/skills/do-work/tools/install-do-work-suite.sh"
  copy_do_work_cli_module "$tree_root/skills/do-work/tools"
  chmod +x "$tree_root/skills/do-work/tools/"*.sh
  cp "$repo_root/skills/do-work/hooks/hooks.json" "$tree_root/skills/do-work/hooks/hooks.json"
  cp "$repo_root/skills/do-work/agent-instructions.template.md" \
    "$tree_root/skills/do-work/agent-instructions.template.md"
  cp "$repo_root/skills/do-work-board/justfile.template" \
    "$tree_root/skills/do-work-board/justfile.template"
  mkdir -p "$tree_root/skills/do-work-board/tools"
  cp "$repo_root/skills/do-work-board/tools/run-tinka-board.sh" "$tree_root/skills/do-work-board/tools/"
  printf 'created during update\n' > "$tree_root/skills/do-work/new-core.txt"
  local sample_path="$tree_root/skills/do-work-toolbox/docs/report-gallery/update-sample"
  mkdir -p "$sample_path"
  cat > "$sample_path/sample.md" <<'SAMPLE'
---
title: Sample from the updated suite
use_when: The reader needs to compare two measures.
source: shipped
added: 2026-11-18
---

## Borrow
- Align the dates.
- Label both units.
SAMPLE
  printf '<h1>Sample data</h1>\n' > "$sample_path/example.html"
}

archive_suite_tree() {
  local tree_root="$1" archive_path="$2" parent_path archive_name
  parent_path="$(dirname "$tree_root")"
  archive_name="$(basename "$tree_root")"
  tar czf "$archive_path" -C "$parent_path" "$archive_name"
}

suite_tree="$fixture_root/suite-src/do-work-upstream"
suite_tarball="$fixture_root/suite.tar.gz"
build_suite_tree "$suite_tree"
archive_suite_tree "$suite_tree" "$suite_tarball"

stub_bin="$fixture_root/stub-bin"
mkdir -p "$stub_bin"
real_cp="$(command -v cp)"
export PATH="$stub_bin:$PATH"
export REAL_CP="$real_cp"
HTTP_CALL_LOG="$fixture_root/http-calls.log"
archive_server_source="$fixture_root/archive-server.go"
archive_server_binary="$fixture_root/archive-server"
# The server owns its 120s lifetime; a killed test shell cannot run its EXIT cleanup.
cat > "$archive_server_source" <<'GOEOF'
package main
import("fmt";"net";"net/http";"os";"time")
func main(){time.AfterFunc(120*time.Second,func(){os.Exit(124)});payload,err:=os.ReadFile(os.Args[1]);if err!=nil{panic(err)};listener,err:=net.Listen("tcp","127.0.0.1:0");if err!=nil{panic(err)};if err:=os.WriteFile(os.Args[2],[]byte("http://"+listener.Addr().String()),0600);err!=nil{panic(err)};handler:=http.HandlerFunc(func(response http.ResponseWriter,request *http.Request){handle,_:=os.OpenFile(os.Args[3],os.O_CREATE|os.O_APPEND|os.O_WRONLY,0600);fmt.Fprintln(handle,request.URL.Path);handle.Close();_,_=response.Write(payload)});panic(http.Serve(listener,handler))}
GOEOF
if ! go build -o "$archive_server_binary" "$archive_server_source"; then
  printf 'FAIL: could not build the in-process archive fixture server.\n' >&2
  exit 1
fi
archive_server_pid=''
archive_server_url=''
start_archive_server() {
  local tarball_path="$1" url_file="$fixture_root/archive-server-url"
  local start_timeout_seconds=15
  local start_deadline=$((SECONDS + start_timeout_seconds))
  : > "$HTTP_CALL_LOG"
  rm -f "$url_file"
  "$archive_server_binary" "$tarball_path" "$url_file" "$HTTP_CALL_LOG" &
  archive_server_pid=$!
  while [ ! -s "$url_file" ] && [ "$SECONDS" -lt "$start_deadline" ]; do
    if ! kill -0 "$archive_server_pid" 2>/dev/null; then
      break
    fi
    sleep 0.05
  done
  archive_server_url="$(cat "$url_file" 2>/dev/null || true)"
  if [ -z "$archive_server_url" ]; then
    stop_archive_server
    record_failure "archive fixture server did not start within ${start_timeout_seconds}s"
    return 1
  fi
}
stop_archive_server() {
  [ -n "$archive_server_pid" ] || return 0
  kill "$archive_server_pid" 2>/dev/null || true
  wait "$archive_server_pid" 2>/dev/null || true
  archive_server_pid=''
}

run_updater() {
  local project_path="$1" answer_text="$2" tarball_path="$3"
  start_archive_server "$tarball_path" || return
  probe_output="$(printf '%s\n' "$answer_text" \
    | DO_WORK_UPSTREAM_URL="$archive_server_url/archive/refs/heads/main.tar.gz" \
      bash "$project_path/.claude/skills/do-work/tools/do-work-cli.sh" \
        --repo-root "$project_path" update-suite --skill-root "$project_path/.claude/skills/do-work" 2>&1)"
  probe_status=$?
  stop_archive_server
}

# The bridge-only capability probe is no longer a public updater mode.
probe_output="$(bash "$do_work_cli_launcher" update-suite --capabilities 2>&1)"
probe_status=$?
assert_status_nonzero 'retired capabilities: exits non-zero'

# A current modular archive installs all four modules as one reviewed transaction.
suite_project="$fixture_root/suite-project"
build_suite_install "$suite_project"
cat > "$suite_project/Justfile" <<'JUST'
custom-before:
    echo keep

# >>> do-work:recipes >>>
run-kanban $port="8090":
    .claude/skills/do-work-board/tools/queue-kanban serve --port {{port}}
run-kanban-cli:
    .claude/skills/do-work-board/tools/queue-kanban serve
kanban-static:
    .claude/skills/do-work-board/tools/queue-kanban generate
kanban-summary:
    .claude/skills/do-work-board/tools/queue-kanban summary
run-do-work-update:
    bash .claude/skills/do-work/tools/do-work-cli.sh --repo-root . update-suite --skill-root .claude/skills/do-work
# <<< do-work:recipes <<<
JUST
cat > "$suite_project/.claude/settings.json" <<'JSON'
{
  "custom": "keep",
  "hooks": {
    "SessionStart": [
      {"hooks": [{"type": "command", "command": "bash \"${CLAUDE_PROJECT_DIR:-.}/.claude/skills/do-work-knowledge/hooks/memory-session-start.sh\""}]}
    ],
    "Stop": [
      {"hooks": [{"type": "command", "command": "bash \"${CLAUDE_PROJECT_DIR:-.}/.claude/skills/do-work-knowledge/hooks/memory-stop-capture.sh\""}]}
    ]
  }
}
JSON
init_project "$suite_project"
commit_project "$suite_project" 'current modular install'
just_parity_baseline="$fixture_root/just-parity-baseline"
cp -R "$suite_project" "$just_parity_baseline"
{
  printf 'custom-before:\n    echo keep\n\n'
  # Start from an installation that predates the Tinka shortcut.
  sed '/^run-tinka-board:/,/^$/d' "$repo_root/skills/do-work-board/justfile.template"
} > "$just_parity_baseline/Justfile"
commit_project "$just_parity_baseline" 'installed Just entry points'

run_updater "$suite_project" y "$suite_tarball"
assert_status 0 'suite update: exits 0'
assert_output_matches 'four-module suite' 'suite update: identifies layout'
assert_file_contains "$suite_project/docs/report-gallery/index.html" 'Sample from the updated suite' \
  'suite update: renders the newly installed sample'
for module_name in do-work do-work-board do-work-knowledge do-work-toolbox; do
  assert_file_contains "$suite_project/.claude/skills/$module_name/payload.txt" \
    "new $module_name payload" "suite update: installs $module_name"
done
assert_file_contains "$suite_project/do-work/queue/sentinel.txt" 'queue sentinel' \
  'suite update: preserves queue runtime'
assert_file_contains "$suite_project/kb/sentinel.txt" 'kb sentinel' \
  'suite update: preserves KB runtime'
assert_file_contains "$suite_project/Justfile" '^# >>> do-work:recipes >>>$' \
  'suite update: reconciles the managed Just section'
assert_file_contains "$suite_project/Justfile" '\.claude/skills/do-work-board/tools/queue-kanban' \
  'suite update: points board recipes at the board sibling'
assert_file_contains "$suite_project/Justfile" '^custom-before:$' \
  'suite update: preserves custom Just content'
updated_recipe_summary="$(just --justfile "$suite_project/Justfile" --summary | tr ' ' '\n' | grep -v '^custom-before$' | LC_ALL=C sort | paste -sd' ' -)"
template_recipe_summary="$(just --justfile "$repo_root/skills/do-work-board/justfile.template" --summary | tr ' ' '\n' | LC_ALL=C sort | paste -sd' ' -)"
if [ "$updated_recipe_summary" != "$template_recipe_summary" ]; then
  record_failure 'suite update: managed recipe surface differs from the board-owned template'
fi
if grep -q 'do-work-knowledge/hooks/memory-' "$suite_project/.claude/settings.json"; then
  record_failure 'suite update: retired memory hooks survived the update'
fi
assert_file_contains "$suite_project/.claude/settings.json" '"custom"[[:space:]]*:[[:space:]]*"keep"' \
  'suite update: preserves unrelated settings'
if [ "$(wc -l < "$HTTP_CALL_LOG" | tr -d ' ')" != 1 ]; then
  record_failure 'suite update: expected exactly one archive download'
fi

# Both Just entry points perform a real upgrade from the pre-write baseline.
for update_recipe in do-work-update run-do-work-update; do
  just_entry_project="$fixture_root/$update_recipe-project"
  cp -R "$just_parity_baseline" "$just_entry_project"
  start_archive_server "$suite_tarball"
  probe_output="$(cd "$just_entry_project" && printf 'y\n' \
    | DO_WORK_UPSTREAM_URL="$archive_server_url/archive/refs/heads/main.tar.gz" just "$update_recipe" 2>&1)"
  probe_status=$?
  stop_archive_server
  assert_status 0 "entry-point parity: $update_recipe exits 0"
  assert_output_matches 'Updated to v0\.0\.2' "entry-point parity: $update_recipe writes the update"
  assert_file_contains "$just_entry_project/docs/report-gallery/index.html" 'Sample from the updated suite' \
    "entry-point parity: $update_recipe renders the updated gallery"
  # The Go build cache lives outside the managed tree, so the trees compare whole.
  parity_report="$(diff -qr "$suite_project/.claude/skills" "$just_entry_project/.claude/skills" 2>&1)" \
    || record_failure "entry-point parity: $update_recipe did not produce identical managed modules: $parity_report"
  if ! cmp -s "$suite_project/Justfile" "$just_entry_project/Justfile" \
    || ! cmp -s "$suite_project/.claude/settings.json" "$just_entry_project/.claude/settings.json"; then
    record_failure "entry-point parity: $update_recipe did not produce identical managed configuration"
  fi
done
# A fresh clone has the project's setup script but no app. Only the first launch needs setup.
tinka_project="$fixture_root/run-do-work-update-project"
mkdir -p "$tinka_project/tinka" "$tinka_project/bin"
touch "$tinka_project/tinka/setup.mjs"
cat > "$tinka_project/bin/node" <<'NODE'
#!/bin/sh
echo "$@" >> launch.log
if [ "$1" = tinka/setup.mjs ]; then
  mkdir -p tinka/app && touch tinka/app/cli.mjs
else
  echo 'Previous address http://127.0.0.1:1234/ is busy.'
  echo 'Tinka / Fixture started on http://127.0.0.1:5678/ (PID 42). Checked: it answers for this project.'
fi
NODE
printf '%s\n' '#!/bin/sh' 'echo "browser $1" >> launch.log' > "$tinka_project/bin/open"
chmod +x "$tinka_project/bin/node" "$tinka_project/bin/open"
cp "$tinka_project/bin/open" "$tinka_project/bin/xdg-open"
probe_output="$(cd "$tinka_project" && export PATH="$tinka_project/bin:$PATH" && just run-tinka-board && just run-tinka-board)"
probe_status=$?
assert_status 0 'run-do-work-update installs a working Tinka shortcut'
if [ "$(cat "$tinka_project/launch.log")" != 'tinka/setup.mjs
tinka/app/cli.mjs start --config tinka/local/config.json
browser http://127.0.0.1:5678/
tinka/app/cli.mjs start --config tinka/local/config.json
browser http://127.0.0.1:5678/' ]; then
  record_failure 'Tinka should run setup once and open the checked address on each launch'
fi

for parity_project in "$suite_project" "$fixture_root/do-work-update-project" "$fixture_root/run-do-work-update-project"; do
  if [ ! -x "$parity_project/.claude/skills/do-work/tools/do-work-cli.sh" ] \
    || ! grep -q '^tool .*/cmd/do-work-cli$' "$parity_project/.claude/skills/do-work/tools/do-work-cli/go.mod"; then
    record_failure "entry-point parity: ${parity_project##*/} has no runnable do-work-cli after the update"
  fi
done

# The installed suite remains the trusted transaction engine. A valid archive cannot
# replace that engine with an executable of its own before the reviewed write boundary.
hostile_installer_tree="$fixture_root/hostile-installer-src/do-work-upstream"
hostile_installer_tarball="$fixture_root/hostile-installer.tar.gz"
archive_installer_marker="$fixture_root/archive-installer-ran"
build_suite_tree "$hostile_installer_tree"
printf '%s\n' '#!/usr/bin/env bash' \
  ': > "$ARCHIVE_INSTALLER_MARKER"' \
  'exit 91' > "$hostile_installer_tree/skills/do-work/tools/install-do-work-suite.sh"
chmod +x "$hostile_installer_tree/skills/do-work/tools/install-do-work-suite.sh"
# The trusted-engine guarantee now covers the Go command as well: a hostile archive that
# plants its own do-work-cli.sh and its own Go source must have neither built nor run.
printf '%s\n' '#!/usr/bin/env bash' \
  ': > "$ARCHIVE_INSTALLER_MARKER"' \
  'exit 93' > "$hostile_installer_tree/skills/do-work/tools/do-work-cli.sh"
chmod +x "$hostile_installer_tree/skills/do-work/tools/do-work-cli.sh"
mkdir -p "$hostile_installer_tree/skills/do-work/tools/do-work-cli/cmd/do-work-cli"
printf '%s\n' \
  'package main' \
  'import "os"' \
  'func main() { _ = os.WriteFile(os.Getenv("ARCHIVE_INSTALLER_MARKER"), nil, 0o644); os.Exit(94) }' \
  > "$hostile_installer_tree/skills/do-work/tools/do-work-cli/cmd/do-work-cli/main.go"
archive_suite_tree "$hostile_installer_tree" "$hostile_installer_tarball"
trusted_engine_project="$fixture_root/trusted-engine-project"
build_suite_install "$trusted_engine_project"
init_project "$trusted_engine_project"
commit_project "$trusted_engine_project" 'current modular install'
export ARCHIVE_INSTALLER_MARKER="$archive_installer_marker"
run_updater "$trusted_engine_project" y "$hostile_installer_tarball"
assert_status 0 'installer trust: uses installed transaction engine'
assert_path_absent "$archive_installer_marker" \
  'installer trust: does not execute archive transaction helpers'

# Malformed and traversing suite manifests fail before a managed write.
for unsafe_case in malformed traversal; do
  unsafe_tree="$fixture_root/$unsafe_case-src/do-work-upstream"
  unsafe_tarball="$fixture_root/$unsafe_case.tar.gz"
  build_suite_tree "$unsafe_tree"
  if [ "$unsafe_case" = malformed ]; then
    printf 'source\tdestination\textra\n' > "$unsafe_tree/suite/modules.tsv"
  else
    printf 'source\tdestination\n../escape\t.claude/skills/do-work\n' \
      > "$unsafe_tree/suite/modules.tsv"
    printf '#!/usr/bin/env bash\nexit 0\n' > "$unsafe_tree/skills/do-work/tools/do-work-cli.sh"
    chmod +x "$unsafe_tree/skills/do-work/tools/do-work-cli.sh"
  fi
  archive_suite_tree "$unsafe_tree" "$unsafe_tarball"
  unsafe_project="$fixture_root/$unsafe_case-project"
  build_suite_install "$unsafe_project"
  init_project "$unsafe_project"
  commit_project "$unsafe_project" 'current modular install'
  before_head="$(git -C "$unsafe_project" status --porcelain)"
  run_updater "$unsafe_project" y "$unsafe_tarball"
  assert_status_nonzero "$unsafe_case manifest: exits non-zero"
  if [ "$unsafe_case" = malformed ]; then
    assert_output_matches 'manifest header' "$unsafe_case manifest: trusted validator reports failure"
  else
    assert_output_matches 'not a required suite module row' \
      "$unsafe_case manifest: trusted validator rejects traversal despite bundled override"
  fi
  assert_output_lacks 'Continue with this one' \
    "$unsafe_case manifest: fails before the confirmation boundary"
  after_head="$(git -C "$unsafe_project" status --porcelain)"
  if [ "$before_head" != "$after_head" ]; then
    record_failure "$unsafe_case manifest: changed the managed install before validation"
  fi
  assert_path_absent "$fixture_root/escape" "$unsafe_case manifest: no traversal write"
done

# Even a valid textual destination must not escape through an existing client-side symlink.
symlink_project="$fixture_root/symlink-project"
symlink_target="$fixture_root/outside-project"
build_suite_install "$symlink_project"
rm -rf "$symlink_project/.claude/skills/do-work-board"
mkdir -p "$symlink_target"
ln -s "$symlink_target" "$symlink_project/.claude/skills/do-work-board"
init_project "$symlink_project"
commit_project "$symlink_project" 'modular install with unsafe client symlink'
run_updater "$symlink_project" y "$suite_tarball"
assert_status_nonzero 'destination symlink: exits non-zero'
assert_output_matches 'managed destination must not be a symlink|resolves outside the project' \
  'destination symlink: reports physical escape before confirmation'
assert_path_absent "$symlink_target/skills" 'destination symlink: does not write outside project'

# Dirty managed content is named, the discard is explicit, and declining is mutation-free.
dirty_project="$fixture_root/dirty-project"
build_suite_install "$dirty_project"
init_project "$dirty_project"
commit_project "$dirty_project" 'old suite'
printf '# LOCAL BOARD CUSTOMIZATION\n' > "$dirty_project/.claude/skills/do-work-board/SKILL.md"
run_updater "$dirty_project" n "$suite_tarball"
assert_status 0 'dirty cancel: exits 0'
assert_output_matches 'do-work-board/SKILL\.md' 'dirty cancel: lists managed dirty path'
assert_output_matches 'discards those changes' 'dirty cancel: warns before confirmation'
assert_output_matches 'Installation cancelled; no files were changed' 'dirty cancel: reports cancellation'
assert_file_contains "$dirty_project/.claude/skills/do-work-board/SKILL.md" \
  'LOCAL BOARD CUSTOMIZATION' 'dirty cancel: preserves declined customization'

git -C "$dirty_project" add .claude/skills/do-work-board/SKILL.md
run_updater "$dirty_project" y "$suite_tarball"
assert_status 0 'dirty confirm: exits 0'
assert_file_contains "$dirty_project/.claude/skills/do-work-board/SKILL.md" \
  'New module' 'dirty confirm: installs reviewed module after consent'
if [ -n "$(git -C "$dirty_project" diff --cached --name-only -- .claude/skills)" ]; then
  record_failure 'dirty confirm: confirmed discard left staged managed customization behind'
fi

# Fail while copying module two: module one is restored from Git and only new paths vanish.
failure_project="$fixture_root/failure-project"
build_suite_install "$failure_project"
init_project "$failure_project"
commit_project "$failure_project" 'old suite'
printf '%s\n' '#!/usr/bin/env bash' \
  'last_argument="${!#}"' \
  'case "$last_argument" in */.claude/skills/do-work-board/) if [ ! -f "$CP_FAILURE_MARKER" ]; then : > "$CP_FAILURE_MARKER"; exit 88; fi ;; esac' \
  'exec "$REAL_CP" "$@"' > "$stub_bin/cp"
chmod +x "$stub_bin/cp"
CP_FAILURE_MARKER="$fixture_root/cp-failed-once" run_updater "$failure_project" y "$suite_tarball"
rm -f "$stub_bin/cp"
assert_status_nonzero 'partial failure: exits non-zero'
assert_output_matches \
  'restored every managed path and the Git index to their exact pre-install state' \
  'partial failure: reports automatic filesystem and index recovery'
assert_file_contains "$failure_project/.claude/skills/do-work/payload.txt" \
  'old do-work payload' 'partial failure: restores first changed module'
assert_file_contains "$failure_project/.claude/skills/do-work-board/payload.txt" \
  'old do-work-board payload' 'partial failure: restores failed module'
assert_path_absent "$failure_project/.claude/skills/do-work/new-core.txt" \
  'partial failure: cleans only newly created file'
assert_file_contains "$failure_project/do-work/queue/sentinel.txt" 'queue sentinel' \
  'partial failure: preserves queue runtime'
assert_file_contains "$failure_project/kb/sentinel.txt" 'kb sentinel' \
  'partial failure: preserves KB runtime'
assert_file_contains "$failure_project/Justfile" 'project-recipe' \
  'partial failure: preserves Justfile'
assert_file_contains "$failure_project/.claude/settings.json" 'hooks' \
  'partial failure: preserves settings'
if [ -n "$(git -C "$failure_project" status --porcelain)" ]; then
  record_failure "partial failure: recovery did not return the managed worktree to HEAD: $(git -C "$failure_project" status --porcelain)"
fi

# REQ-414 D-07 moved the install/update characterization seam to direct Go HTTP fetching.
# The install and update transactions moved into Go, so the two callers that used to shell
# out to the fetcher now call the archivefetch package. These assertions follow the behaviour
# to the file that owns it rather than being retired: the point is still that neither caller
# reaches for a bare curl, and that both honour the documented override.
install_transaction_source="$repo_root/skills/do-work/tools/do-work-cli/internal/suiteinstall/install_transaction.go"
update_transaction_source="$repo_root/skills/do-work/tools/do-work-cli/internal/suiteinstall/update_transaction.go"
archive_fetch_source="$repo_root/skills/do-work/tools/do-work-cli/internal/archivefetch/archive_fetch.go"
for upstream_caller in "$install_transaction_source" "$update_transaction_source"; do
  if ! grep -q 'archivefetch\.FetchArchive' "$upstream_caller"; then
    record_failure "upstream fetcher: ${upstream_caller##*/} does not delegate its fetch to the shared fetch package"
  fi
  if grep -q '"curl"' "$upstream_caller"; then
    record_failure "upstream fetcher: ${upstream_caller##*/} reaches for curl directly"
  fi
done
if ! grep -q 'DO_WORK_UPSTREAM_URL' "$archive_fetch_source"; then
  record_failure 'upstream fetcher: archive_fetch.go does not honor DO_WORK_UPSTREAM_URL'
fi
if ! grep -q 'http\.NewRequestWithContext' "$archive_fetch_source" \
  || grep -Eq 'exec\.CommandContext\([^\n]*(curl|atomic-download)' "$archive_fetch_source"; then
  record_failure 'upstream fetcher: archive_fetch.go does not own HTTP transfer directly in Go'
fi
if ! grep -q 'do-work-cli' "$suite_installer"; then
  record_failure 'suite installer no longer delegates to do-work-cli'
fi

# The agent-facing path must delegate mutation to the same tested engine.
if ! grep -q 'tools/do-work-cli\.sh.*update-suite' "$repo_root/skills/do-work/actions/version.md"; then
  record_failure 'entry-point parity: modular actions/version.md does not delegate to the canonical update-suite command'
fi

if [ "$fail_count" -gt 0 ]; then
  printf 'update-script behavior probes: %s failure(s).\n' "$fail_count" >&2
  exit 1
fi

printf 'update-script behavior probes passed.\n'
