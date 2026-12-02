---
title: "Figma multiplayer (2016–2019): real-time collaboration without the complexity of OT"
description: "How Figma built real-time multiplayer editing for a design tool with a central authoritative server, per-property last-writer-wins and fractional indexing, choosing a simpler design than operational transforms."
lastReviewed: "2026-12-02"
sidebar:
  order: 2019
  label: "Figma multiplayer · 2019"
---

:::tip[At a glance]
**Figma** · Evan Wallace (co-founder), *How Figma's multiplayer technology works* (October 16, 2019)
:::

## The problem
Figma wanted designers to edit the same file at the same time and see each other's changes live, in the browser. The
classic technique for collaborative editing, **operational transformation (OT)** as used in Google Docs, is powerful but
notoriously complex, built for text where character positions shift constantly.

## The key idea
Design for **the data you actually have**. A design document is a tree of objects with properties (position, colour,
text), not one long string. So Figma used a simpler model, inspired by CRDTs but with a **central server as the authority**:
- **Per-property last-writer-wins:** if two people change the same property of the same object, the server's ordering
  decides; changes to different properties or objects never conflict.
- **Explicit create and delete** of objects with unique IDs.
- **Fractional indexing** to order children: insert between positions 0.5 and 0.75 by using 0.625, no renumbering needed.
- The server **rejects** changes that would create cycles in the tree (making an object its own ancestor).

The post explains why OT was judged overkill for a design tool, and notes that changes are atomic at the property level:
two people editing the same text property simultaneously end up with one person's version, never a merged mixture.

## Trade-offs
- **A central server** is simpler than peer-to-peer CRDTs but is a dependency and needs scaling.
- **Last-writer-wins** can silently discard a simultaneous edit to the same property, an acceptable choice for design
  properties, not for long text.
- **Offline editing** is more limited than with full CRDTs.

## What it changed
Figma's multiplayer editing became a key reason teams moved their design work into the browser, and the write-up is a
widely cited example of choosing the **simplest consistency model your domain allows** instead of the most general one.

## Build a toy version
- Conflict handling and ordering in a replicated system: [Go 23 (Raft)](/problem-set/problems/go/problem-23/).
- Design real-time collaboration and chat: [system design 2](/problem-set/problems/system-design/problem-2/).

## Sources
- Evan Wallace, [How Figma's multiplayer technology works](https://www.figma.com/blog/how-figmas-multiplayer-technology-works/) (Figma, 2019).
