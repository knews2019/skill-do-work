# Narration voices

Run `do-work-toolbox narrate --list-voices` to see the voice IDs and the active rotation. This reads the tested catalog and your preferences without making a recording.

Each standalone recording, report page and second opinion gets one random voice. Each active voice has an equal chance, so repeats are possible. The MP3, its matching speech file, the command result and the report player all identify the voice. For example, `bridge-opening-af_heart-narration.mp3` goes with `bridge-opening-af_heart-narration.speech.txt`. Publishing keeps the original voice.

## Default rotation

These were the clearest choices for everyday English reports at 2× in our listening test. Accent and tone are subjective.

| Voice | ID | English | Listening notes |
|---|---|---|---|
| Alloy | `af_alloy` | American | Even tone with distinct sentence endings |
| Heart | `af_heart` | American | Bright and conversational |
| Kore | `af_kore` | American | Lower, measured delivery |
| Sarah | `af_sarah` | American | Brisk with clear consonants |
| Echo | `am_echo` | American | Even, understated delivery |
| Michael | `am_michael` | American | Deliberate pace with clear emphasis |
| Onyx | `am_onyx` | American | Deep, softer voice with more space between phrases |
| Puck | `am_puck` | American | Lively and direct |
| Isabella | `bf_isabella` | British | Light tone with clear questions |
| Fable | `bm_fable` | British | Longer pauses between sentences |

### Keep favorites

Set `DO_WORK_NARRATION_VOICES` in the environment that launches the toolbox. For example, this gives Heart and Michael equal chances in the current shell.

```bash
export DO_WORK_NARRATION_VOICES=af_heart,am_michael
```

Use one ID to keep the same voice. Duplicates give no extra weight. An unlisted ID stops synthesis and reports the problem. Run `unset DO_WORK_NARRATION_VOICES` to restore the full rotation.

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

For the 28 English presets we compared direct 2× synthesis, a short leading pause and normal synthesis with the tempo doubled afterward. The last method preserved sentence openings best. On that test, local Whisper base.en returned the full 45 words for all ten selected voices after normalizing punctuation, case and written numbers. A second listening test included “thirteen” and “thirty.” A short test cannot guarantee accuracy on a new script. Check names and numbers when they matter.
