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

The voice rotation follows the speed you receive. With the [shared Kokoro installation](ai-report-guide.md#set-up-local-speech-generation), the 2× standalone default and all other speeds above 1× use the faster rotation. With another wrapper, the same request produces a 1× recording and uses the full 1× rotation, subject to your favorites. Reports, revisions, gallery candidates and second opinions require 2× and skip audio on other wrappers.

At voice speed 1.25, Kore, Puck and Sarah lost 10 to 14 of 40 sentence openings in [our test](#how-the-rotation-was-chosen). The other seven voices lost 0 to 2. Kore, Puck and Sarah therefore narrate 1× recordings only. Recordings they made earlier stay valid, and publishing keeps their voice.

### Keep favorites

Set `DO_WORK_NARRATION_VOICES` in the environment that launches the toolbox. For example, this gives Heart and Michael equal chances in the current shell.

```bash
export DO_WORK_NARRATION_VOICES=af_heart,am_michael
```

Use one ID to keep the same voice. Duplicates give no extra weight. An unlisted ID stops synthesis and reports the problem. Run `unset DO_WORK_NARRATION_VOICES` to restore the full rotation.

A list that holds only Kore, Puck or Sarah works at 1×, including when another wrapper falls back to 1×. On the shared installation, a faster request then stops and names the voices it can use. A report is delivered without audio and shows the same reason. No voice outside your list is used.

## Other available English voices

The tested `kokoro-js` renderer can also speak with these voices. They are outside the initial rotation. Some were very fast or more expressive. Nicole whispers. Several clear alternatives were left out to keep the rotation focused.

| English | Voice IDs |
|---|---|
| American | `af_aoede`, `af_bella`, `af_jessica`, `af_nicole`, `af_nova`, `af_river`, `af_sky`, `am_adam`, `am_eric`, `am_fenrir`, `am_liam`, `am_santa` |
| British | `bf_alice`, `bf_emma`, `bf_lily`, `bm_daniel`, `bm_george`, `bm_lewis` |

## Other voice files in the model

The [Kokoro voice catalog](https://huggingface.co/hexgrad/Kokoro-82M/blob/main/VOICES.md) also contains the following files. The installed English wrapper does not offer these IDs. Its four Hindi files have no separate Indian English setting.

| Language | Voice IDs |
|---|---|
| Hindi | `hf_alpha`, `hf_beta`, `hm_omega`, `hm_psi` |
| French | `ff_siwis` |
| Italian | `if_sara`, `im_nicola` |
| Japanese | `jf_alpha`, `jf_gongitsune`, `jf_nezumi`, `jf_tebukuro`, `jm_kumo` |
| Mandarin Chinese | `zf_xiaobei`, `zf_xiaoni`, `zf_xiaoxiao`, `zf_xiaoyi`, `zm_yunjian`, `zm_yunxi`, `zm_yunxia`, `zm_yunyang` |
| Brazilian Portuguese | `pf_dora`, `pm_alex`, `pm_santa` |
| Spanish | `ef_dora`, `em_alex`, `em_santa` |

## How the rotation was chosen

We listened to the same English passage across all 54 voice files in Kokoro 82M v1.0. For the 26 files outside the English wrapper, we used English pronunciation with each file to hear how it handled English. This test says nothing about quality in the original language.

For the 28 English presets we compared direct 2× synthesis, a short leading pause and normal synthesis with the tempo doubled afterward. The last method preserved sentence openings best. On that test, local Whisper base.en returned the full 45 words for all ten selected voices after normalizing punctuation, case and written numbers. A second listening test included “thirteen” and “thirty.”

On 2026-12-23 we tested how to make a faster recording. One script of 20 sentences and 196 words was recorded at several voice speeds, and the tempo was then raised until each file was 2× in total. Two local Whisper models, small.en and tiny.en, judged each file. Nine of the ten voices were judged completely, which gives 360 judged sentence openings for each method. A voice asked for 2× directly, with no tempo step, lost 341 of them. Voice speed 1.25 with a smaller tempo step lost 65, and voice speed 1 with the tempo doubled lost 6. The measurements favored voice speed 1. The maintainer initially chose voice speed 1.25. After listening to a clip recorded at 1× and sped up in FFmpeg, the maintainer chose that method for standalone 2× narration. Before any tempo step, Kore, Puck and Sarah lost 14, 13 and 10 of their 40 openings at that voice speed, so faster recordings leave them out.

Speech recognition is not a listener, and a short test cannot guarantee accuracy on a new script. Check names and numbers when they matter.
