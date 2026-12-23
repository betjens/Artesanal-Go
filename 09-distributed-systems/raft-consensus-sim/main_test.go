package main

import (
	"errors"
	"testing"
)

// TestRaftElectionReplicationPartitionAndStepDown verifica las invariantes esenciales de Raft sobre red fake.
func TestRaftElectionReplicationPartitionAndStepDown(t *testing.T) {
	cluster := NewFakeCluster("n1", "n2", "n3")

	// 1. Eleccion inicial en Term 1 y replicacion con mayoria (3/3).
	if !cluster.TriggerElection("n1") {
		t.Fatal("expected n1 to win Term 1 election")
	}
	if _, err := cluster.Propose("n2", "illegal"); !errors.Is(err, ErrNotLeader) {
		t.Fatalf("propose on follower error = %v, want ErrNotLeader", err)
	}
	if ok, err := cluster.Propose("n1", "cmd-1"); err != nil || !ok {
		t.Fatalf("Propose(cmd-1) = (%t, %v), want (true, nil)", ok, err)
	}

	// 2. Particion de red: n1 queda aislado en minoria (1 de 3).
	cluster.Isolate("n1")
	// n1 intenta aceptar cmd-stale: se añade a su log local pero NO alcanza quórum (committed == false!).
	if ok, err := cluster.Propose("n1", "cmd-stale-minority"); err != nil || ok {
		t.Fatalf("isolated old leader committed without quorum: ok=%t err=%v", ok, err)
	}

	// 3. La mayoria {n2, n3} elige a n2 como nuevo lider en Term 2 y confirma cmd-2.
	if !cluster.TriggerElection("n2") {
		t.Fatal("expected majority {n2, n3} to elect n2 in Term 2")
	}
	if ok, err := cluster.Propose("n2", "cmd-2"); err != nil || !ok {
		t.Fatalf("new leader n2 Propose(cmd-2) = (%t, %v)", ok, err)
	}

	// 4. Se repara la particion de red: n1 descubre Term 2, cede liderazgo (step-down),
	// trunca `cmd-stale-minority` y converge exactamente a [cmd-1, cmd-2]!
	cluster.HealAll()
	cluster.BroadcastAppend("n2")

	if cluster.nodes["n1"].Role != RoleFollower || cluster.nodes["n1"].CurrentTerm != 2 {
		t.Fatalf("old leader n1 did not step down: role=%s term=%d", cluster.nodes["n1"].Role, cluster.nodes["n1"].CurrentTerm)
	}
	for _, id := range []string{"n1", "n2", "n3"} {
		got := cluster.nodes[id].CommittedCommands()
		if len(got) != 2 || got[0] != "cmd-1" || got[1] != "cmd-2" {
			t.Fatalf("node %s committed log = %v, want [cmd-1 cmd-2]", id, got)
		}
	}
}

// TestRaftVoterRejectsCandidateWithOutdatedLog verifica la regla de seguridad §5.4.1 de Raft.
func TestRaftVoterRejectsCandidateWithOutdatedLog(t *testing.T) {
	cluster := NewFakeCluster("n1", "n2", "n3")
	cluster.TriggerElection("n1")
	cluster.Isolate("n3") // n3 queda atrasado sin recibir cmd-1
	if ok, _ := cluster.Propose("n1", "cmd-1"); !ok {
		t.Fatal("expected {n1, n2} quorum to commit cmd-1")
	}

	// Sanamos la red y n3 (con log vacio!) intenta ganar una eleccion en Term 2:
	// n1 y n2 tienen entradas de Term 1 que n3 no posee, por lo que DEBEN negarle el voto!
	cluster.HealAll()
	if cluster.TriggerElection("n3") {
		t.Fatal("safety violation: outdated candidate n3 won election over nodes with committed entries!")
	}
}
