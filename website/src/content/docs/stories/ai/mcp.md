---
title: "Model Context Protocol (Anthropic, 2024): a universal port for AI tools and data"
description: "Why Anthropic released MCP as an open standard in November 2024 to replace one-off integrations between AI applications and data sources, how clients and servers work, and how the protocol has evolved."
lastReviewed: "2026-12-02"
sidebar:
  order: 2024
  label: "Model Context Protocol · 2024"
---

:::tip[At a glance]
**Anthropic** · *Introducing the Model Context Protocol* (November 25, 2024) · created by David Soria Parra and Justin Spahr-Summers
:::

## The problem
AI assistants are only as useful as the context and actions they can reach: files, tickets, databases, internal tools.
Every pair of AI application and data source needed its **own custom integration**, an N × M problem that left most systems
disconnected.

## The key idea
An **open protocol**, like a universal port: data sources expose **MCP servers**, AI applications act as **MCP clients**,
and any client can use any server. Servers offer **tools** (actions), **resources** (data) and **prompts** (templates) over
JSON-RPC. At launch Anthropic released the specification and SDKs, local MCP server support in Claude Desktop, and an
open-source repository of pre-built servers including Google Drive, Slack, GitHub, Git, Postgres and Puppeteer.

```mermaid
flowchart LR
  subgraph Clients["AI applications (MCP clients)"]
    A1[Chat app]
    A2[IDE / coding agent]
  end
  subgraph Servers["MCP servers"]
    G["GitHub<br/>tools: create_issue, search_code"]
    PG["Postgres<br/>resources: schema, query results"]
    FS["Files / Drive"]
  end
  A1 -- JSON-RPC --> G & PG & FS
  A2 -- JSON-RPC --> G & PG & FS
```

## How it evolved
MCP grew quickly across AI tools and IDEs, and the protocol kept changing: remote servers over HTTP, **OAuth-based
authorization** for servers that need user credentials, and, in the **2026-07-28** revision, removal of the initial
handshake and session IDs in favour of per-request metadata and a discovery method. Expect it to keep changing; check the
current spec before building.

## Trade-offs
- **Security is the hard part:** tool results can carry prompt injection, tool descriptions can be poisoned, and servers run
  with real credentials. Least privilege and human approval for side effects matter.
- **A moving standard:** fast evolution means breaking changes and outdated tutorials.

## What it changed
MCP made "connect the assistant to your systems" a configuration task instead of a project, and gave AI-tool integration a
shared vocabulary across vendors.

## Build a toy version
- An MCP server from scratch for the 2026-07-28 spec: [GenAI 10](/problem-set/problems/genai/problem-10/).
- An MCP client over Streamable HTTP with OAuth 2.1 and PKCE: [GenAI 17](/problem-set/problems/genai/problem-17/).

## Sources
- Anthropic, [Introducing the Model Context Protocol](https://www.anthropic.com/news/model-context-protocol) (November 2024).
- [modelcontextprotocol.io](https://modelcontextprotocol.io/) — specification and SDKs.
