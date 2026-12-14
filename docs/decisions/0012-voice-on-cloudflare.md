# 0012: Voice entry uses Cloudflare Workers AI, with the laptop as backup

Date: 2026-12-14 · Status: accepted (extends 0011)

## Context

On the shop laptop (i5-6300U, 2 cores) the laptop model from ADR 0011 took 13 s per clip, and 48 s the first time. The owner asked for voice to be "super fast". They also want to say several entries in one go, to say whole sentences ("Ramesh took 330 udhaar"), and to be asked when a name is unclear, never to have a customer added or picked for them.

## Decision

- **Cloudflare first.** Go sends the clip, as a base64 WAV, to Workers AI (`@cf/openai/whisper-large-v3-turbo`, the same model as 0011), in Hindi mode with the same prompt. The call is `POST https://api.cloudflare.com/client/v4/accounts/{id}/ai/run/@cf/openai/whisper-large-v3-turbo` with a Bearer token, `vad_filter` on, and a 25 s timeout. A failure is not retried; the laptop model answers instead when the voice folder is installed. Cost: 46.63 neurons per audio minute. The free 10,000 neurons a day cover about 214 audio minutes, roughly 2,500 spoken entries. Above that it is $0.011 per 1,000 neurons, about 5 paise a minute.
- **The key.** The owner pastes the account ID and a Workers AI API token in Settings > Voice. Go checks them with one second of silence before saving them, as JSON, in Windows Credential Manager (`voice cloudflare`). The token is never logged, never sent back to the screen, and never stored in SQLite.
- **Several entries per clip** (up to 30 s and 20 entries). `voice.ParseAll` splits a transcript into entries:
  - A new entry starts after an amount: at a new name, a second amount, or a different kind or method.
  - Filler words are skipped ("has", "rupees", "saman").
  - "took", "liya" and "ghetla" mean udhaar; "gave", "paid" and "returned" mean a payment.
  - An entry without a name ("…and paid 100") belongs to the previous person.
- **Names anywhere.** A customer's name is matched against any stretch of the heard words, with 0.15 taken off for each word left over. "Sunita bhabhi" still finds Sunita Sharma.
- **Always asked, never guessed.** Go returns, for each entry, the sure customer or up to 3 likely ones.
  - One entry with a sure customer, an amount and a kind opens that customer's check step, as in 0011.
  - Anything else opens the **check list**. Each row shows the customer, or "Which Ramesh?" (keys 1–3), or "No customer called Mohan" with **Add Mohan as a new customer** and **Find the customer**. Rows have the amount, Udhaar / Payment, and Cash / UPI. **Save all** has Go check every row first. Warnings need a second press. A row that fails stays, with its error.
- **Progress.** The bar counts seconds while listening and shows a progress bar while understanding. The bar expects 3 s on Cloudflare, or 8 s plus 0.8 s per second of speech on the laptop.

## Consequences

- AGENTS.md §4 rule 4 had the sync worker as the only code that talks to the network. Voice entry is a second, opt-in exception. It is a user action that waits on the network, and it has an offline fallback.
- The audio and the names said go to Cloudflare. The owner accepted this for speed.
- Tested against a fake Cloudflare server built from the documented request and response shapes. The real service is checked when the owner connects (the silence test).
