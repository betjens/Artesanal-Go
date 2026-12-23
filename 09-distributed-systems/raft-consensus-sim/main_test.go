// ES: Pruebas unitarias de eleccion Raft, particiones de red, truncamiento de entradas sin quorum y seguridad de voto.
// EN: Unit tests for Raft elections, network partitions, truncation of minority entries, and voter log safety.
package main

import (
	"errors"
	"testing"
)

// ES: TestRaftElectionReplicationPartitionAndStepDown verifica eleccion, bloqueo en minoria, cambio de lider y convergencia.
// EN: TestRaftElectionReplicationPartitionAndStepDown verifies election, minority blocking, leader failover, and convergence.
func TestRaftElectionReplicationPartitionAndStepDown(t *testing.T) {
	cluster := NewFakeCluster("n1", "n2", "n3")

	// ES: 1. Eleccion inicial en Term 1 y confirmacion de cmd-1 con quorum completo (3 de 3).
	// EN: 1. Initial Term 1 election and cmd-1 commit across a full quorum (3 of 3).
	if !cluster.TriggerElection("n1") {
		t.Fatal("expected n1 to win Term 1 election")
	}
	if _, err := cluster.Propose("n2", "illegal"); !errors.Is(err, ErrNotLeader) {
		t.Fatalf("propose on follower error = %v, want ErrNotLeader", err)
	}
	if ok, err := cluster.Propose("n1", "cmd-1"); err != nil || !ok {
		t.Fatalf("Propose(cmd-1) = (%t, %v), want (true, nil)", ok, err)
	}

	// ES: 2. Particion de red: n1 queda aislado en minoria y no puede confirmar cmd-stale-minority.
	// EN: 2. Network partition: n1 gets isolated in a minority and cannot commit cmd-stale-minority.
	cluster.Isolate("n1")
	if ok, err := cluster.Propose("n1", "cmd-stale-minority"); err != nil || ok {
		t.Fatalf("isolated old leader committed without quorum: ok=%t err=%v", ok, err)
	}

	// ES: 3. La mayoria {n2, n3} elige a n2 en Term 2 y confirma cmd-2.
	// EN: 3. Majority partition {n2, n3} elects n2 in Term 2 and commits cmd-2.
	if !cluster.TriggerElection("n2") {
		t.Fatal("expected majority {n2, n3} to elect n2 in Term 2")
	}
	if ok, err := cluster.Propose("n2", "cmd-2"); err != nil || !ok {
		t.Fatalf("new leader n2 Propose(cmd-2) = (%t, %v)", ok, err)
	}

	// ES: 4. Al sanar la red, n1 cede liderazgo, trunca la entrada sin quorum y todos convergen a [cmd-1, cmd-2].
	// EN: 4. Once healed, n1 steps down, truncates the uncommitted minority entry, and all nodes converge on [cmd-1, cmd-2].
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

// ES: TestRaftVoterRejectsCandidateWithOutdatedLog verifica la regla de seguridad 5.4.1 que impide elegir logs atrasados.
// EN: TestRaftVoterRejectsCandidateWithOutdatedLog verifies Raft section 5.4.1 safety preventing stale logs from winning elections.
func TestRaftVoterRejectsCandidateWithOutdatedLog(t *testing.T) {
	// ES: Aislamos a n3 mientras {n1, n2} confirman cmd-1 en Term 1.
	// EN: Isolate n3 while majority {n1, n2} commits cmd-1 in Term 1.
	cluster := NewFakeCluster("n1", "n2", "n3")
	cluster.TriggerElection("n1")
	cluster.Isolate("n3")
	if ok, _ := cluster.Propose("n1", "cmd-1"); !ok {
		t.Fatal("expected {n1, n2} quorum to commit cmd-1")
	}

	// ES: Al restaurar conectividad, n3 (con log vacio) intenta ganar en Term 2 pero n1 y n2 le niegan el voto.
	// EN: After healing connectivity, n3 (with an empty log) campaigns in Term 2, but n1 and n2 deny their votes.
	cluster.HealAll()
	if cluster.TriggerElection("n3") {
		t.Fatal("safety violation: outdated candidate n3 won election over nodes with committed entries!")
	}
}
