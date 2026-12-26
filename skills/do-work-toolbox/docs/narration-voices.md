# Narration voices

Run `do-work-toolbox narrate --list-voices` to see the voice IDs, the rotation for 1× recordings and the rotation for faster recordings. This reads the tested catalog and your preferences without making a recording.

Each standalone recording, report page and second opinion gets one random voice. Each active voice has an equal chance, so repeats are possible. A 1× recording picks from all ten voices below. A [faster recording](#faster-recordings) picks from seven of them, and every report is a faster recording. The MP3, its matching speech file, the command result and the report player all identify the voice. For example, `bridge-opening-af_heart-narration.mp3` goes with `bridge-opening-af_heart-narration.speech.txt`. Publishing keeps the original voice.

## Default rotation

These were the clearest choices for everyday English reports in our listening tests. Accent and tone are subjective.

| Voice | ID | English | Listening notes | Faster than 1× |
|---|---|---|---|---|
| Alloy | `af_alloy` | American | Even tone with distinct sentence endings | Yes |
| Heart | `af_heart` | American | Bright and conversational | Yes |
| Kore | `af_kore` | American | Lower, measured delivery. Loses first words when it speaks faster | No, 1× only |
| Sarah | `af_sarah` | American | Brisk with clear consonants. Loses first words when it speaks faster | No, 1× only |
| Echo | `am_echo` | American | Even, understated delivery | Yes |
| Michael | `am_michael` | American | Deliberate pace with clear emphasis | Yes |
| Onyx | `am_onyx` | American | Deep, softer voice with more space between phrases | Yes |
| Puck | `am_puck` | American | Lively and direct. Loses first words when it speaks faster | No, 1× only |
| Isabella | `bf_isabella` | British | Light tone with clear questions | Yes |
| Fable | `bm_fable` | British | Longer pauses between sentences | Yes |

### Faster recordings

The voice rotation follows the speed you receive. With the [shared Kokoro installation](ai-report-guide.md#set-up-local-speech-generation), which one command installs, the 2× standalone default and all other speeds above 1× use the faster rotation. With another wrapper, the same request produces a 1× recording and uses the full 1× rotation, subject to your favorites. Reports, revisions, gallery candidates and second opinions require 2× and skip audio on other wrappers.

At voice speed 1.25, Kore, Puck and Sarah lost 10 to 14 of 40 sentence openings as judged by speech recognition models. The other seven voices lost 0 to 2. Kore, Puck and Sarah therefore narrate 1× recordings only. Recordings they made earlier stay valid, and publishing keeps their voice.

### Keep favorites

Set `DO_WORK_NARRATION_VOICES` in the environment that launches the toolbox. For example, this gives Heart and Michael equal chances in the current shell.

```bash
export DO_WORK_NARRATION_VOICES=af_heart,am_michael
```

Use one ID to keep the same voice. Duplicates give no extra weight. An unlisted ID stops synthesis and reports the problem. Run `unset DO_WORK_NARRATION_VOICES` to restore the full rotation.

A list that holds only Kore, Puck or Sarah works at 1×, including when another wrapper falls back to 1×. On the shared installation, a faster request then stops and names the voices it can use. A report is delivered without audio and shows the same reason. No voice outside your list is used.

Run `do-work-toolbox narrate --list-voices` to see the other available and model-only voices.

## How the rotation was chosen

We listened to the same English passage across all 54 voice files, then compared three synthesis methods for the 28 English presets. Normal synthesis with the tempo doubled preserved sentence openings best, and ten voices were selected for clarity. Speech recognition and a short test cannot guarantee accuracy on a new script; check names and numbers when they matter.
