# 0011: Voice entry runs whisper on the laptop

Date: 2026-12-14 · Status: accepted

## Context

The owner wants to say a khata entry ("Ramesh 50 udhaar", "Sunita ko do sau UPI mila") and have the app fill it in. They speak Hinglish and Marathi, and they asked for the best recognition, with size not a concern. The PRD planned Windows speech recognition, but Windows has no Hindi or Marathi dictation offline, and its English models miss Indian names. A cloud speech API would put customer names on the network and fail when the shop is offline, which breaks local-first rule 2.

## Decision

- **Engine:** whisper.cpp (MIT), release b5907, `whisper-cli.exe` with its DLLs, run as a child process with a hidden window. The model is **large-v3-turbo, q8_0** (874 MB, MIT). It is the best multilingual whisper model that runs on a 4-thread laptop CPU, and it writes Indian names well when prompted. The model's SHA-256 is compiled into the app and checked before first use, so a swapped or damaged file is never run.
- **Where it lives:** a `voice` folder beside `StoreManager.exe` (or in the data folder). It is not embedded: the exe stays within its 25 MB budget, and shops that don't want voice entry don't carry 850 MB.
- **Capture:** the WebView2 records the microphone with an AudioWorklet at 16 kHz mono, at most 14 s, and hands the samples to Go in one binding call. The window gets the microphone without a prompt; camera, location and notifications are denied.
- **Understanding:** Go runs the engine in Hindi mode with a prompt of example entries and the 40 most recent customers' names, which keeps names in English letters and amounts in digits. `internal/voice` then reads the transcript, which may be Latin or Devanagari: it transliterates Devanagari, reads number words in English, Hindi and Marathi (including dedh and dhai), and spots udhaar or payment words and cash or UPI. The name is matched against the customers by sound.
- **Never saves by itself:** a sure match (score ≥ 0.8, ahead of the next by 0.1) opens that customer's amount step filled in and goes to the check. The person presses Enter as usual. Otherwise the heard name goes in the search box. A wrong word costs one look, never a wrong entry.
- **Speed:** the engine reads only as much audio as was spoken (`-ac`, at least 384 frames; below that it repeats itself) and uses flash attention (`-fa`). On the dev laptop (i5-6300U, 2 cores) one entry takes 12 to 17 s, almost all of it reading the audio. A current shop laptop with 4 or more cores should take about half that. Repeated sentences in the output are dropped.

## Consequences

- Voice entry works offline and nothing said leaves the laptop. Logs record only how long it took and whether a customer matched, never the words.
- It is slow on old laptops. The bar says "Understanding… This takes a few seconds", and typing is never blocked.
- Updating the engine means a new `voice` folder and a new checksum in `internal/voice`.
- If speed becomes a problem: keep the model loaded with `whisper-server.exe` on 127.0.0.1 (saves about 2 s of loading), or use a GPU build where the laptop has one.
