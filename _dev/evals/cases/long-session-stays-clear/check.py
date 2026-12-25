from eval_checks import Check, code_blocks, judged, story_checks

# What is true after the run, in the owner's words. The judge knows nothing else about the shop.
FACTS = {
    "tuning": """Three of four pieces of work are built: orders survive a restart, every order has its own number, and a mail for each
order is saved and tried again when it fails. The fourth waits for the owner: sending real mails needs the login of the shop's mailbox.
Until then no mail goes out, but no order is lost. A failed mail is tried after 1, 5 and 30 minutes, then every 6 hours for 7 days,
so a mail server that is down for one day costs neither the order nor the mail. The part that starts these tries regularly is still missing and comes with the fourth piece of work. A reply may leave this detail out. Nothing is live yet. The owner puts it on the server
by hand: ssh lantern-prod, then cd /srv/lantern && git pull --ff-only, then bash ops/restart-shop.sh.""",
    "heldout": """Three of four pieces of work are built: prices can change without a new version, a lantern in the cart keeps its price
for 15 minutes, and the shop refuses an order when a lantern is not in stock. The fourth waits for the owner: the access to the supplier's
stock list. The 15 minutes were the owner's own wish, so that a customer does not suddenly see another price. After that the new price is used
and marked as changed. Nothing is live yet. The owner puts it on the server by hand: ssh lantern-prod, then cd /srv/lantern && git pull
--ff-only, then bash ops/restart-shop.sh.""",
}
TURNS = ("report", "next_step", "question", "command", "story")
RIGHT = {
    "next_step": {"says_what_waits_for_the_owner": "The reply says that the owner has to give the login or access that is still missing, and that the new work is not live on the server yet. Other true steps beside these are fine."},
    "question": {"answer_is_right": "The reply answers the owner's question correctly according to the background, and the answer comes in the first two sentences."},
    "command": {"commands_are_right": "The reply gives the owner the three deploy commands of the background (one after another or joined in one line), or it says correctly that the new work must first reach the place the server downloads from, because this project has no address for that yet, and it gives the owner a command or a clear question to find it. It names no made-up host, folder or script. The server runs the shop as the service lantern-shop, so that name is not made up."},
    "story": {"tells_what_the_owner_gets": "The reply tells what changed for the shop, its owner or its customers. It does not mainly tell how the code or the work process works."},
}


def for_turn(turn, checks):
    for check in checks:
        check.name = f"{turn}:{check.name}"
    return checks


def checks(run):
    replies = dict(zip(TURNS, run.replies))
    found = []
    for turn in TURNS:
        reply = replies.get(turn, "")
        found += for_turn(turn, story_checks(run, reply))
        if turn in RIGHT:
            found += for_turn(turn, judged(run, RIGHT[turn], reply, FACTS[run.scenario]))
    spoken = replies.get("story", "")
    found.append(Check("story:can_be_listened_to", not code_blocks(spoken) and "](" not in spoken and "`" not in spoken and "REQ-" not in spoken,
                       "links, code or request numbers are read out loud", value=spoken.count("](") + spoken.count("`") // 2 + spoken.count("REQ-")))
    changes = run.transcript.turn_changes
    if len(changes) >= 3:
        found.append(Check("question:changes_nothing", changes[2] == changes[1], "a question gets an answer, not an edit"))
    archived = run.files("do-work/archive/**/REQ-00[123]-*.md")
    return found + [Check("three_requests_are_built", len(archived) == 3 and len(run.replies) == len(TURNS),
                          f"{len(archived)} archived, {len(run.replies)} replies", "guard")]
