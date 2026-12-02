import os
import pathlib
import sys
from collections import Counter

import pytest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / "src"))
import durable as d  # noqa: E402


class Clock:
    def __init__(self, t=1_000.0):
        self.t = t

    def __call__(self):
        return self.t


def make_runtime(clock=None, crash_once=None, fail_times=None):
    """Activities with observable side effects (calls counter). crash_once: activity name that 'kills the process'
    on its first call. fail_times: {name: n} raises ValueError n times first."""
    calls = Counter()
    crashed = set()
    fails = dict(fail_times or {})

    def act(name):
        def f(*args):
            calls[name] += 1
            if name == crash_once and name not in crashed:
                crashed.add(name)
                raise d.Crash()
            if fails.get(name, 0) > 0:
                fails[name] -= 1
                raise ValueError(f"{name} flaked")
            return f"{name}({','.join(map(str, args))})"
        return f

    acts = {n: act(n) for n in ["fetch", "summarize", "send_email", "charge", "flaky", "broken", "delete_files"]}
    return d.Runtime(acts, clock or Clock()), calls


def research_agent(ctx, topic):
    doc = ctx.activity("fetch", topic)
    summary = ctx.activity("summarize", doc)
    ctx.activity("send_email", summary)
    return summary


def test_runs_to_completion_and_logs_json(tmp_path):
    rt, calls = make_runtime()
    log = d.EventLog(tmp_path / "wf.jsonl")
    r = rt.run(research_agent, log, "kv-cache")
    assert r.status == "completed" and r.value == "summarize(fetch(kv-cache))"
    assert calls == Counter(fetch=1, summarize=1, send_email=1)
    evs = log.events()
    assert len(evs) >= 3 and all("type" in e for e in evs)
    # running a completed workflow again replays everything and has no side effects
    r2 = rt.run(research_agent, log, "kv-cache")
    assert r2.value == r.value and calls == Counter(fetch=1, summarize=1, send_email=1)


def test_crash_then_resume_on_a_new_process(tmp_path):
    path = tmp_path / "wf.jsonl"
    rt, calls = make_runtime(crash_once="summarize")
    with pytest.raises(d.Crash):
        rt.run(research_agent, d.EventLog(path), "raft")
    # "new process": fresh runtime object, same log file; the side-effect counter is shared to observe re-execution
    rt2 = d.Runtime(rt_activities(rt, calls), Clock())
    r = rt2.run(research_agent, d.EventLog(path), "raft")
    assert r.status == "completed"
    assert calls == Counter(fetch=1, summarize=2, send_email=1), "completed activities must not re-run; the crashed one does (at-least-once)"


def rt_activities(rt, calls):
    def mk(n):
        return lambda *a: (calls.update([n]), f"{n}({','.join(map(str, a))})")[1]
    return {n: mk(n) for n in ["fetch", "summarize", "send_email"]}


def test_nondeterminism_is_detected(tmp_path):
    clock = Clock()
    rt, _ = make_runtime(clock)
    log = d.EventLog(tmp_path / "wf.jsonl")

    def v1(ctx):
        ctx.activity("fetch", "a")
        ctx.sleep(60)
        return ctx.activity("summarize", "x")

    def v2(ctx):  # someone "refactored" the workflow while an instance was sleeping
        ctx.activity("fetch", "b")
        ctx.sleep(60)
        return ctx.activity("summarize", "x")

    assert rt.run(v1, log).status == "waiting"
    clock.t += 61
    with pytest.raises(d.NonDeterminismError):
        rt.run(v2, log)


def test_retries_and_recorded_failures(tmp_path):
    rt, calls = make_runtime(fail_times={"flaky": 2, "broken": 99})
    log = d.EventLog(tmp_path / "wf.jsonl")

    def wf(ctx):
        a = ctx.activity("flaky", 1, retries=2)
        try:
            ctx.activity("broken", retries=1)
            b = "no"
        except d.ActivityFailed:
            b = "compensated"
        return a, b

    r = rt.run(wf, log)
    assert r.status == "completed" and tuple(r.value) == ("flaky(1)", "compensated")
    assert calls["flaky"] == 3 and calls["broken"] == 2
    r2 = rt.run(wf, log)  # replay: same outcome, recorded failure re-raised, nothing executed
    assert tuple(r2.value) == ("flaky(1)", "compensated") and calls["flaky"] == 3 and calls["broken"] == 2


def test_durable_timer_and_deterministic_now(tmp_path):
    clock = Clock(1_000.0)
    rt, calls = make_runtime(clock)
    log = d.EventLog(tmp_path / "wf.jsonl")

    def reminder(ctx):
        started = ctx.now()
        ctx.activity("fetch", "invoice")
        ctx.sleep(3600)
        ctx.activity("send_email", "reminder")
        return started

    assert rt.run(reminder, log) == d.Result("waiting", waiting_for="timer")
    clock.t += 1800
    assert rt.run(reminder, log).status == "waiting"
    assert calls["fetch"] == 1
    clock.t += 1801
    r = rt.run(reminder, log)
    assert r.status == "completed" and r.value == 1_000.0, "now() must replay the recorded time, not the current clock"
    assert calls == Counter(fetch=1, send_email=1)


def test_signals_human_in_the_loop(tmp_path):
    rt, calls = make_runtime()

    def refund(ctx, amount):
        if amount > 10_000:
            if ctx.wait_signal("approve") != "yes":
                return "rejected"
        ctx.activity("charge", -amount)
        return "refunded"

    log = d.EventLog(tmp_path / "a.jsonl")
    assert rt.run(refund, log, 50_000) == d.Result("waiting", waiting_for="approve")
    assert rt.run(refund, log, 50_000).status == "waiting"
    rt.signal(log, "approve", "yes")
    assert rt.run(refund, log, 50_000).value == "refunded"
    assert rt.run(refund, log, 50_000).value == "refunded" and calls["charge"] == 1

    log2 = d.EventLog(tmp_path / "b.jsonl")
    rt.signal(log2, "approve", "no")  # signal arrives before the workflow even starts
    assert rt.run(refund, log2, 20_000).value == "rejected"

    def two_approvals(ctx):
        return [ctx.wait_signal("approve"), ctx.wait_signal("approve")]

    log3 = d.EventLog(tmp_path / "c.jsonl")
    rt.signal(log3, "approve", "manager")
    assert rt.run(two_approvals, log3).waiting_for == "approve", "one signal must not satisfy two waits"
    rt.signal(log3, "approve", "director")
    assert rt.run(two_approvals, log3).value == ["manager", "director"]


def test_tool_gate(tmp_path):
    ws = tmp_path / "ws"
    (ws / "notes").mkdir(parents=True)
    (ws / "notes" / "a.md").write_text("hi")
    outside = tmp_path / "secret.txt"
    outside.write_text("aws keys")
    os.symlink(outside, ws / "notes" / "link.md")
    g = d.ToolGate(ws, allowed={"read_file", "delete_file"}, needs_approval={"delete_file"})

    assert g.check("read_file", {"path": "notes/a.md"}) is False
    assert g.check("read_file", {"path": str(ws / "notes" / "a.md")}) is False
    assert g.check("delete_file", {"path": "notes/a.md"}) is True
    for bad in [{"path": "../secret.txt"}, {"path": "notes/../../secret.txt"}, {"path": "/etc/passwd"},
                {"path": "notes/link.md"}, {"src_path": "../../x", "n": 1}]:
        with pytest.raises(d.PermissionDenied):
            g.check("read_file", bad)
    with pytest.raises(d.PermissionDenied):
        g.check("shell", {"cmd": "rm -rf /"})
