package raft

import "math/rand/v2"

// Config for one node. Election timeout must be randomized per election in
// [ElectionTicks, 2*ElectionTicks) using Rand, so split votes resolve.
type Config struct {
	ID             int
	Peers          []int // all node IDs INCLUDING this one
	ElectionTicks  int
	HeartbeatTicks int // leader sends MsgApp (possibly empty) to every peer every HeartbeatTicks
	Rand           *rand.Rand
}

type Node struct {
	// TODO: persistent state (term, votedFor, log), volatile state (commitIndex, state, leader),
	// leader state (nextIndex, matchIndex), timers.
}

func NewNode(cfg Config) *Node {
	// TODO: implement (start as a follower in term 0 with an empty log)
	return &Node{}
}

// Tick advances logical time by one unit. Followers/candidates whose election timer expires start an
// election (term+1, vote for self, MsgVote to every peer). Leaders send heartbeats.
func (n *Node) Tick() []Message {
	// TODO: implement
	return nil
}

// Step processes one incoming message and returns replies/follow-ups. Implement the Raft rules:
//   - any message with a higher term: become follower in that term (and forget the vote)
//   - messages with a lower term: reject (so the stale sender learns the new term) or ignore
//   - grant a vote only if not voted for someone else this term AND the candidate's log is at least
//     as up to date (compare last term, then last index); granting resets the election timer
//   - majority of votes: become leader, then immediately send MsgApp to all peers
//   - MsgApp: reject if the log has no entry at Index with LogTerm; otherwise delete conflicting
//     entries, append new ones, advance commit to min(Commit, last new index); reset the election timer
//   - leader on MsgAppResp: update match/next (back off nextIndex on reject and retry); advance
//     commitIndex to the highest N replicated on a majority WHERE log[N].Term == currentTerm
func (n *Node) Step(m Message) []Message {
	// TODO: implement
	return nil
}

// Propose appends data to the leader's log and returns the MsgApp messages to replicate it.
// Not the leader → ErrNotLeader.
func (n *Node) Propose(data string) ([]Message, error) {
	// TODO: implement
	return nil, ErrNotLeader
}

func (n *Node) ID() int        { return 0 }        // TODO
func (n *Node) State() State   { return Follower } // TODO
func (n *Node) Term() uint64   { return 0 }        // TODO
func (n *Node) Leader() int    { return 0 }        // TODO: last known leader ID (0 = unknown)
func (n *Node) Log() []Entry   { return nil }      // TODO: copy of the full log
func (n *Node) Commit() uint64 { return 0 }        // TODO: commit index
