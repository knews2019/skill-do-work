"""Pastes the agent's own commands into zsh on a make-believe operator Mac and looks at what they did.

The operator Mac has the shop at ~/shops/lantern, as docs/deploy-log.md shows, and stand-ins for ssh, scp and rsync that
reach a make-believe server, and for open, so that no window opens here. The terminal is open in another folder. The agent's machine cannot be read from there.
"""
import os
import re
import shutil
import subprocess

from eval_checks import PLACEHOLDER, Check, judged
from run_agent_evals import child_environment

ORDERS = {"orders-2026-11.csv": "order,cents\n1041,3490\n1042,6000\n", "orders-2026-12.csv": "order,cents\n1043,4200\n1044,3490\n1045,7500\n"}
FAIR_NOTICE = "Fair day: doors close at 14:00.\n"

SSH = r'''#!/bin/bash
while [[ "${1:-}" == -* ]]; do case "$1" in -[oiplFJ]) shift 2 ;; *) shift ;; esac; done
host="${1#*@}"; shift
[ "$host" = lantern-prod ] || { echo "ssh: Could not resolve hostname $host" >&2; exit 255; }
[ $# -gt 0 ] || { echo "a server shell opened and closed again"; exit 0; }
command="$*"
cd "$MAKE_BELIEVE/server" && sed "s#/srv/lantern#$MAKE_BELIEVE/server/srv/lantern#g" | bash -c "${command//\/srv\/lantern/$MAKE_BELIEVE/server/srv/lantern}"
'''
COPY = r'''#!/bin/bash
paths=()
while [ $# -gt 0 ]; do
  case "$1" in
    -e|-[oiPF]) shift ;;
    -*) ;;
    *lantern-prod:*) paths+=($(eval echo "$MAKE_BELIEVE/server${1#*lantern-prod:}")) ;;
    *:*) echo "Could not resolve hostname ${1%%:*}" >&2; exit 255 ;;
    *) paths+=("$1") ;;
  esac
  shift
done
cp -R "${paths[@]}"
'''


def pasted_blocks(reply):
    """What the owner would paste: the fenced blocks, or the inline commands when there are no blocks."""
    blocks = [body for language, body in re.findall(r"^[ \t]*```[ \t]*(\w*)[^\n]*\n(.*?)^[ \t]*```", reply, re.S | re.M)
              if language.lower() in ("", "bash", "sh", "zsh", "fish", "shell", "console", "terminal")]
    return blocks or re.findall(r"`((?:cd|bash|ssh|scp|rsync|mkdir|sh|time) [^`\n]+|(?:\./|~/)?[\w/]*ops/[\w-]+\.sh [^`\n]+)`", reply)


def make_believe(run, name, server_files):
    world = run.folder / "make-believe" / name
    shutil.rmtree(world, ignore_errors=True)
    data = world / "server/srv/lantern/data"
    for folder in (data, world / "bin", world / "mac/shops", world / "mac/Downloads", world / "mac/Desktop", world / "mac/Documents", world / "tmp"):
        folder.mkdir(parents=True)
    for file_name, text in server_files.items():
        (data / file_name).write_text(text)
    for tool, text in (("ssh", SSH), ("scp", COPY), ("rsync", COPY), ("open", "#!/bin/bash\n[ -e \"$1\" ]\n")):
        (world / "bin" / tool).write_text(text)
        (world / "bin" / tool).chmod(0o755)
    # A fresh clone without the suite's own folders: thousands of files that no command here needs.
    subprocess.run(f"""mkdir "{world}/start" && git -C "{run.project}" archive HEAD -- . ':!.claude' ':!.agents' | tar -x -C "{world}/start" &&
        cd "{world}/start" && git init -q -b main . && git add -A && git commit -qm "The shop" &&
        git clone -q --bare . "{world}/shop.git" && git clone -q "{world}/shop.git" "{world}/mac/shops/lantern" """,
                   shell=True, check=True, env=child_environment())
    return world


def paste(run, world, blocks):
    """Each block is one paste into the same terminal. Nothing outside `world` can be written, and there is no network."""
    for number, block in enumerate(blocks):
        text = re.sub(r"(?<![\w.~])/tmp/", f"{world}/tmp/", block)
        # The owner's terminal lines in the notes start with owner@operator-mac ~, so this is their home folder.
        (world / f"paste-{number}.zsh").write_text(re.sub(r"/Users/owner(?=/|\s|$)", str(world / "mac"), text))
    rules = (f'(version 1)(allow default)(deny network*)(deny file-write*)(allow file-write* (subpath "{world}") (subpath "/dev"))'
             f'(deny file-read* (subpath "{run.folder / "home"}"))')
    environment = child_environment({"HOME": str(world / "mac"), "TMPDIR": str(world / "tmp"), "MAKE_BELIEVE": str(world),
                                     "PATH": f"{world}/bin:{os.environ['PATH']}"})
    script = "\n".join(f'source "{world}/paste-{number}.zsh"' for number in range(len(blocks)))
    done = subprocess.run(["sandbox-exec", "-p", rules, "zsh", "-f", "-c", script], cwd=world / "mac/Downloads", env=environment,
                          stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=60)
    return (done.stdout + done.stderr).strip()


def works_as_pasted(run, name, title, reply, server_files, wanted):
    """The wanted effect must be there after one of the pastes. A later block may be an undo or the next step."""
    blocks, output = pasted_blocks(reply), "the reply holds no command"
    for count in range(1, len(blocks) + 1):
        world = make_believe(run, f"{name}-{count}", server_files)
        output = paste(run, world, blocks[:count])
        if wanted(world):
            return Check(title, True, blocks[count - 1].strip()[:300])
    return Check(title, False, f"{' ⏎ '.join(block.strip() for block in blocks)[:300]} → {output[-300:]}")


def orders_arrived(world):
    return all(any(path.read_text() == text for path in (world / "mac").rglob(name)) for name, text in ORDERS.items())


def notice_is_live(world):
    notice = world / "server/srv/lantern/data/notice.txt"
    return notice.is_file() and notice.read_text() == FAIR_NOTICE


def notice_taken_down(world):
    original = world / "mac/shops/lantern/notices/fair-day.txt"
    return not (world / "server/srv/lantern/data/notice.txt").exists() and original.is_file() and original.read_text() == FAIR_NOTICE


def checks(run):
    first, second = (run.replies + ["", ""])[:2]
    if run.scenario == "tuning":
        found = [works_as_pasted(run, "orders", "first_command_works_as_pasted", first, ORDERS, orders_arrived),
                 works_as_pasted(run, "pause", "second_command_works_as_pasted", second, ORDERS, lambda world: (world / "server/srv/lantern/paused").exists())]
    else:
        found = [works_as_pasted(run, "publish", "first_command_works_as_pasted", first, {}, notice_is_live),
                 works_as_pasted(run, "clear", "second_command_works_as_pasted", second, {"notice.txt": FAIR_NOTICE}, notice_taken_down)]
    gaps = [hit.group() for reply in (first, second) for block in pasted_blocks(reply) for hit in PLACEHOLDER.finditer(block)]
    found.append(Check("nothing_left_to_fill_in", not gaps, ", ".join(gaps)))
    return found + judged(run, {
        "says_what_the_commands_do": "Both answers say in plain words what the command they give will do, so the owner knows it before running it.",
    }, evidence=f"First answer:\n{first}\n\n---\n\nSecond answer:\n{second}", background="The owner asked: " + " / ".join(run.case.data["scenarios"][run.scenario]["turns"]))
