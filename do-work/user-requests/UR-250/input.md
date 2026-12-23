---
id: UR-250
title: 'Standalone narration at normal speed with a caller-chosen speed option'
created_at: 2026-12-23T13:17:00Z
requests: [REQ-875]
word_count: 261
---
## Summary

The quoted block in the input is feedback that the user pasted on 2026-12-23. `do-work-toolbox validate-feedback` triaged it into 11 findings. No finding carried a severity. The unquoted lines are the user's own follow-up message after the triage. They give a rule for how narration is made and the instruction to capture.

| Finding | Claim in short | Verdict |
|---|---|---|
| 1 | `narrate` made an MP3 that swallows words | Already done in release 0.353.0 (commit `fee084c6`). The recording came from an installed copy of 0.351.2. |
| 2 | Speed is fixed at 2× and the caller cannot choose | Accept |
| 3 | Investigate cut-off speech, run-together sentences and voice clarity. Compare 2× with 1×. | Accept. The investigation was done during the triage. |
| 4 | Make standalone narration clear by default | Discuss. The user answered "Change to 1×" on 2026-12-23, so it is captured. |
| 5 | Let the caller choose a faster speed | Accept |
| 6 | Keep it small, use the existing voice tool, add no services or dependencies | Accept |
| 7 | Tests for the default speed, a chosen speed and invalid values | Accept |
| 8 | Verify the audio is complete and playable. Include a sample for a person. | Accept |
| 9 | Update the skill instructions and help text | Accept |
| 10 | Keep report narration as it is unless it is included by name | Accept |
| 11 | Report what was verified and what still needs a listening check | Accept |

## Extracted Requests

| Request | Input it carries |
|---|---|
| REQ-875 (standalone narration at normal speed with a caller-chosen speed option) | Findings 2 to 11, and the user's rule that the voice is made at 1× and sped up afterwards |

## Batch Constraints

- One request carries every accepted finding. They all change one function, `renderNarration`, and the text that restates its speed. A split would put the tests and the instructions in a different release from the code they describe.
- Finding 1 needs no request. One step is left for the user: update the project `mon-server-activity`, which still runs 0.351.2.
- Report narration keeps its 2× output.
- No new service and no new dependency.
- Later input: on 2026-12-23, after this capture, the user changed the 1× rule. A faster recording starts from voice speed 1.25, three voices are left out of faster recordings, and reports are made the same way at 2×. The user's words and answers are in REQ-875 (standalone narration at normal speed with a caller-chosen speed option), sections Addendum and Answer Notes. The verbatim input below is the capture-time input only.

## Full Verbatim Input
> ```
> > The `do-work-toolbox narrate` action generated an MP3 that sounded like it was swallowing words. The current implementation sets the voice speed to 2× and does not let the caller choose a different speed.
> >
> > Investigate the sound quality before assuming that speed is the only cause. Check whether speech is being cut off, whether sentences run together, or whether the voice itself sounds unclear. Compare recordings at 2× and 1× using the same text.
> >
> > Make standalone narration clear and easy to understand by default. Allow the caller to choose a faster speed when wanted. Keep the solution small: use the existing local voice tool and avoid adding services or dependencies unless they are necessary.
> >
> > Add tests for the default speed, a caller-selected speed, and invalid speed values. Verify that the generated audio is complete and can be played. Include a short sample for a person to listen to, because automated checks alone cannot prove that the words are clear.
> >
> > Update the skill instructions and help text to explain the speed setting. Preserve existing behavior for report narration unless the investigation shows it has the same problem and the change is explicitly included. Report what you verified and what still needs a listening check.
> 
> when generating the narration it should be at 1x, then we can speed up the audio to 2x, generating directly at 2x is eating words, you can test it yourself, generate it and listen to it (you can use astra, gemini if you can not)
> 
> now first capture the requests
> ```
