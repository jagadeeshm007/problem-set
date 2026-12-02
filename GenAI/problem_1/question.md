# Problem 1 — PII Detection & Masking (India-first) for LLM Pipelines

**GenAI Day 1 · Medium-Hard · ~2h**

## Why this one is for you
Both your analytics assistant and your sales-call compliance project claim **PII masking**. Interviewers will ask:
*"How did you detect it? Regex only? How do you avoid masking order IDs? What about Aadhaar? How do you restore
the values in the model's answer?"* Regex alone produces false positives, and checksums (Verhoeff for Aadhaar, Luhn
for cards) are how production systems cut them down. Reversible pseudonymization is how you keep LLM answers useful.

## What you implement — `src/pii.py`
| Type | Rule |
|---|---|
| `EMAIL` | `local@domain.tld` (the domain has at least one dot) |
| `UPI` | `handle@psp` where the psp has **no dot** (e.g. `@okaxis`, `@ybl`) |
| `PHONE_IN` | 10 digits starting 6–9, optional `+91` / `+91-` / `0` prefix, optional single space/dash between the 5-digit halves |
| `AADHAAR` | 12 digits (optionally `4 4 4` with spaces), first digit 2–9, **Verhoeff valid** |
| `PAN` | `[A-Z]{3}[PCHFATBLJG][A-Z][0-9]{4}[A-Z]` (4th char = holder type) |
| `CARD` | 13–19 digits, optionally grouped with spaces/dashes, **Luhn valid** |
| `IPV4` | four octets 0–255, not part of a longer dotted/number sequence |

- A match must not be glued to other letters or digits (`order #9876543210123456789` contains no phone).
- Overlaps: longer span wins; equal length → `PRIORITY` order.
- `mask(text, "redact" | "partial")` and the `Pseudonymizer` round-trip (exact behavior in the docstrings and tests).

## Concepts
`re` (lookarounds `(?<![\w])`, named groups, `finditer`, verbose mode) · checksum algorithms (Verhoeff, Luhn) ·
span overlap resolution (sort + sweep) · rebuilding strings from spans (right to left) · `dataclass(frozen=True)` ·
reversible tokenization / vault

<details><summary>Hint — detection pipeline</summary>

1. Run one regex per type and collect candidate `Entity`s.
2. Validate the candidates (checksum, octet range).
3. Sort by `(start, -(end-start), PRIORITY.index(type))` and sweep, keeping an entity only if it doesn't overlap the last kept one.
</details>

<details><summary>Hint — Verhoeff</summary>

Three tables (`d` multiplication, `p` permutation, `inv`). Validation: `c = 0; for i, digit in enumerate(reversed(num)): c = d[c][p[i % 8][digit]]`; valid if `c == 0`.
The tables are on Wikipedia, so copy them carefully.
</details>

## Interview drill
1. Regex + checksum vs an NER model (spaCy, Presidio, GLiNER): trade-offs in recall, latency, and languages (you handled 10 Indian languages!).
2. Where in the pipeline do you mask: before embedding? Before logging? Before the LLM call? All of them?
3. How do you stop the model from *reconstructing* PII from context? (minimization, policy prompts, output scanning)
4. DPDP Act (India) / GDPR: what's the difference between pseudonymized and anonymized data?
5. How would you evaluate a PII detector? (labeled set, per-type precision/recall, a leakage test suite in CI)

## Stretch
- Names and addresses: add a small gazetteer or call Presidio, and compare.
- Make detection streaming-safe: PII split across two streamed chunks.
- Format-preserving encryption instead of placeholders.
