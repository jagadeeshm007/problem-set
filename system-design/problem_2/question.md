# Design 2 — Real-Time Chat & Notifications (WebSockets at Scale)

**Medium-Hard · 45 min** (then 15 min of follow-ups with Claude)

## Why
Stateful connections break every stateless-service habit: routing a message to the one pod holding a user's socket, presence, ordering, offline delivery. A favourite at product companies (WhatsApp/Slack-style).

## Prompt
Design 1:1 and group chat (groups up to 500) with delivery/read receipts, presence (online/last seen), push notifications when offline, and message history sync across a user's devices.

**Scale & constraints**: 20M DAU · 2M concurrent connections · 50 messages/user/day · p99 delivery < 300 ms when online · messages never lost once acknowledged

## Must address
- websocket
- connection / gateway
- presence / heartbeat
- sequence / ordering / order
- offline / push notification / fcm / apns
- kafka / pub/sub / pubsub / message queue
- fan-out / fanout
- idempotent / dedup / client message id / client_msg_id

## Follow-ups the interviewer will ask
1. How does a message reach the pod holding the recipient's socket?
2. Ordering: per-conversation sequence numbers. Who assigns them, and what about two devices sending at once?
3. A gateway pod with 50k connections dies. What happens to those users and in-flight messages?
4. Presence for a 500-member group: fan-out cost, and how do you cheapen it?
5. How would end-to-end encryption change your design?

## Hints
<details><summary>Hint 1</summary>

Session registry (user → gateway pod) in Redis with TTL refreshed by heartbeats.
</details>

<details><summary>Hint 2</summary>

Persist first (ack = durable), then deliver; clients sync by 'give me everything after seq N'.
</details>

<details><summary>Hint 3</summary>

Group fan-out on write for small groups; lazy presence (subscribe only when the chat is open).
</details>

## How to practise
1. Set a 45-minute timer. Write `src/DESIGN.md` (it starts as the template). Talk out loud as you write.
2. `make test P=2`: the structure lint (sections, numbers, a diagram, trade-offs, the topics above).
3. Ask Claude **"review design 2"** for the real grading, then **"mock interview design 2"** for the follow-ups.
