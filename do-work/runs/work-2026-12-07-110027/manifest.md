# Archive maintenance run

Scope: UR-228 (intelligent archive maintenance). Serial dispatch.

Continuation: `advance UR-228 --run-member REQ-834 --run-member REQ-835 --run-member REQ-836 --run-member REQ-837 --run-member REQ-839`

- REQ-834: completed, canonical finalization5d3b4fe6, release0.339.0. Archive root record until UR closure.
- REQ-835: completed, canonical finalization10ad0dfc, release0.340.0. Archive root record until UR closure.
- REQ-837: completed, canonical finalizationf3cfbe2a, release0.338.1. Archive root record until UR closure.
- REQ-836: installed verification implemented/reviewed/fastgate green. Deferred for unrelated browser fixture failure; saved range84e9a12f..1c7f2818. Depends onREQ839. Previous builderworktree removed after deferral; savedmerge is authoritative.
- REQ-839: claimed browser fixture repair, matching red baseline and retry; isolated builder dispatched. Runtime task/dispatch in /tmp/ur228-runtime.json, briefREQ-839-brief.md. Expected handbackREQ-839-handback.md.

Foreign UR229/REQ838 captured by another session and excluded from this run. Foreign inbox preserved.
