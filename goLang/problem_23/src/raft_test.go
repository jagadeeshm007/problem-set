package raft

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

// cluster is a deterministic simulated network.
type cluster struct {
	t       *testing.T
	nodes   map[int]*Node
	queue   []Message
	rng     *rand.Rand
	drop    float64
	cut     map[[2]int]bool // cut[{a,b}] = no traffic a<->b
	down    map[int]bool
	leaders map[uint64]int   // term -> leader seen (election safety)
	commits map[uint64]Entry // index -> committed entry (state machine safety)
}

func newCluster(t *testing.T, n int, seed uint64, drop float64) *cluster {
	c := &cluster{t: t, nodes: map[int]*Node{}, rng: rand.New(rand.NewPCG(seed, 99)), drop: drop,
		cut: map[[2]int]bool{}, down: map[int]bool{}, leaders: map[uint64]int{}, commits: map[uint64]Entry{}}
	var peers []int
	for i := 1; i <= n; i++ {
		peers = append(peers, i)
	}
	for _, id := range peers {
		c.nodes[id] = NewNode(Config{ID: id, Peers: peers, ElectionTicks: 10, HeartbeatTicks: 2,
			Rand: rand.New(rand.NewPCG(seed, uint64(id)))})
	}
	return c
}

func (c *cluster) blocked(a, b int) bool {
	return c.down[a] || c.down[b] || c.cut[[2]int{a, b}] || c.cut[[2]int{b, a}]
}

func (c *cluster) send(ms []Message) {
	for _, m := range ms {
		if m.From == m.To {
			c.t.Fatalf("node %d sent a message to itself: %+v", m.From, m)
		}
		c.queue = append(c.queue, m)
	}
}

// step: tick every live node, then deliver everything queued (in random order, with drops).
func (c *cluster) step() {
	for id := 1; id <= len(c.nodes); id++ {
		if !c.down[id] {
			c.send(c.nodes[id].Tick())
		}
	}
	for len(c.queue) > 0 {
		q := c.queue
		c.queue = nil
		c.rng.Shuffle(len(q), func(i, j int) { q[i], q[j] = q[j], q[i] })
		for _, m := range q {
			if c.blocked(m.From, m.To) || c.rng.Float64() < c.drop {
				continue
			}
			c.send(c.nodes[m.To].Step(m))
		}
	}
	c.checkSafety()
}

func (c *cluster) checkSafety() {
	for id, n := range c.nodes {
		if n.State() == Leader {
			if prev, ok := c.leaders[n.Term()]; ok && prev != id {
				c.t.Fatalf("ELECTION SAFETY violated: nodes %d and %d both leader in term %d", prev, id, n.Term())
			}
			c.leaders[n.Term()] = id
		}
		log := n.Log()
		if n.Commit() > uint64(len(log)) {
			c.t.Fatalf("node %d commit index %d beyond log length %d", id, n.Commit(), len(log))
		}
		for i := uint64(1); i <= n.Commit(); i++ {
			e := log[i-1]
			if e.Index != i {
				c.t.Fatalf("node %d log[%d] has Index %d", id, i, e.Index)
			}
			if prev, ok := c.commits[i]; ok && prev != e {
				c.t.Fatalf("STATE MACHINE SAFETY violated at index %d: %+v vs %+v (node %d)", i, prev, e, id)
			}
			c.commits[i] = e
		}
	}
}

func (c *cluster) leader() *Node {
	var best *Node
	for id, n := range c.nodes {
		if !c.down[id] && n.State() == Leader && (best == nil || n.Term() > best.Term()) {
			best = n
		}
	}
	return best
}

func (c *cluster) waitLeader(maxSteps int) *Node {
	for range maxSteps {
		c.step()
		if l := c.leader(); l != nil {
			return l
		}
	}
	c.t.Fatalf("no leader elected within %d steps", maxSteps)
	return nil
}

func (c *cluster) propose(data string) bool {
	l := c.leader()
	if l == nil {
		return false
	}
	ms, err := l.Propose(data)
	if err != nil {
		return false
	}
	c.send(ms)
	return true
}

func (c *cluster) waitCommitted(data string, onNodes []int, maxSteps int) {
	for range maxSteps {
		c.step()
		all := true
		for _, id := range onNodes {
			n := c.nodes[id]
			log := n.Log()
			ok := false
			for i := uint64(1); i <= n.Commit(); i++ {
				if log[i-1].Data == data {
					ok = true
				}
			}
			all = all && ok
		}
		if all {
			return
		}
	}
	c.t.Fatalf("%q not committed on %v within %d steps", data, onNodes, maxSteps)
}

func TestElectsOneLeader(t *testing.T) {
	c := newCluster(t, 3, 1, 0)
	l := c.waitLeader(100)
	for range 50 {
		c.step()
	}
	if c.leader() != l || l.Term() != c.leader().Term() {
		t.Fatalf("stable cluster changed leader (heartbeats should prevent new elections)")
	}
	for id, n := range c.nodes {
		if id != l.ID() && (n.State() != Follower || n.Leader() != l.ID() || n.Term() != l.Term()) {
			t.Errorf("node %d: state=%v leader=%d term=%d, want follower of %d in term %d", id, n.State(), n.Leader(), n.Term(), l.ID(), l.Term())
		}
	}
}

