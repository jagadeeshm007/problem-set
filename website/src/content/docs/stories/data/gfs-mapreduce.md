---
title: "GFS and MapReduce (Google, 2003–2004): computing on thousands of cheap machines"
description: "How Google stored and processed web-scale data on unreliable commodity hardware with the Google File System and MapReduce, and why the ideas spread through Hadoop to the whole industry."
lastReviewed: "2026-12-02"
sidebar:
  order: 2003
  label: "GFS + MapReduce · 2003–04"
---

:::tip[At a glance]
**Google** · *The Google File System* (SOSP 2003, Ghemawat, Gobioff, Leung) · *MapReduce: Simplified Data Processing on
Large Clusters* (OSDI 2004, Dean & Ghemawat)
:::

## The problem
Indexing the web meant storing and repeatedly processing data far larger than any single machine could hold. Big,
reliable servers were expensive. Google instead ran on large numbers of **commodity machines**, where something is
always broken: disks die, machines reboot, networks partition. Every team writing a large data job also had to rewrite
the same hard parts: splitting the input, scheduling work, retrying failed machines, moving data between them.

## The key ideas
**GFS** re-examined traditional file-system assumptions for this workload: huge files, mostly appended to and read
sequentially, and failures as the normal case. Files are split into large chunks replicated across machines, with a
single master holding metadata. The paper reports clusters with **hundreds of terabytes across thousands of disks on
over a thousand machines**, used by hundreds of clients.

**MapReduce** gave programmers two functions to write, `map` and `reduce`, and made the runtime handle everything else:
partitioning the input, scheduling tasks near the data, handling machine failures by re-running tasks, and shuffling
intermediate data between machines. By 2004, the paper says, **upwards of one thousand MapReduce jobs ran on Google's
clusters every day**, processing many terabytes on thousands of machines.

```text
input splits ─▶ map(k, v) → [(k2, v2)…] ─▶ shuffle: group by k2 ─▶ reduce(k2, [v2…]) → output
   (on the machines holding the data)       (network)                (parallel per key range)
```

## Trade-offs they accepted
- **Throughput over latency:** batch jobs took minutes to hours; nothing interactive.
- **A single GFS master:** simple to reason about, a scaling and availability bottleneck they had to work around.
- **A restricted programming model:** not everything fits map → reduce; multi-step pipelines became chains of jobs
  writing intermediate results to disk.
- **Re-execution as fault tolerance:** works because map and reduce functions are deterministic and side-effect free.

## What it changed
The papers inspired **Hadoop** (HDFS + Hadoop MapReduce), which put the same model in the hands of every company and
started the "big data" era. The limitations of chaining batch jobs led to the next generation: Spark (in-memory
dataflow), Flink and Beam (streaming), and cloud data warehouses that separate storage from compute. The deeper
lessons stayed: **design for failure as the normal case**, and **move computation to the data**.

## Build a toy version
- A worker pool with retries and ordered results: [Go 4](/problem-set/problems/go/problem-4/), [Go 11](/problem-set/problems/go/problem-11/).
- Idempotent, deterministic processing of a log: [Go 21](/problem-set/problems/go/problem-21/).

## Sources
- [The Google File System](https://research.google/pubs/the-google-file-system/) (SOSP 2003).
- [MapReduce: Simplified Data Processing on Large Clusters](https://research.google/pubs/mapreduce-simplified-data-processing-on-large-clusters/) (OSDI 2004).
