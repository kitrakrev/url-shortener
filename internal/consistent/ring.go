package consistent

import (
	"hash/crc32"
	"sort"
	"strconv"
	"sync"
)

// Ring implements consistent hashing
type Ring struct {
	nodes    map[uint32]string
	sorted   []uint32
	replicas int
	mu       sync.RWMutex
}

// NewRing creates a new consistent hash ring
func NewRing(replicas int) *Ring {
	return &Ring{
		nodes:    make(map[uint32]string),
		sorted:   make([]uint32, 0),
		replicas: replicas,
	}
}

// AddNode adds a node to the ring
func (r *Ring) AddNode(node string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := 0; i < r.replicas; i++ {
		hash := r.hash(node + strconv.Itoa(i))
		r.nodes[hash] = node
		r.sorted = append(r.sorted, hash)
	}
	sort.Slice(r.sorted, func(i, j int) bool {
		return r.sorted[i] < r.sorted[j]
	})
}

// RemoveNode removes a node from the ring
func (r *Ring) RemoveNode(node string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := 0; i < r.replicas; i++ {
		hash := r.hash(node + strconv.Itoa(i))
		delete(r.nodes, hash)
	}

	// Rebuild sorted slice
	r.sorted = make([]uint32, 0, len(r.nodes))
	for hash := range r.nodes {
		r.sorted = append(r.sorted, hash)
	}
	sort.Slice(r.sorted, func(i, j int) bool {
		return r.sorted[i] < r.sorted[j]
	})
}

// GetNode returns the node responsible for the given key
func (r *Ring) GetNode(key string) string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if len(r.sorted) == 0 {
		return ""
	}

	hash := r.hash(key)
	idx := sort.Search(len(r.sorted), func(i int) bool {
		return r.sorted[i] >= hash
	})

	if idx == len(r.sorted) {
		idx = 0
	}

	return r.nodes[r.sorted[idx]]
}

func (r *Ring) hash(key string) uint32 {
	return crc32.ChecksumIEEE([]byte(key))
}
