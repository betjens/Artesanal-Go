package main

import "testing"

// TestReadYourWritesRoutesAroundLaggingFollower verifica lecturas obsoletas frente a token causal LSN.
func TestReadYourWritesRoutesAroundLaggingFollower(t *testing.T) {
	cluster := NewAsyncPrimaryFollower()
	lsn := cluster.WriteLeader("email", "ada@example.com")

	// Antes de que el seguidor drene la cola, una lectura eventual no ve su propia escritura.
	if _, ok := cluster.ReadFollowerEventual("email"); ok {
		t.Fatal("expected lagging follower to miss unapplied write")
	}

	// Con minLSN, ReadConsistent detecta el lag y sirve desde el lider.
	val, ok, source := cluster.ReadConsistent("email", lsn)
	if !ok || val != "ada@example.com" || source != "leader" {
		t.Fatalf("ReadConsistent while lagging = (%q, %t, %s), want leader", val, ok, source)
	}

	// Una vez que la replica alcanza el LSN, ReadConsistent descarga la lectura en el seguidor.
	cluster.AdvanceFollower(1)
	val, ok, source = cluster.ReadConsistent("email", lsn)
	if !ok || val != "ada@example.com" || source != "follower" {
		t.Fatalf("ReadConsistent after catch-up = (%q, %t, %s), want follower", val, ok, source)
	}
}

// TestVersionVectorsDetectCausalityVsConcurrentConflicts comprueba vectores de version y merge sin perdida.
func TestVersionVectorsDetectCausalityVsConcurrentConflicts(t *testing.T) {
	v1 := VersionVector{"nodeA": 1}
	v2 := v1.Increment("nodeB") // Causalmente posterior a v1
	if rel := CompareVersionVectors(v1, v2); rel != "before" {
		t.Fatalf("Compare(v1, v2) = %q, want \"before\"", rel)
	}
	if gotVal, _ := MergeSiblings("draft", v1, "final", v2); gotVal != "final" {
		t.Fatalf("causal overwrite = %q, want \"final\"", gotVal)
	}

	// Dos ediciones independientes desde v1 en nodos distintos -> conflicto concurrente real!
	branchA := v1.Increment("nodeA") // {nodeA:2}
	branchB := v1.Increment("nodeB") // {nodeA:1, nodeB:1}
	if rel := CompareVersionVectors(branchA, branchB); rel != "concurrent" {
		t.Fatalf("Compare(branchA, branchB) = %q, want \"concurrent\"", rel)
	}
	mergedVal, mergedVV := MergeSiblings("tea", branchA, "book", branchB)
	if mergedVal != "book+tea" || mergedVV["nodeA"] != 2 || mergedVV["nodeB"] != 1 {
		t.Fatalf("MergeSiblings = (%q, %v), want (\"book+tea\", map[nodeA:2 nodeB:1])", mergedVal, mergedVV)
	}
}
