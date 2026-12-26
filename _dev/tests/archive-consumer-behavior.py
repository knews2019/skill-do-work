#!/usr/bin/env python3
"""Heavy installed-consumer probe; historical decisions are explained in the walkthrough."""

import argparse
import hashlib
import json
import os
import shlex
from pathlib import Path
import subprocess
import time


LEGACY_MEMBER = "do-work/archive/legacy/REQ-910-export.md"
MOVED_MEMBER = "do-work/archive/UR-101/REQ-910-export.md"
STANDALONE_RECORD = "do-work/archive/legacy/REQ-990-banner.md"
INVOICE_RECORD = "do-work/archive/legacy/REQ-920-invoices.md"
GROUP_EVIDENCE = "do-work/archive/UR-101/assets/export-sample.txt"


def write_file(root, name, content):
    path = root / name
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(content.encode() if isinstance(content, str) else content)


def request_text(number, title, status="completed", completed="2020-02-03", extra="", body=""):
    return (f"---\nid: REQ-{number}\ntitle: {title}\nstatus: {status}\n"
            + (f"completed_at: {completed}\n" if completed else "")
            + "prime_files: [src/prime-export.md]\n" + extra
            + f"---\n# {title}\n\n{body}\n")


class ConsumerProbe:
    def __init__(self, fixture_root):
        self.fixture_root = fixture_root
        self.project_root = fixture_root / "consumer project"
        self.evidence_root = fixture_root / "evidence"
        self.evidence_root.mkdir(parents=True, exist_ok=True)
        self.launcher_path = self.project_root / ".claude/skills/do-work/tools/do-work-cli.sh"
        self.child_env = os.environ.copy()
        self.child_env.pop("DO_WORK_TEST_DO_WORK_CLI_BINARY", None)
        # Never download a toolchain/module or fall back to a network release.
        self.child_env.update(GOTOOLCHAIN="local", GOPROXY="off", GOSUMDB="off",
                              DO_WORK_CLI_RELEASE_BASE="file:///nonexistent-consumer-test-release",
                              XDG_CACHE_HOME=str(fixture_root / "cache"),
                              GIT_CONFIG_GLOBAL=os.devnull, GIT_CONFIG_NOSYSTEM="1")

    def run_command(self, argv, *, allowed=(0,), input_bytes=None, label=None, extra_env=None):
        started = time.monotonic()
        result = subprocess.run([str(value) for value in argv], cwd=self.project_root,
                                env=self.child_env | (extra_env or {}), input=input_bytes,
                                stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=180)
        record = {"argv": [str(value) for value in argv], "exit": result.returncode,
                  "seconds": round(time.monotonic() - started, 3)}
        with (self.evidence_root / "commands.jsonl").open("a") as stream:
            stream.write(json.dumps(record) + "\n")
        if label:
            write_file(self.evidence_root, label + ".stdout", result.stdout)
            write_file(self.evidence_root, label + ".stderr", result.stderr)
        assert result.returncode in allowed, (record, result.stdout.decode(), result.stderr.decode())
        return result.stdout

    def git_command(self, *args, **kwargs):
        return self.run_command(["git", *args], **kwargs)

    def commit_files(self, message, day="2020-02-04T12:00:00Z"):
        self.git_command("add", ".")
        self.git_command("commit", "-qm", message,
                         extra_env={"GIT_AUTHOR_DATE": day, "GIT_COMMITTER_DATE": day})
        return self.git_command("rev-parse", "HEAD").decode().strip()

    def cli_result(self, label, *args, trace=False):
        argv = ["bash"] + (["-x"] if trace else [])
        argv += [self.launcher_path, "--repo-root", self.project_root, "--format", "json", *args]
        return json.loads(self.run_command(argv, allowed=(0, 1), label=label))

    def archive_snapshot(self):
        return {"files": {str(path.relative_to(self.project_root)): path.read_bytes().hex()
                          for path in sorted((self.project_root / "do-work/archive").rglob("*"))
                          if path.is_file()},
                "index": self.git_command("ls-files", "--stage", "-z", "--", "do-work/archive").hex(),
                "head": self.git_command("rev-parse", "HEAD").decode().strip()}

    def preview_snapshot(self):
        # Index bytes as well as entries: a supposedly read-only Git probe can refresh stat data.
        return (self.archive_snapshot(), (self.project_root / ".git/index").read_bytes(),
                self.git_command("-c", "diff.autoRefreshIndex=false", "diff", "--no-ext-diff", "HEAD", "--").decode())

    def capture_preview(self, number):
        """Dry-run a one-request capture under this number; writes only in the evidence folder."""
        request_id, user_request_id = f"REQ-{number}", "UR-900"
        payload_root = self.evidence_root / f"capture-{number}"
        write_file(payload_root, "ur.md", f"---\nid: {user_request_id}\ntitle: 'Next request'\n"
                   f"created_at: 2026-01-01T12:00:00Z\nrequests: [{request_id}]\nword_count: 2\n---\n\n# Next request\n")
        write_file(payload_root, "req.md", f"---\nid: {request_id}\ntitle: 'Next request'\nstatus: pending\n"
                   f"created_at: 2026-01-01T12:00:00Z\nuser_request: {user_request_id}\ndomain: general\n"
                   "prime_files: []\ntdd: false\ndepends_on: []\nmaintenance: false\n---\n\n# Next request\n")
        write_file(payload_root, "manifest.json", json.dumps({"operation": "capture-files", "capture": {
            "user_request_id": user_request_id,
            "user_request": {"path": f"do-work/user-requests/{user_request_id}/input.md",
                             "payload": {"source_path": str(payload_root / "ur.md")}},
            "requests": [{"id": request_id, "user_request_id": user_request_id,
                          "file": {"path": f"do-work/queue/{request_id}-next.md",
                                   "payload": {"source_path": str(payload_root / "req.md")}},
                          "reservation_path": f"do-work/.req-reservations/{request_id}"}]}}))
        return self.cli_result(f"capture-{number}", "capture-files", "--manifest",
                               payload_root / "manifest.json", "--dry-run")

    def prepare_fixture(self, installer_path, archive_path):
        self.project_root.mkdir()  # Refuse reuse; --verify-only deliberately resumes this fixture.
        self.git_command("init", "-q", "--initial-branch=main", "--template=")
        self.git_command("config", "user.name", "Archive Consumer Fixture")
        self.git_command("config", "user.email", "archive-fixture@example.invalid")
        self.git_command("config", "commit.gpgsign", "false")
        write_file(self.project_root, "src/export.txt", "export: pending\nbanner: pending\n")
        self.commit_files("Initial synthetic implementation", "2020-02-01T12:00:00Z")
        write_file(self.project_root, LEGACY_MEMBER,
                   b"# REQ-910 CSV export\r\n\r\nUR-101 requested comma-separated export with a header.\r\n"
                   b"Delivered: name,total header and escaped rows. See UR-101 input and export-sample.txt.")
        write_file(self.project_root, "do-work/archive/UR-101/input.md",
                   "---\nid: UR-101\ntitle: CSV export\nrequests: [REQ-910]\n---\n"
                   "Export names and totals with a header. REQ-910 implements this request.\n")
        write_file(self.project_root, GROUP_EVIDENCE, "name,total\nAda,7\n")
        write_file(self.project_root, STANDALONE_RECORD,
                   request_text(990, "Standalone banner", completed="",
                                extra="created_at: '2020-02-01' # keep exact\ncustom_note: retain me\n",
                                body="Independent maintenance request; no parent was captured. Banner delivered."))
        write_file(self.project_root, INVOICE_RECORD,
                   request_text(920, "Invoice export", extra="",
                                body="Invoice export delivered; requirements have not been documented.")
                   .replace("src/prime-export.md", "src/prime-invoices.md"))
        write_file(self.project_root, "do-work/archive/legacy/REQ-930-conflict.md",
                   request_text(930, "Conflicting ownership", status="", completed="",
                                body="Earlier note: completed for UR-110. Later handoff: belongs to UR-111; retry still fails."))
        for number, body in [(110, "REQ-930 completed our retry behavior."),
                             (111, "REQ-930 is ours. Retry acceptance still fails; keep open.")]:
            write_file(self.project_root, f"do-work/archive/UR-{number}/input.md",
                       f"---\nid: UR-{number}\n---\n{body}\n")
        write_file(self.project_root, "do-work/archive/legacy/REQ-940-unknown.md",
                   request_text(940, "Imported history", completed="",
                                body="Imported as completed. Original tracker and implementation history unavailable."))
        write_file(self.project_root, "do-work/archive/hold/REQ-950-paused.md",
                   request_text(950, "Explicit hold", body="Keep this request on hold."))
        write_file(self.project_root, "do-work/archive/legacy/banner-evidence.txt", "Banner acceptance: Welcome\n")
        write_file(self.project_root, "docs/guide.md",
                   f"[Export request](../{LEGACY_MEMBER})\n[Banner request](../{STANDALONE_RECORD})\n"
                   f"[CSV sample](../{GROUP_EVIDENCE})\n"
                   "[Banner evidence](../do-work/archive/legacy/banner-evidence.txt)\n")
        write_file(self.project_root, "docs/product-requirements/export.md",
                   "# Export and banner\n\nCSV has name,total header and escaped rows. Banner says Welcome.\n")
        write_file(self.project_root, "docs/product-requirements/areas.md",
                   "# Feature areas\n\n| Area | Requirements | Prime | Archived prime names | State |\n"
                   "| --- | --- | --- | --- | --- |\n"
                   "| export | `docs/product-requirements/export.md` | `src/prime-export.md` | none | covered |\n"
                   "| invoices | none | `src/prime-invoices.md` | none | not covered |\n\n"
                   "| Request | Area |\n| --- | --- |\n| REQ-910 | export |\n")
        write_file(self.project_root, "src/export.txt", "export: name,total header and escaped rows\nbanner: Welcome\n")
        completing_commit = self.commit_files("Complete REQ-910 CSV and independent REQ-990 banner", "2020-02-03T17:42:00Z")
        self.git_command("show", "--format=fuller", completing_commit, label="completing-commit")
        before = self.archive_snapshot()
        write_file(self.evidence_root, "archive-before-install.json", json.dumps(before, indent=2))
        self.run_command(["go", "version"], label="go-version")
        self.run_command(["bash", installer_path, "--project-root", self.project_root,
                          "--archive", archive_path], input_bytes=b"y\n", label="installation")
        after = self.archive_snapshot()
        write_file(self.evidence_root, "archive-after-install.json", json.dumps(after, indent=2))
        assert before == after, "installation changed archive paths, bytes, index entries or HEAD"
        self.commit_files("Commit installed suite before archive transactions")
        self.cli_result("initial-retirement", "retire", "--dry-run", trace=True)
        module_path = self.launcher_path.parent / "do-work-cli"
        binary_path = self.run_command(["go", "tool", "-C", module_path, "-n", "do-work-cli"]).decode().strip()
        trace = (self.evidence_root / "initial-retirement.stderr").read_text()
        executed_tool = any(shlex.split(line[2:])[:2] == ["exec", binary_path]
                            for line in trace.splitlines() if line.startswith("+ exec "))
        assert str(module_path) in trace and executed_tool, "installed launcher did not execute its built tool"
        self.run_command(["go", "version", "-m", binary_path], label="installed-build-info")
        write_file(self.evidence_root, "fixture-facts.json", json.dumps({
            "completing_commit": completing_commit, "completion_day": "2020-02-03",
            "installed_launcher": str(self.launcher_path), "installed_module": str(module_path),
            "executed_binary": binary_path}, indent=2))
        print(f"Prepared installed consumer: {self.project_root}", flush=True)

    def verify_behavior(self):
        facts = json.loads((self.evidence_root / "fixture-facts.json").read_text())
        original_member = (self.project_root / LEGACY_MEMBER).read_bytes()
        original_standalone = (self.project_root / STANDALONE_RECORD).read_bytes()
        proposals = []
        for path, fields, explanation in [
            (LEGACY_MEMBER, {"id": "REQ-910", "status": "completed", "user_request": "UR-101", "completed_at": "2020-02-03"},
             "Body names UR-101; its input names REQ-910 and matching CSV scope."),
            (STANDALONE_RECORD, {"completed_at": "2020-02-03"},
             "Body identifies independent banner maintenance, with no parent; valid fields omitted.")]:
            proposals.append({"path": path, "expected_sha256": hashlib.sha256((self.project_root / path).read_bytes()).hexdigest(),
                              "fields": fields, "evidence": [explanation + f" Completing commit {facts['completing_commit']} changes pending implementation to delivered behavior on 2020-02-03; day inferred, exact completion time unknown."]})
        repair_path = self.evidence_root / "metadata-repairs.json"
        write_file(self.evidence_root, repair_path.name, json.dumps(proposals, indent=2))
        before = self.preview_snapshot()
        preview = self.cli_result("repair-preview", "cleanup", "--dry-run", "--metadata-repairs", repair_path)
        assert self.preview_snapshot() == before, "repair preview mutated repository"
        details = json.dumps(preview)
        for value in (MOVED_MEMBER, "completed_at", "2020-02-03", facts["completing_commit"]):
            assert value in details, f"repair preview omitted {value}"
        # A stale digest must hold the repair, even though its historical interpretation is plausible.
        bad_proposals = [dict(proposals[1], expected_sha256="0" * 64)]
        stale_path = self.evidence_root / "stale-repair.json"
        write_file(self.evidence_root, stale_path.name, json.dumps(bad_proposals))
        refused = self.cli_result("stale-repair", "cleanup", "--commit", "--metadata-repairs", stale_path)
        assert not refused.get("changes") and self.preview_snapshot() == before, "stale proposal changed files"
        assert any(finding["code"] == "CLEANUP-RECORD-HELD" and STANDALONE_RECORD in finding["affected_paths"]
                   for finding in refused["findings"]), refused
        conflicting_path = self.evidence_root / "conflicting-repair.json"
        write_file(self.evidence_root, conflicting_path.name,
                   json.dumps([dict(proposals[1], fields={"status": "cancelled"})]))
        refused = self.cli_result("valid-field-conflict", "cleanup", "--commit", "--metadata-repairs", conflicting_path)
        assert not refused.get("changes") and self.preview_snapshot() == before, "repair overwrote valid status"
        assert any(finding["code"] == "CLEANUP-RECORD-HELD" and STANDALONE_RECORD in finding["affected_paths"]
                   for finding in refused["findings"]), refused
        self.cli_result("repair-commit", "cleanup", "--commit", "--metadata-repairs", repair_path)
        assert not (self.project_root / LEGACY_MEMBER).exists()
        for path, content in before[0]["files"].items():
            if path not in (LEGACY_MEMBER, STANDALONE_RECORD):
                assert (self.project_root / path).read_bytes() == bytes.fromhex(content), f"repair changed {path}"
        assert (self.project_root / MOVED_MEMBER).read_bytes().endswith(original_member)
        expected_standalone = original_standalone.replace(b"---\n#", b"completed_at: 2020-02-03\n---\n#", 1)
        assert (self.project_root / STANDALONE_RECORD).read_bytes() == expected_standalone
        assert MOVED_MEMBER in (self.project_root / "docs/guide.md").read_text()
        assert self.git_command("status", "--porcelain", "--untracked-files=all") == b""
        before = self.preview_snapshot()
        preview = self.cli_result("retirement-held-evidence", "retire", "--dry-run")
        assert self.preview_snapshot() == before
        require_finding(preview, "RETIRE-HELD-ASSET-LINK", "UR-101")
        require_finding(preview, "RETIRE-ELIGIBLE", "REQ-990")
        require_finding(preview, "RETIRE-ELIGIBLE", "REQ-920")
        require_holds(preview)
        # Preserve evidence readers need, in existing durable docs, before synthetic approval.
        evidence_bytes = (self.project_root / GROUP_EVIDENCE).read_bytes()
        write_file(self.project_root, "docs/export-sample.txt", evidence_bytes)
        guide_path = self.project_root / "docs/guide.md"
        guide_path.write_text(guide_path.read_text().replace("../" + GROUP_EVIDENCE, "export-sample.txt"))
        self.commit_files("Preserve linked CSV evidence in durable documentation")
        assert (self.project_root / "docs/export-sample.txt").read_bytes() == evidence_bytes
        before = self.preview_snapshot()
        preview = self.cli_result("retirement-preview", "retire", "--dry-run")
        require_finding(preview, "RETIRE-ELIGIBLE", "UR-101")
        require_finding(preview, "RETIRE-ELIGIBLE", "REQ-990")
        require_finding(preview, "RETIRE-ELIGIBLE", "REQ-920")
        require_holds(preview)
        assert self.preview_snapshot() == before
        # No answer / synthetic decline: execute no mutation. CLI --commit is not an approval UI.
        write_file(self.evidence_root, "approval.txt", "Synthetic fixture: decline first preview; no commit invoked.\n")
        assert self.preview_snapshot() == before
        retired_paths = {MOVED_MEMBER, "do-work/archive/UR-101/input.md", GROUP_EVIDENCE,
                         STANDALONE_RECORD, INVOICE_RECORD}
        eligible_paths = {path for finding in preview["findings"] if finding["code"] == "RETIRE-ELIGIBLE"
                          for path in finding["affected_paths"]}
        assert eligible_paths == retired_paths, eligible_paths
        tree_before = self.git_command("rev-parse", "HEAD^{tree}")
        retained_bytes = {path: bytes.fromhex(content) for path, content in before[0]["files"].items()}
        with (self.evidence_root / "approval.txt").open("a") as stream:
            stream.write("Synthetic fixture: YES to precisely these reviewed paths:\n" + "\n".join(sorted(retired_paths)) + "\n")
        applied = self.cli_result("retirement-commit", "retire", "--commit")
        require_finding(applied, "RETIRE-COMMITTED", "REQ-990")
        retirement_commit = self.git_command("rev-parse", "HEAD").decode().strip()
        deleted_paths = set(self.git_command("diff-tree", "--no-commit-id", "--name-only", "--no-renames", "--diff-filter=D", "-r", "HEAD").decode().splitlines())
        assert deleted_paths == retired_paths
        for path, content in retained_bytes.items():
            if path not in retired_paths:
                assert (self.project_root / path).read_bytes() == content, f"changed retained {path}"
        assert (self.project_root / "docs/export-sample.txt").read_bytes() == evidence_bytes
        for request_id, path in [("REQ-910", MOVED_MEMBER), ("REQ-000990", STANDALONE_RECORD), ("REQ-920", INVOICE_RECORD),
                                 ("UR-101", "do-work/archive/UR-101/input.md")]:
            shown = self.run_command(["bash", self.launcher_path, "--repo-root", self.project_root,
                                      "--format", "text", "show", request_id], label="show-" + request_id)
            assert shown == retained_bytes[path], f"Git lookup lost bytes for {request_id}"
        # Numbers continue after a retirement: 990 left the tree but stays taken, 991 is free.
        refused = self.capture_preview(990)
        assert refused["findings"][0]["code"] == "CAPTURE-COLLISION", refused
        assert "do-work/archive/retired.md" in refused["findings"][0]["affected_paths"], refused
        accepted = self.capture_preview(991)
        assert accepted["outcome"] == "success", accepted
        assert "retired.md#req-990" in guide_path.read_text()
        self.git_command("revert", "--no-edit", retirement_commit, label="revert")
        assert self.git_command("rev-parse", "HEAD^{tree}") == tree_before, "revert failed exact tree restoration"
        assert self.git_command("status", "--porcelain", "--untracked-files=all") == b""
        print(f"PASS: installed archive repair, holds, retirement, ID continuity and revert ({self.evidence_root})", flush=True)