func TestProposeOnFollowerFails(t *testing.T) {
	c := newCluster(t, 3, 2, 0)
	l := c.waitLeader(100)
	for id, n := range c.nodes {
		if id != l.ID() {
			if _, err := n.Propose("x"); err != ErrNotLeader {
				t.Fatalf("follower Propose err = %v", err)
			}
		}
	}
}

func TestReplicatesAndCommits(t *testing.T) {
	c := newCluster(t, 5, 3, 0)
	c.waitLeader(100)
	for i := range 10 {
		if !c.propose(fmt.Sprintf("cmd-%d", i)) {
			t.Fatal("propose failed")
		}
	}
	c.waitCommitted("cmd-9", []int{1, 2, 3, 4, 5}, 50)
	ref := c.nodes[1].Log()
	for id, n := range c.nodes {
		if !slices.Equal(n.Log(), ref) {
			t.Errorf("node %d log differs from node 1", id)
		}
	}
}

func TestLeaderFailover(t *testing.T) {
	c := newCluster(t, 5, 4, 0)
	old := c.waitLeader(100)
	c.propose("before")
	c.waitCommitted("before", []int{1, 2, 3, 4, 5}, 50)
	c.down[old.ID()] = true
	var nl *Node
	for range 200 {
		c.step()
		if l := c.leader(); l != nil && l != old {
			nl = l
			break
		}
	}
	if nl == nil || nl.Term() <= old.Term() {
		t.Fatalf("no new leader with a higher term after the old leader died")
	}
	c.propose("after")
	var alive []int
	for id := range c.nodes {
		if id != old.ID() {
			alive = append(alive, id)
		}
	}
	c.waitCommitted("after", alive, 100)
	c.down[old.ID()] = false // rejoin: must step down and catch up
	c.waitCommitted("after", []int{old.ID()}, 100)
	if old.State() == Leader {
		t.Error("stale leader did not step down")
	}
}

func TestMinorityCannotCommit(t *testing.T) {
	c := newCluster(t, 5, 5, 0)
	l := c.waitLeader(100)
	// isolate the leader with one follower: a minority of 2
	var buddy int
	for id := range c.nodes {
		if id != l.ID() {
			buddy = id
			break
		}
	}
	minority := map[int]bool{l.ID(): true, buddy: true}
	for a := 1; a <= 5; a++ {
		for b := 1; b <= 5; b++ {
			if minority[a] != minority[b] {
				c.cut[[2]int{a, b}] = true
			}
		}
	}
	ms, _ := l.Propose("lost-write")
	c.send(ms)
	for range 100 {
		c.step()
	}
	for i := uint64(1); i <= l.Commit(); i++ {
		if l.Log()[i-1].Data == "lost-write" {
			t.Fatal("a minority leader committed an entry")
		}
	}
	var majority []int
	for id := 1; id <= 5; id++ {
		if !minority[id] {
			majority = append(majority, id)
		}
	}
	if c.leader() == nil || minority[c.leader().ID()] {
		t.Fatal("majority side should have elected its own (higher-term) leader")
	}
	c.propose("majority-write")
	c.waitCommitted("majority-write", majority, 100)
	clear(c.cut) // heal: the old leader's uncommitted entry must be overwritten
	c.waitCommitted("majority-write", []int{1, 2, 3, 4, 5}, 200)
	for _, e := range l.Log() {
		if e.Data == "lost-write" {
			t.Error("uncommitted entry from the old minority leader survived the heal")
		}
	}
}

func TestStaleLogCannotWinElection(t *testing.T) {
	c := newCluster(t, 3, 6, 0)
	l := c.waitLeader(100)
	var lagger int
	for id := range c.nodes {
		if id != l.ID() {
			lagger = id
			break
		}
	}
	c.down[lagger] = true
	for i := range 5 {
		c.propose(fmt.Sprintf("x%d", i))
	}
	var others []int
	for id := range c.nodes {
		if id != lagger {
			others = append(others, id)
		}
	}
	c.waitCommitted("x4", others, 50)
	c.down[lagger] = false
	c.down[l.ID()] = true // only lagger + one up-to-date node remain
	nl := c.waitLeader(300)
	if nl.ID() == lagger && len(nl.Log()) < 5 {
		t.Fatal("a node missing committed entries became leader (vote up-to-date check missing)")
	}
}

func TestChaos(t *testing.T) {
	for seed := uint64(10); seed < 30; seed++ {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			c := newCluster(t, 5, seed, 0.1)
			for i := range 400 {
				if i%20 == 0 { // random crash/restart of one node
					clear(c.down)
					c.down[1+c.rng.IntN(5)] = true
				}
				if i%3 == 0 {
					c.propose(fmt.Sprintf("s%d-%d", seed, i))
				}
				c.step() // safety is checked inside step
			}
			clear(c.down)
			c.drop = 0
			c.waitLeader(200)
			c.propose("final")
			c.waitCommitted("final", []int{1, 2, 3, 4, 5}, 300)
		})
	}
}
