// Package raft: leader election + log replication, tick-driven like etcd/raft.
// A Node never sleeps or spawns goroutines: time advances when the caller calls Tick, and every
// method RETURNS the messages to send. The tests deliver them through a simulated network that
// drops, delays and partitions. That keeps everything deterministic and reproducible.
//
// PROVIDED: read it, don't edit it.
package raft

import "errors"

var ErrNotLeader = errors.New("raft: not the leader")

type State int

const (
	Follower State = iota
	Candidate
	Leader
)

func (s State) String() string { return [...]string{"follower", "candidate", "leader"}[s] }

type Entry struct {
	Term  uint64
	Index uint64 // 1-based; index 0 is the empty "before the log" position
	Data  string
}

type MsgType int

const (
	MsgVote     MsgType = iota // RequestVote:      Term, Index = lastLogIndex, LogTerm = lastLogTerm
	MsgVoteResp                // vote reply:        Term, Reject = !granted
	MsgApp                     // AppendEntries:     Term, Index = prevLogIndex, LogTerm = prevLogTerm, Entries, Commit = leaderCommit
	MsgAppResp                 // append reply:      Term, Reject, Index = match index on success (or a hint on reject)
)

type Message struct {
	Type    MsgType
	From    int
	To      int
	Term    uint64
	Index   uint64
	LogTerm uint64
	Entries []Entry
	Commit  uint64
	Reject  bool
}
