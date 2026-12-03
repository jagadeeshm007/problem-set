---
title: "Public incident case studies: what broke, why, and what changed"
description: "Seven well-documented public incidents — Knight Capital 2012, GitLab 2017, Cloudflare 2019 and 2025, Facebook 2021, CrowdStrike 2024, AWS us-east-1 2025 — summarised from official postmortems with the lessons each teaches."
lastReviewed: "2026-12-03"
sidebar:
  order: 7
  label: "Incident case studies"
---

These summaries come from the companies' own postmortems or official findings (linked). Read the originals: they are some
of the best free engineering education available.

## Knight Capital, August 1, 2012 — dead code and a partial deploy
**What happened:** Knight deployed new order-routing code for a NYSE programme to its SMARS router. According to the SEC's
findings, a technician didn't copy the new code to **one of eight servers**, and no second person reviewed the deployment.
The new code **repurposed a flag** that had once activated an old, unused feature ("Power Peg"). On the eighth server, the
flag woke the old code, which kept sending child orders because a counting function it relied on had been moved years
earlier and it was never retested. **Impact:** for 212 incoming orders, the system sent millions of orders, producing over
4 million executions in 154 stocks in about **45 minutes**; Knight lost about **$460 million**. Warning emails ("Power Peg
disabled") had been sent before market open but weren't designed as alerts.
**Lessons:** delete dead code; never reuse flags; automate and verify deployments to every server; have kill switches and
risk limits; make warnings actionable.

## GitLab.com, January 31, 2017 — the backups that weren't
**What happened:** during a load spike with replication lag, an engineer meant to wipe the **secondary** database's data
directory and ran the command on the **primary**; about 300 GB were removed before it was stopped. Then recovery revealed
that several backup methods weren't working (version mismatch in `pg_dump`, failure emails silently rejected, disk snapshots
not enabled). They restored from an LVM snapshot taken about six hours earlier. **Impact:** about 18 hours of downtime; data
from roughly 5,000 projects, 5,000 comments and 700 users lost (Git repositories were unaffected).
**Lessons:** a backup you haven't restored is not a backup; assign an owner for data durability; make destructive actions
on production hard to do by accident. GitLab live-streamed the recovery and published everything, a landmark in
transparency.

## Cloudflare, July 2, 2019 — one regular expression
**What happened:** a new WAF rule contained a regular expression that **backtracked catastrophically**. It was deployed
globally at once, and CPUs serving HTTP traffic across the network went to nearly 100%, returning 502 errors for about 27
minutes. The postmortem lists eleven contributing factors, including a CPU-protection safeguard removed by mistake weeks
earlier, a regex engine without complexity guarantees, no CPU-usage testing, and a process that allowed a non-emergency rule
to go global without a staged rollout. **Lessons:** stage every rollout, including configuration and rules; prefer
linear-time regex engines; test performance, not just correctness.

## Facebook, October 4, 2021 — the network that locked itself out
**What happened:** a command meant to assess backbone capacity took down all backbone connections; an audit tool that
should have stopped it had a bug. With data centres unreachable, Facebook's DNS servers withdrew their BGP announcements,
so the whole world lost the routes to Facebook, Instagram and WhatsApp. Recovery was slow because the internal tools and
remote access also depended on the network; engineers had to work on site, through deliberately strict physical and system
security. **Lessons:** don't let recovery tools depend on what they recover; drills should include the "everything is down"
scenario; security hardening and recovery speed are a trade-off to plan for.

## CrowdStrike, July 19, 2024 — a content update that crashed Windows
**What happened:** a "Rapid Response Content" configuration update for the Falcon sensor (channel file 291) was released at
04:09 UTC and reverted at 05:27 UTC. A bug in the content validator let problematic data through, and on load the sensor
performed an out-of-bounds memory read that crashed Windows. Microsoft estimated **8.5 million Windows devices** were
affected. Because the crash happened at boot, many machines needed manual recovery. **Lessons:** configuration is code;
staged, canary rollouts apply to content updates too; components running in privileged contexts need defensive handling of
bad input; customers need control over update timing.

## AWS us-east-1, October 19–20, 2025 — an empty DNS record
**What happened:** a latent **race condition** in DynamoDB's automated DNS management let an older plan overwrite a newer
one, and a cleanup step then deleted it, leaving the regional DynamoDB endpoint with an **empty DNS record**. DynamoDB API
errors lasted about three hours; knock-on effects (EC2 instance launches, load-balancer health checks, Lambda, container
services and others that depend on DynamoDB internally) stretched the overall event to about 14.5 hours. **Lessons:**
automation that manages critical configuration needs safeguards against stale or empty state; recovery paths need their own
testing; dependencies inside a cloud provider cascade just like yours do.

## Cloudflare, November 18, 2025 — a config file twice the expected size
**What happened:** a database permissions change made a metadata query return duplicate rows, doubling the size of a
machine-generated "feature file" for bot management. The file was propagated across the network and exceeded a hard limit
of 200 features in the proxy, where an unhandled error caused a panic and 5xx responses for a large share of core traffic.
Because the file was regenerated every five minutes from a partially updated cluster, failures came and went, and at first
looked like an attack. Core traffic largely recovered within about three hours. **Lessons:** treat internally generated
configuration with the same validation as user input; fail safely when limits are exceeded; global kill switches for
features.

## Patterns across all of them
1. **Change is the trigger** (deploys, config, rules, content, permissions) far more often than hardware.
2. **Global, instant rollouts turn bugs into outages.** Stage everything.
3. **Safeguards decay** (removed checks, untested backups, unread warning emails). Test them.
4. **Recovery depends on things that may also be broken.** Plan and drill for it.
5. **Write it down publicly when you can.** These postmortems made the whole industry better.

## Sources
- SEC, [In the Matter of Knight Capital Americas LLC](https://www.sec.gov/litigation/admin/2013/34-70694.pdf) (2013).
- GitLab, [Postmortem of database outage of January 31](https://about.gitlab.com/blog/2017/02/10/postmortem-of-database-outage-of-january-31/).
- Cloudflare, [Details of the Cloudflare outage on July 2, 2019](https://blog.cloudflare.com/details-of-the-cloudflare-outage-on-july-2-2019/) and [18 November 2025 outage](https://blog.cloudflare.com/18-november-2025-outage/).
- Meta Engineering, [More details about the October 4 outage](https://engineering.fb.com/2021/10/05/networking-traffic/outage-details/).
- CrowdStrike, [Preliminary Post Incident Review](https://www.crowdstrike.com/en-us/blog/falcon-content-update-preliminary-post-incident-report/); Microsoft, [Helping our customers through the CrowdStrike outage](https://blogs.microsoft.com/blog/2024/07/20/helping-our-customers-through-the-crowdstrike-outage/).
- AWS, [Summary of the Amazon DynamoDB service disruption in the Northern Virginia (US-EAST-1) Region](https://aws.amazon.com/message/101925/).
