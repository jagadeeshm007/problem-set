// Package hashring implements consistent hashing with virtual nodes, the technique behind
// how Cassandra, DynamoDB, memcached clients and Envoy's ring_hash spread keys across servers.
package hashring

// HashFunc maps bytes to a position on the ring.
type HashFunc func([]byte) uint32

// Ring places `replicas` virtual nodes per real node on a 32-bit circle.
// Virtual node i of node "cache-1" is hashed from the string "cache-1#i" (i = 0..replicas-1).
// A key belongs to the first virtual node clockwise from hash(key) (wrapping around).
// Safe for concurrent use: many Gets may run while Add/Remove happen.
type Ring struct {
	// TODO: your fields
}

// New creates an empty ring. hash nil means crc32.ChecksumIEEE.
func New(replicas int, hash HashFunc) *Ring {
	// TODO: implement
	return &Ring{}
}

// Add puts nodes on the ring. Adding an existing node is a no-op.
func (r *Ring) Add(nodes ...string) {
	// TODO: implement
}

// Remove takes a node (and all its virtual nodes) off the ring.
func (r *Ring) Remove(node string) {
	// TODO: implement
}

// Get returns the node owning key, or false if the ring is empty. Must be O(log n).
func (r *Ring) Get(key string) (string, bool) {
	// TODO: implement
	return "", false
}

// GetN returns up to n DISTINCT nodes for key, walking clockwise from its position
// (used for replication: primary first, then replicas). GetN(k,1)[0] == Get(k).
func (r *Ring) GetN(key string, n int) []string {
	// TODO: implement
	return nil
}

// Nodes returns the real nodes, sorted.
func (r *Ring) Nodes() []string {
	// TODO: implement
	return nil
}
