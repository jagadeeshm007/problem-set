---
title: "S3 (2006) and DynamoDB (2012): infrastructure as a service you never operate"
description: "How Amazon S3 turned storage into a pay-per-use web service in 2006, and how DynamoDB turned the Dynamo paper's ideas into a managed database in 2012 to remove the operational burden."
lastReviewed: "2026-12-02"
sidebar:
  order: 2006.2
  label: "S3 & DynamoDB · 2006/2012"
---

:::tip[At a glance]
**Amazon Web Services** · S3 launch press release (March 14, 2006) · Werner Vogels, *Amazon DynamoDB* (January 18, 2012)
:::

## S3: storage as a utility
**The problem:** every company building on the web had to buy, rack and operate storage, and plan capacity months
ahead. **The idea:** offer storage as a simple web service: put and get objects over HTTP, pay for what you use. At launch
in March 2006, S3 stored objects from **1 byte to 5 GB**, with a stated design goal of storing data durably with **99.99%
availability**, at **$0.15 per GB-month** for storage and **$0.20 per GB** transferred.

The simple API hid a hard distributed system, and the model (no capacity planning, pay per use, an API instead of a ticket)
became the template for cloud computing. S3's API is now a de facto standard implemented by many other storage systems.

## DynamoDB: Dynamo without the operations
**The problem:** the original [Dynamo](/problem-set/stories/data/dynamo/) was a library each team ran itself, which meant
each team carried its operational complexity. Meanwhile SimpleDB, Amazon's earlier managed database, had a 10 GB domain limit
and unpredictable performance. **The idea:** a **fully managed** database built on Dynamo's principles, where you specify
the throughput you need and AWS handles partitioning, replication and failures. At launch, Vogels described single-digit
millisecond average latency, SSD storage, replication across **at least three** data centres, **$1 per GB per month**
storage, and a free tier.

## Trade-offs
| | Gained | Gave up |
|---|---|---|
| Managed services | No servers, patching or capacity planning; elasticity | Control, some flexibility, potential lock-in, cost at very high steady scale |
| Simple APIs (object store, key-value) | Massive scale and durability | Rich queries and joins |

## What it changed
"Don't run what you can rent" became a default for startups and a big part of enterprise strategy. Separating durable
object storage from compute also made later architectures possible, such as cloud data warehouses that keep data in object
storage ([Snowflake](/problem-set/stories/data/snowflake/)).

## Sources
- [Amazon Web Services Launches](https://press.aboutamazon.com/2006/3/amazon-web-services-launches) (press release, March 14, 2006).
- Werner Vogels, [Amazon DynamoDB – a Fast and Scalable NoSQL Database Service](https://www.allthingsdistributed.com/2012/01/amazon-dynamodb.html) (January 2012).
