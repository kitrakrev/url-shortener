package consistent

import (
	"strconv"
	"testing"
)

func TestNewRing(t *testing.T) {
	ring := NewRing(150)
	if ring == nil {
		t.Fatal("NewRing returned nil")
	}
	if ring.replicas != 150 {
		t.Errorf("Expected 150 replicas, got %d", ring.replicas)
	}
}

func TestAddNode(t *testing.T) {
	ring := NewRing(100)

	ring.AddNode("node-1")

	// Verify node is added
	if len(ring.nodes) != 100 {
		t.Errorf("Expected 100 virtual nodes, got %d", len(ring.nodes))
	}

	// Add another node
	ring.AddNode("node-2")

	if len(ring.nodes) != 200 {
		t.Errorf("Expected 200 virtual nodes, got %d", len(ring.nodes))
	}
}

func TestRemoveNode(t *testing.T) {
	ring := NewRing(100)

	ring.AddNode("node-1")
	ring.AddNode("node-2")

	initialCount := len(ring.nodes)
	ring.RemoveNode("node-1")

	if len(ring.nodes) != initialCount-100 {
		t.Errorf("Expected %d nodes after removal, got %d", initialCount-100, len(ring.nodes))
	}
}

func TestGetNode(t *testing.T) {
	ring := NewRing(100)

	// Test empty ring
	node := ring.GetNode("test-key")
	if node != "" {
		t.Errorf("Expected empty string for empty ring, got %s", node)
	}

	// Add nodes
	ring.AddNode("node-1")
	ring.AddNode("node-2")
	ring.AddNode("node-3")

	// Test consistent hashing - same key should return same node
	node1 := ring.GetNode("test-key")
	node2 := ring.GetNode("test-key")

	if node1 != node2 {
		t.Errorf("Same key should return same node: %s != %s", node1, node2)
	}

	// Different keys should distribute across nodes
	nodes := make(map[string]int)
	for i := 0; i < 1000; i++ {
		node := ring.GetNode("key-" + strconv.Itoa(i))
		nodes[node]++
	}

	// Verify distribution is somewhat balanced
	for node, count := range nodes {
		if count < 200 || count > 450 {
			t.Errorf("Node %s has unbalanced distribution: %d", node, count)
		}
	}
}

func TestConsistencyAfterNodeRemoval(t *testing.T) {
	ring := NewRing(100)

	ring.AddNode("node-1")
	ring.AddNode("node-2")
	ring.AddNode("node-3")

	// Get mappings before removal
	keyToNode := make(map[string]string)
	for i := 0; i < 100; i++ {
		key := "key-" + strconv.Itoa(i)
		keyToNode[key] = ring.GetNode(key)
	}

	// Remove a node
	ring.RemoveNode("node-2")

	// Verify that only keys that mapped to node-2 are remapped
	changedCount := 0
	for i := 0; i < 100; i++ {
		key := "key-" + strconv.Itoa(i)
		newNode := ring.GetNode(key)
		oldNode := keyToNode[key]

		if newNode != oldNode {
			changedCount++
			if oldNode != "node-2" {
				// Only keys from removed node should change
				t.Errorf("Key %s was on %s but now on %s (expected only node-2 keys to change)",
					key, oldNode, newNode)
			}
		}
	}

	// Some keys should have changed
	if changedCount == 0 {
		t.Error("Expected some keys to be remapped after node removal")
	}
}

func BenchmarkGetNode(b *testing.B) {
	ring := NewRing(150)
	ring.AddNode("node-1")
	ring.AddNode("node-2")
	ring.AddNode("node-3")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ring.GetNode("key-" + strconv.Itoa(i))
	}
}