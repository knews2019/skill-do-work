#!/usr/bin/env bash
# Sourced by a case's setup.sh. Writes do-work queue records in the shape the suite's own capture produces.

# add_user_request UR-001 "Title" "REQ-001, REQ-002" <<<"the owner's exact words"
add_user_request() {
  local id="$1" title="$2" requests="$3" words
  words="$(cat)"
  mkdir -p "do-work/user-requests/$id"
  { printf -- '---\nid: %s\ntitle: %s\ncreated_at: 2026-12-20T09:00:00Z\nrequests: [%s]\nword_count: %s\n---\n\n## Full Verbatim Input\n\n> ```\n' \
      "$id" "'${title//\'/\'\'}'" "$requests" "$(wc -w <<<"$words" | tr -d ' ')"
    sed 's/^/> /' <<<"$words"
    printf '> ```\n'; } >"do-work/user-requests/$id/input.md"
}

# add_request <folder under do-work> REQ-001 slug "Title" status UR-001 "extra: frontmatter lines" <<<"markdown body after the title"
add_request() {
  local folder="$1" id="$2" slug="$3" title="$4" status="$5" user_request="$6" extra="${7:-}"
  mkdir -p "do-work/$folder"
  { printf -- '---\nid: %s\ntitle: %s\nstatus: %s\ncreated_at: 2026-12-20T09:00:00Z\nuser_request: %s\ndomain: general\nprime_files: []\ntdd: false\nmaintenance: false\n' \
      "$id" "'${title//\'/\'\'}'" "$status" "$user_request"
    [ -z "$extra" ] || printf '%s\n' "$extra"
    printf -- '---\n\n# %s\n\n' "$title"
    cat; } >"do-work/$folder/$id-$slug.md"
}

commit_fixture() { git add -A && git commit -qm "$1"; }
