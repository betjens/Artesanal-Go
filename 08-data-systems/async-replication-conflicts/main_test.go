// ES: Pruebas unitarias de garantias Read-Your-Writes en replicacion asincrona y resolucion de conflictos con VersionVector.
// EN: Unit tests for Read-Your-Writes guarantees in asynchronous replication and conflict resolution with VersionVector.
package main

import "testing"

// ES: TestReadYourWritesRoutesAroundLaggingFollower verifica lecturas obsoletas frente a enrutamiento consistente por LSN.
// EN: TestReadYourWritesRoutesAroundLaggingFollower verifies stale reads versus LSN-based consistent routing.
func TestReadYourWritesRoutesAroundLaggingFollower(t *testing.T) {
	cluster := NewAsyncPrimaryFollower()
	lsn := cluster.WriteLeader("email", "ada@example.com")

	// ES: Antes de que el seguidor drene la cola, una lectura eventual no observa su propia escritura.
	// EN: Before the follower drains the replication queue, an eventual read misses its own write.
	if _, ok := cluster.ReadFollowerEventual("email"); ok {
		t.Fatal("expected lagging follower to miss unapplied write")
	}

	// ES: Con minLSN, ReadConsistent detecta el retraso de la replica y sirve la lectura desde el lider.
	// EN: With minLSN, ReadConsistent detects replica lag and serves the read from the leader.
	val, ok, source := cluster.ReadConsistent("email", lsn)
	if !ok || val != "ada@example.com" || source != "leader" {
		t.Fatalf("ReadConsistent while lagging = (%q, %t, %s), want leader", val, ok, source)
	}

	// ES: Una vez que la replica alcanza el LSN requerido, ReadConsistent descarga la lectura en el seguidor.
	// EN: Once the replica catches up to the required LSN, ReadConsistent offloads the read to the follower.
	cluster.AdvanceFollower(1)
	val, ok, source = cluster.ReadConsistent("email", lsn)
	if !ok || val != "ada@example.com" || source != "follower" {
		t.Fatalf("ReadConsistent after catch-up = (%q, %t, %s), want follower", val, ok, source)
	}
}

// ES: TestVersionVectorsDetectCausalityVsConcurrentConflicts comprueba causalidad lineal frente a conflictos concurrentes reales.
// EN: TestVersionVectorsDetectCausalityVsConcurrentConflicts verifies linear causality versus true concurrent conflicts.
func TestVersionVectorsDetectCausalityVsConcurrentConflicts(t *testing.T) {
	// ES: v2 desciende causalmente de v1, por lo que sobrescribe limpiamente sin conflicto.
	// EN: v2 causally descends from v1, so it cleanly overwrites without conflict.
	v1 := VersionVector{"nodeA": 1}
	v2 := v1.Increment("nodeB")
	if rel := CompareVersionVectors(v1, v2); rel != "before" {
		t.Fatalf("Compare(v1, v2) = %q, want \"before\"", rel)
	}
	if gotVal, _ := MergeSiblings("draft", v1, "final", v2); gotVal != "final" {
		t.Fatalf("causal overwrite = %q, want \"final\"", gotVal)
	}

	// ES: Dos ediciones independientes desde v1 en nodos distintos producen un conflicto concurrente real.
	// EN: Two independent edits starting from v1 on distinct nodes produce a true concurrent conflict.
	branchA := v1.Increment("nodeA")
	branchB := v1.Increment("nodeB")
	if rel := CompareVersionVectors(branchA, branchB); rel != "concurrent" {
		t.Fatalf("Compare(branchA, branchB) = %q, want \"concurrent\"", rel)
	}
	// ES: La fusion conserva ambos valores hermanos y consolida los contadores maximos por nodo.
	// EN: Merging preserves both sibling values and consolidates maximum per-node counters.
	mergedVal, mergedVV := MergeSiblings("tea", branchA, "book", branchB)
	if mergedVal != "book+tea" || mergedVV["nodeA"] != 2 || mergedVV["nodeB"] != 1 {
		t.Fatalf("MergeSiblings = (%q, %v), want (\"book+tea\", map[nodeA:2 nodeB:1])", mergedVal, mergedVV)
	}
}
