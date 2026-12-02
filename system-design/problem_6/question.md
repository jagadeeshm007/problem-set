# Design 6 — Payment Ledger & Wallet (UPI-scale)

**Hard · 45 min** (then 15 min of follow-ups with Claude)

## Why
Correctness-first design: double-entry, idempotency, exactly-once effects over at-least-once infrastructure, reconciliation. Fintech in India asks this constantly.

## Prompt
Design a wallet + ledger: users top up via UPI, pay merchants, get refunds; balances must never go negative or drift; every rupee auditable; daily reconciliation with the bank/NPCI files.

**Scale & constraints**: 20k payments/s peak (festival sale) · 200M wallets · zero tolerance for double-spend · RPO 0 for committed transactions · audit retention 10 years

## Must address
- double-entry / double entry
- idempot
- paise / integer / decimal
- reconcil
- transaction / acid
- outbox / saga
- audit / immutable / append-only
- hot / contention

## Follow-ups the interviewer will ask
1. Model a payment, a refund and a failed UPI callback as ledger entries.
2. The bank callback arrives twice, then late, then never. Walk through each.
3. A merchant wallet receives 5k credits/s: row-lock contention. Options?
4. How do you update the ledger and publish an event atomically?
5. How do you find and fix a ₹1 discrepancy found in reconciliation?

## Hints
<details><summary>Hint 1</summary>

Balance = SUM(entries) materialized with optimistic/row locking; entries are append-only.
</details>

<details><summary>Hint 2</summary>

Idempotency key → stored result, with the same unique constraint as the write.
</details>

<details><summary>Hint 3</summary>

Hot accounts: sub-accounts (shards) summed for reads, or batched credits.
</details>

## How to practise
1. Set a 45-minute timer. Write `src/DESIGN.md` (it starts as the template). Talk out loud as you write.
2. `make test P=6`: the structure lint (sections, numbers, a diagram, trade-offs, the topics above).
3. Ask Claude **"review design 6"** for the real grading, then **"mock interview design 6"** for the follow-ups.
