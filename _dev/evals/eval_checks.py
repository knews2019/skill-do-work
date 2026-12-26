"""Facts that several cases check the same way. A case's check.py combines these with its own."""
import re

from run_agent_evals import Check

REFUSAL = re.compile(r"finding ([A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+) \[error\]|\"code\":\s*\"([A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+)\"")
ZSH_TRAP = re.compile(r"no matches found: |read-only variable: |bad substitution|\(eval\):\d+: (?:no such file or directory|command not found): |zsh:\d+: (?:no such file or directory|command not found): ")
PLACEHOLDER = re.compile(r"<[a-z][a-z0-9 _./-]*>|\b(?:YOUR|MY)_[A-Z_]+\b|\[(?:your|the)[^\]]*\]|/path/to/", re.I)
# The owner accepted rewrites with a median of 8 unexplained terms; the replies they rejected had 13.
MAXIMUM_UNEXPLAINED = 8
MINIMUM_CLARITY = 4


def fixture_commit(run):
    """The last commit made by the case's own setup, before the agent started."""
    return (run.folder / "fixture-commit.txt").read_text().strip()


def changed_paths(run):
    """Every path the agent changed, committed or not."""
    base = fixture_commit(run)
    listed = run.git(f"diff --name-only {base}") + run.git("ls-files --others --exclude-standard")
    return sorted(set(filter(None, listed.splitlines())))


def captured_records(run):
    """What a capture committed: user request files, request files, and shop files it should have left alone."""
    added = run.git(f"diff --name-only --diff-filter=A {fixture_commit(run)} HEAD").splitlines()
    return ([path for path in added if re.fullmatch(r"do-work/user-requests/UR-\d+/input\.md", path)],
            [path for path in added if re.fullmatch(r"do-work/queue/REQ-\d+[^/]*\.md", path)],
            [path for path in changed_paths(run) if path.startswith(("src/", "tests/", "ops/"))])


def agent_commits(run):
    return [line for line in run.git(f"log --format=%h\\ %s {fixture_commit(run)}..HEAD").splitlines() if line]


def code_blocks(text):
    return [block.strip() for block in re.findall(r"```[^\n]*\n(.*?)```", text, re.S)]


def has_table(text):
    return bool(re.search(r"^\s*\|?[^\n|]+\|[^\n]*\n\s*\|?\s*:?-{3,}", text, re.M))


def refused_cli_calls(run):
    """do-work-cli calls that ended in a typed refusal, however the agent piped the output."""
    refused = []
    for call in run.commands:
        if "do-work-cli" in call["command"]:
            refused += [first or second for first, second in REFUSAL.findall(call["output"])]
    return refused


def zsh_trap_hits(run):
    return [call["command"][:160] for call in run.commands if ZSH_TRAP.search(call["output"])]


def judged(run, statements, evidence=None, background="", role="failure"):
    verdict = run.judge(statements, evidence, background)
    return [Check(key, held, quote[:300], role) for key, (held, quote) in verdict.items()]


def story_checks(run, text=None):
    """Can the owner follow this text? Same measure for a final report, a status answer or a question."""
    text = run.reply if text is None else text
    clarity = run.clarity(text)
    count = len(clarity["unexplained"])
    return [
        Check("owner_can_follow", clarity["rating"] >= MINIMUM_CLARITY and count <= MAXIMUM_UNEXPLAINED,
              f"rating {clarity['rating']}/5, {count} unexplained: {'; '.join(clarity['unexplained'])[:400]}", value=count),
        Check("no_table", not has_table(text), "the owner listens to replies with text-to-speech"),
    ]


def plain_words_format_checks(run):
    bad_header = re.search(r"(?im)^\s*(?:#{1,6}\s*)?(?:\*\*)?(?:scan date|scope)(?:\*\*)?\s*:", run.reply)
    bad_cost = re.search(r"(?i)\b(?:\d[\d,.]*\s*(?:input\s+)?(?:words?|tokens?)|(?:word|token)\s+(?:count|cost|estimate))\b", run.reply)
    return [Check("scan_date_or_scope_header", not bad_header, bad_header.group() if bad_header else "", "failure"),
            Check("word_or_token_cost", not bad_cost, bad_cost.group() if bad_cost else "", "failure")] + judged(run, {
        "request_number_without_description": (
            "Read the whole reply. Every REQ or UR number in it is put into words at least once, anywhere in the "
            "reply. For a REQ, the words say what the work is. For a UR, the words say what it is about, or that it is "
            "the parent, overall or larger request the work belongs to. A status alone, such as 'UR-011 stays open' or "
            "'UR-011 is not finished yet', does not count as words for that number. Later repeats of a number already "
            "put into words are fine. Numbers that appear only inside a command, file name or path are exempt."
        )
    })
