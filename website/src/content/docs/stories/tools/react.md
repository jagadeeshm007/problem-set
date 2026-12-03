---
title: "React (Facebook, 2013): UI as a function of state"
description: "How React replaced templates and manual DOM updates with declarative components that re-render on every change, made efficient by reconciliation, and changed how web interfaces are built."
lastReviewed: "2026-12-02"
sidebar:
  order: 2013.5
  label: "React · 2013"
---

:::tip[At a glance]
**Facebook** · open-sourced in 2013 · Pete Hunt, *Why did we build React?* (React blog, June 5, 2013)
:::

## The problem
In large interactive apps, keeping the screen in sync with changing data was the main source of bugs. Template systems
and two-way data binding updated parts of the page in response to many events, and as apps grew, it became hard to know
which code changed what. Facebook's own UIs (comments, chat, ads tools) hit these limits.

## The key idea
**Describe what the UI should look like for the current state, and re-render on every change.** Components are functions
of their inputs that return a lightweight description of the UI. When state changes, React renders the new description,
**diffs** it against the previous one (reconciliation), and applies the minimal set of real DOM changes. Pete Hunt's post
reported re-rendering taking **around 1 ms for TodoMVC**, and described Instagram's web app as a single-page app built
entirely with React.

```mermaid
flowchart LR
  S[State changes] --> R["render(state)"] --> V[New UI description]
  V --> DF{{Diff with previous}}
  DF --> DOM[Minimal DOM updates]
```

Components compose and keep their own markup, logic and (with JSX) structure together, instead of splitting them across
templates and controllers.

## Trade-offs
- **Re-rendering by default** means you have to manage performance (memoisation, stable references, selectors), today
  helped by the React Compiler.
- **A library, not a framework:** routing, data fetching and state management come from the ecosystem, which brings both
  choice and fatigue.
- JSX and "HTML in JavaScript" were controversial at launch.

## What it changed
Declarative, component-based UI became the norm across the web and beyond (React Native, and in spirit SwiftUI, Jetpack
Compose and Flutter). Ideas like one-way data flow and treating server data separately from UI state shaped the modern
frontend stack.

## Build a toy version
- Re-render discipline with store selectors: [React 2](/problem-set/problems/react/problem-2/).
- Virtualised lists, the same "render only what's needed" thinking: [React 7](/problem-set/problems/react/problem-7/).

## Sources
- Pete Hunt, [Why did we build React?](https://legacy.reactjs.org/blog/2013/06/05/why-react.html) (June 2013).
