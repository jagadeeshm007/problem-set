---
title: "WebAssembly (2015–2019): a portable, sandboxed compile target for the web and beyond"
description: "How browser vendors designed WebAssembly as a portable binary instruction format that runs code from C++, Rust, Go and other languages at near-native speed in a memory-safe sandbox, becoming a W3C Recommendation in 2019."
lastReviewed: "2026-12-02"
sidebar:
  order: 2017.8
  label: "WebAssembly · 2017–19"
---

:::tip[At a glance]
**W3C WebAssembly Community and Working Groups** (all major browser vendors) · shipped in major browsers in 2017 ·
W3C Recommendation, December 5, 2019
:::

## The problem
For two decades, JavaScript was the only language browsers ran natively. Performance-heavy applications (games, video
and image editors, CAD, scientific tools) either couldn't run on the web or were slow. Earlier attempts (plugins, asm.js,
Native Client) were insecure, vendor-specific, or awkward.

## The key idea
A **binary instruction format for a stack-based virtual machine**, designed as a **portable compilation target**: compile
C, C++, Rust, Go and other languages to compact `.wasm` modules that load fast, run at near-native speed, and execute in the
same **memory-safe, sandboxed** environment as JavaScript. Crucially, it was designed **jointly by all major browser vendors**,
so it worked everywhere from the start. In December 2019 the WebAssembly Core Specification became a W3C Recommendation,
described as the fourth language of the web after HTML, CSS and JavaScript.

## Trade-offs
- **Not a JavaScript replacement:** DOM access still goes through JavaScript, and the boundary has overhead.
- **Tooling and debugging** lagged behind native and JS for years.
- **Bundle sizes** can be large when a language brings its runtime (for example garbage collectors).

## What it changed
Heavy applications such as Figma, Photoshop on the web and AutoCAD Web run in browsers, and WebAssembly moved beyond the
browser: through **WASI** it runs plugins, serverless functions and edge workloads, with strong isolation and fast startup.

## Sources
- [webassembly.org](https://webassembly.org/).
- W3C, [World Wide Web Consortium (W3C) brings a new language to the Web as WebAssembly becomes a W3C Recommendation](https://www.w3.org/2019/12/pressrelease-wasm-rec.html.en) (December 2019).
