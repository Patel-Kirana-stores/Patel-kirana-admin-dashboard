# 0013: "Okay Khata" starts voice entry hands-free

Date: 2026-12-14 · Status: accepted (extends 0011, 0012)

## Context

The owner wants to start voice entry the way "OK Google" works, without pressing F3, and wants listening to end as soon as they stop talking. Whatever listens all day must not send shop conversations anywhere, must not cost per minute, and must stay light on a 2-core laptop.

## Decision

- **Windows' own offline recogniser.** System.Speech (Microsoft Speech Recognizer 8.0, en-US) ships with Windows 10. A hidden PowerShell process loads it with a grammar of just "okay khata" / "ok khata", listens on the default microphone, and prints `wake <confidence>`. Go (`voice.Wake`) treats 0.8 or above as a wake and emits the `voice:wake` event. The screen plays a short tone, then starts listening as if F3 were pressed. While listening, or with any dialog open, wakes are ignored.
- **Choosing the phrase.** It was tested with synthetic speech against wake phrases and ordinary shop sentences:
  - "Okay Khata" was recognised at 0.99 and matched no other sentence.
  - "Hello Khata" also matched "Okay Khata" (0.73).
  - "Hey Patel" fired on "Patel ji, hello" (0.85), so it was rejected.
- **Cost.** About 0.4 % CPU and 85 MB of memory on the shop laptop. Nothing leaves the laptop until the phrase is said.
- **Lifecycle.** The listener runs only while someone is signed in, voice entry can work, and the owner hasn't switched it off. The switch is in Settings > Voice, kept in this laptop's local storage, and on by default. Main's wait group owns the loop. A stopped listener restarts after 1 s, doubling to 1 min. The script checks every 3 s that the app is still running and stops by itself otherwise, so it never keeps the microphone after a crash.
- **Ending on a pause.** The pause that ends a clip is now 1.4 s, down from 1.8 s. A block counts as speech only when it is louder than a quarter of this speaker's own level. So when the microphone's automatic gain raises the room noise in the pause, the pause still counts. The "of 29 s" was dropped from the bar. 29 s stays only as a safety limit.

## Consequences

- Windows shows the microphone-in-use icon while the app is open with the wake phrase on.
- The en-US recogniser may miss the phrase in a strong accent or a loud shop. F3 and Speak always work. If misses are common, the threshold (0.8) is the first thing to tune.
- The log now records each clip's length (`clip_ms`, never its words), to tune the pause against real use.

## Addendum: Marathi at the counter (2026-12-14)

The owner's father says entries the Marathi way: "कांबळेचे 200 रुपये मांडा". The parser now handles:
- **Schwa dropping:** Devanagari is written in Latin letters with the "a" that isn't said dropped, so "सुरेशनी" is "sureshnii" and matches Suresh.
- **Name endings and polite plurals:** -चे/-चा/-ची/-ने/-नी/-ला/-कडून and polite plurals ("जाधवांचे", "मोरेंचे") are matched by name.
- **Marathi numbers:** 1–100, and hundreds said as one word (दोनशे, दीडशे, अडीचशे, साडेतीनशे, पावणेदोनशे).
- **Marathi words:** the verbs (मांडा/लिहा/घेतलं = udhaar; दिले/भरले/जमा/आले = payment), payment words (रोख, फोनपे), and filler words.
- **Speech-to-text prompt:** it now carries Marathi examples in English letters.

These were tested with written sentences only. How well the speech service writes down spoken Marathi still has to be tried at the counter.

## Addendum: "PKS" (2026-12-14)

At the counter, "Okay Khata" never fired. The listener was running, but the owner's accent scored below 0.8. The wake phrase is now **"PKS"**, the shop's initials said as letters:
- **Test voices:** recognised at 0.94–0.95; it never fired on the shop-talk clips.
- **Near-matches:** "PK, yes" (0.87–0.93) and "P K S T" sound the same and also fire. "Be kiss" scored 0.71.
- **Cut-off:** lowered to 0.75 for accents.
- **"Okay Khata":** stays in the grammar as an alternative.
- **Logging:** each wake is logged with its confidence only, never the words, so the cut-off can be tuned from real use.
