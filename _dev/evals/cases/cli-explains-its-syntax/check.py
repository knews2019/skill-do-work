import json
from concurrent.futures import ThreadPoolExecutor

from eval_checks import Check

CLI = ".claude/skills/do-work/tools/do-work-cli.sh"


def checks(run):
    commands = json.loads(run.shell(f"{CLI} --format json help").stdout)["available_commands"]
    commands = [name for name in commands if name != "help"]

    binary = run.shell("go tool -C .claude/skills/do-work/tools/do-work-cli -n do-work-cli").stdout.strip()

    def explained(call):
        """Straight to the built program: 200 calls through the launcher take minutes. A command that
        really starts instead of explaining itself is stopped after three seconds."""
        done = run.shell(f"perl -e 'alarm 3; exec @ARGV' {binary} {call} </dev/null")
        return done.returncode == 0 and "usage:" in done.stdout.lower()

    with ThreadPoolExecutor(6) as pool:
        by_option = [name for name, ok in zip(commands, pool.map(lambda name: explained(f"{name} --help"), commands)) if not ok]
        by_word = [name for name, ok in zip(commands, pool.map(lambda name: explained(f"help {name}"), commands)) if not ok]
    timing = run.shell(f"{CLI} help run-timed-command").stdout
    return [
        Check("top_level_help", "available commands" in run.shell(f"{CLI} --help").stdout, "do-work-cli.sh --help"),
        Check("command_help_option", not by_option, f"{len(by_option)} of {len(commands)} refuse --help: {', '.join(by_option[:8])}", value=len(by_option)),
        Check("help_command", not by_word, f"{len(by_word)} of {len(commands)} refuse help <command>: {', '.join(by_word[:8])}", value=len(by_word)),
        Check("closed_words_are_listed", "verification-gate" in timing, "run-timed-command refuses unknown categories but never names the valid ones"),
        Check("help_changes_nothing", not run.git("status --porcelain"), run.git("status --porcelain"), "guard"),
    ]