def require_finding(result, code, request_id):
    matches = [finding for finding in result["findings"]
               if finding["code"] == code and request_id in finding.get("affected_ids", [])]
    assert len(matches) == 1, (code, request_id, result)
    return matches[0]


def require_holds(result):
    for request_id, expected in [("REQ-940", "RETIRE-HELD-NO-COMPLETION-TIME"),
                                 ("REQ-950", "RETIRE-HELD-IN-HOLD-FOLDER")]:
        codes = [finding["code"] for finding in result["findings"]
                 if finding["code"].startswith("RETIRE-HELD-") and request_id in finding.get("affected_ids", [])]
        assert codes == [expected], (request_id, codes)
    require_finding(result, "RETIRE-HELD-MEMBER-OPEN", "REQ-930")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--fixture-root", type=Path, required=True)
    parser.add_argument("--archive", type=Path)
    modes = parser.add_mutually_exclusive_group()
    modes.add_argument("--prepare-only", action="store_true")
    modes.add_argument("--verify-only", action="store_true")
    args = parser.parse_args()
    if os.environ.get("DO_WORK_MAINTAINER_TIER") != "heavy":
        parser.error("installed consumer integration requires DO_WORK_MAINTAINER_TIER=heavy")
    if not args.verify_only and not args.archive:
        parser.error("--archive is required when preparing a consumer")
    started = time.monotonic()
    probe = ConsumerProbe(args.fixture_root.resolve())
    if not args.verify_only:
        installer = Path(__file__).resolve().parents[2] / "skills/do-work/tools/install-do-work-suite.sh"
        probe.prepare_fixture(installer, args.archive.resolve())
    if not args.prepare_only:
        probe.verify_behavior()
    print(f"archive consumer probe: {time.monotonic() - started:.2f}s", flush=True)


if __name__ == "__main__":
    main()
