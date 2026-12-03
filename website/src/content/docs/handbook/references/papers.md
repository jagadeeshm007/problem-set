---
title: "Papers every backend and AI engineer should read"
description: "A reading list of foundational systems and AI papers — from Lamport clocks, GFS, MapReduce, Dynamo and Raft to the Transformer, RAG, LoRA, FlashAttention and PagedAttention — with links and why each matters."
lastReviewed: "2026-12-03"
sidebar:
  order: 2
  label: "Papers"
---

Papers are where the ideas come from, explained by the people who had them. Most are readable in an afternoon. Many have
a matching [innovation story](/problem-set/stories/) here with the context.

## Distributed systems and data
| Paper | Why read it |
|---|---|
| Lamport, *Time, Clocks, and the Ordering of Events in a Distributed System* (1978) | Logical time and "happened-before" |
| Ghemawat et al., [*The Google File System*](https://research.google/pubs/the-google-file-system/) (2003) | Designing for failure on commodity hardware |
| Dean & Ghemawat, [*MapReduce*](https://research.google/pubs/mapreduce-simplified-data-processing-on-large-clusters/) (2004) | Hiding distribution behind a simple programming model |
| Chang et al., [*Bigtable*](https://research.google/pubs/bigtable-a-distributed-storage-system-for-structured-data/) (2006) | Sorted maps at scale; the LSM tree in practice |
| Burrows, [*The Chubby lock service*](https://research.google/pubs/the-chubby-lock-service-for-loosely-coupled-distributed-systems/) (2006) | Consensus as a service |
| DeCandia et al., [*Dynamo*](https://www.allthingsdistributed.com/2007/10/amazons_dynamo.html) (2007) | Availability-first design: consistent hashing, quorums, vector clocks |
| Kreps, Narkhede, Rao, *Kafka* (2011) and Kreps, *The Log* (2013) | The log as the backbone of data systems |
| Corbett et al., [*Spanner*](https://research.google/pubs/spanner-googles-globally-distributed-database-2/) (2012) | Global transactions with bounded clock uncertainty |
| Nishtala et al., [*Scaling Memcache at Facebook*](https://www.usenix.org/conference/nsdi13/technical-sessions/presentation/nishtala) (2013) | Caching lessons at extreme scale |
| Ongaro & Ousterhout, [*Raft*](https://raft.github.io/) (2014) | Consensus you can understand and implement |
| Verma et al., [*Borg*](https://research.google/pubs/large-scale-cluster-management-at-google-with-borg/) (2015) | Cluster management that led to Kubernetes |
| Dean & Barroso, *The Tail at Scale* (CACM 2013) | Why p99 latency dominates at scale, and hedged requests |

## AI and machine learning
| Paper | Why read it |
|---|---|
| Mikolov et al., [*word2vec*](https://arxiv.org/abs/1301.3781) (2013) | Embeddings |
| Vaswani et al., [*Attention Is All You Need*](https://arxiv.org/abs/1706.03762) (2017) | The Transformer |
| Kaplan et al., [*Scaling Laws for Neural Language Models*](https://arxiv.org/abs/2001.08361) (2020) | Why scale became the strategy |
| Brown et al., [*Language Models are Few-Shot Learners*](https://arxiv.org/abs/2005.14165) (2020) | GPT-3 and in-context learning |
| Lewis et al., [*Retrieval-Augmented Generation*](https://arxiv.org/abs/2005.11401) (2020) | RAG |
| Hu et al., [*LoRA*](https://arxiv.org/abs/2106.09685) (2021) | Parameter-efficient fine-tuning |
| Ouyang et al., [*InstructGPT*](https://arxiv.org/abs/2203.02155) (2022) | RLHF and instruction following |
| Dao et al., [*FlashAttention*](https://arxiv.org/abs/2205.14135) (2022) | IO-aware kernels; memory traffic matters |
| Kwon et al., [*PagedAttention / vLLM*](https://arxiv.org/abs/2309.06180) (2023) | LLM serving memory management |

## How to read a paper
1. Read the abstract, introduction and conclusion first. Decide if the rest is worth it.
2. Look at the figures and the evaluation: what exactly did they measure?
3. Then read the design, writing down the **problem**, the **key idea** and the **trade-offs**.
4. Explain it in five sentences to someone else, or write it up. That's when you know you understood it.
