# Writing in public: turn practice into proof

Senior hiring weighs **signal you can check**. A blog post that explains a hard thing clearly beats one more bullet on a
resume. Aim for **one post every 2 weeks**, 800–1500 words, each tied to something you built here.

## Topics with an angle only you have
1. *Rewriting JVM services in Go: what pprof actually showed us* (your production work + go 17)
2. *Idempotent Kafka → Parquet: the file naming trick that makes retries safe* (your pipeline + go 21, design 4)
3. *Building Raft in 300 lines, with a deterministic simulator* (go 23)
4. *An LSM tree from scratch: why your WAL needs a CRC and a length prefix* (go 22)
5. *Write skew is real: two doctors, one shift, and SERIALIZABLE* (go 24)
6. *Why your retries need full jitter: a simulation* (go 11, 25)
7. *PII masking for India: Aadhaar Verhoeff, PAN, UPI, and Indic scripts* (GenAI 1)
8. *KV cache math: how many users fit on one GPU* (GenAI 14)
9. *Your eval says +2%. Is it real? Paired bootstraps for LLM evals* (GenAI 16)
10. *MCP over HTTP with OAuth, explained by building the client* (GenAI 17)
11. *How a coding agent's permission rules really match (and how `git -C` slips through)* (claude 2)
12. *Hooks that keep an AI agent honest in my repo* (claude 3)
13. *AI-DLC vs plain Claude Code on the same feature: numbers* (claude 8)
14. *Building an LLM gateway in Go* (series, from the capstone)

## Template
```
Title: a specific claim or question ("Why X breaks at Y", "How Z works, by building it")
Hook (2–3 sentences): the problem and why the reader should care.
Context: the system and constraints (numbers!).
The core: explain the mechanism with one diagram and the smallest code that shows it.
What went wrong / what surprised me: the part only someone who built it knows.
Results: measurements, before/after.
Takeaways: 3 bullets a reader can apply tomorrow.
Links: repo, references.
```

## Rules
- Never publish employer/client names, internal numbers you don't own, or anything under NDA. Generalise the details.
- Every claim backed by a measurement, a link, or code. Prefer "in my test with N=…" over "always".
- Write the draft yourself, then use Claude as an editor ("find unclear sentences, check the technical claims,
  don't rewrite my voice"). Readers spot unedited AI prose fast, and it erases the signal you're after.
- Publish on a personal blog (Hugo/Astro on GitHub Pages) and cross-post to dev.to/Hashnode/LinkedIn with a canonical link.
- Share one post in a relevant community (r/golang, Gophers Slack, MLOps community) and answer the comments.

## Also counts as writing in public
Good GitHub READMEs and ADRs · a talk at a local meetup (Go Bangalore/Hyderabad, PyData) · a well-written issue or PR to an
open-source project you use (pgx, grpc-go, langgraph, an MCP SDK). One merged OSS PR is worth a lot of blog posts.
