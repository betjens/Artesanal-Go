// ES: Paquete main verifica replicación por quórum, balanceo de lecturas, failover y convergencia tras particiones.
// EN: Package main verifies quorum replication, read balancing, leader failover, and post-partition convergence.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// ES: TestClusterQuorumReplicationAndFollowerReadBalancing prueba confirmación en 3 nodos, Least-In-Flight y respaldo al líder.
// EN: TestClusterQuorumReplicationAndFollowerReadBalancing tests 3-node commit, Least-In-Flight, and leader fallback.
func TestClusterQuorumReplicationAndFollowerReadBalancing(t *testing.T) {
	cluster := NewCluster()

	wRes, err := cluster.Write("config.region", "eu-west-1")
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	if wRes.LeaderID != "n1" || wRes.Term != 1 || wRes.CommitIndex != 0 {
		t.Fatalf("unexpected WriteResult: %+v", wRes)
	}

	// ES: Verifica que los 3 nodos confirmaron el comando en su estado materializado.
	// EN: Verify all 3 nodes committed the command in their materialized state.
	status := cluster.Status()
	for _, node := range status.Nodes {
		if node.CommittedData["config.region"] != "eu-west-1" {
			t.Fatalf("node %s missing committed key: %+v", node.ID, node)
		}
	}

	// ES: Las lecturas se balancean entre seguidores saludables (n2 y n3) sin sobrecargar al líder n1.
	// EN: Reads are balanced across healthy followers (n2 and n3) without overloading leader n1.
	seen := make(map[string]int)
	for i := range 4 {
		rRes, found, err := cluster.Read("config.region")
		if err != nil || !found {
			t.Fatalf("Read(%d): found=%t err=%v", i, found, err)
		}
		if rRes.Role != RoleFollower {
			t.Fatalf("expected follower to serve read, got %s (%s)", rRes.ServedBy, rRes.Role)
		}
		seen[rRes.ServedBy]++
	}
	if seen["n2"] != 2 || seen["n3"] != 2 {
		t.Fatalf("expected balanced round-robin reads across followers n2=2 n3=2, got %v", seen)
	}

	// ES: Si n2 tiene mayor carga en vuelo (InFlight=5), Least-In-Flight elige a n3 (InFlight=0).
	// EN: When n2 has higher in-flight load (InFlight=5), Least-In-Flight selects n3 (InFlight=0).
	if err := cluster.SetNodeInFlight("n2", 5); err != nil {
		t.Fatal(err)
	}
	rLeast, found, err := cluster.Read("config.region")
	if err != nil || !found || rLeast.ServedBy != "n3" {
		t.Fatalf("expected Least-In-Flight to pick n3, got %+v err=%v", rLeast, err)
	}
	_ = cluster.SetNodeInFlight("n2", 0)

	// ES: Si ambos seguidores caen, el balanceador hace respaldo transparente al líder n1.
	// EN: When both followers go down, the balancer transparently falls back to leader n1.
	_ = cluster.SetNodeHealthy("n2", false)
	_ = cluster.SetNodeHealthy("n3", false)
	rFallback, found, err := cluster.Read("config.region")
	if err != nil || !found {
		t.Fatalf("expected leader fallback read to succeed, found=%t err=%v", found, err)
	}
	if rFallback.ServedBy != "n1" || rFallback.Role != RoleLeader {
		t.Fatalf("expected fallback to leader n1, got %+v", rFallback)
	}
}

// ES: TestClusterRejectsMinorityWriteLeaderFailoverAndPartitionConvergence prueba rechazo en minoría, elección y truncado al reconectar.
// EN: TestClusterRejectsMinorityWriteLeaderFailoverAndPartitionConvergence tests minority rejection, election, and truncation on reconnect.
func TestClusterRejectsMinorityWriteLeaderFailoverAndPartitionConvergence(t *testing.T) {
	cluster := NewCluster()

	if _, err := cluster.Write("k1", "initial"); err != nil {
		t.Fatal(err)
	}

	// ES: 1. Aísla al líder actual n1 en una partición minoritaria {n1} frente a {n2, n3}.
	// EN: 1. Isolate current leader n1 in a minority partition {n1} versus {n2, n3}.
	if err := cluster.IsolateNode("n1"); err != nil {
		t.Fatal(err)
	}

	// ES: Una escritura directa sobre n1 aislado debe fallar por falta de quórum sin confirmar el valor.
	// EN: A direct write on isolated n1 must fail for lack of quorum without committing the value.
	if _, err := cluster.ProposeOnNode("n1", "k1", "stale-minority-write"); !errors.Is(err, ErrQuorumNotReached) {
		t.Fatalf("expected ErrQuorumNotReached on isolated leader n1, got %v", err)
	}
	for _, n := range cluster.Status().Nodes {
		if n.ID == "n1" && n.CommittedData["k1"] != "initial" {
			t.Fatalf("isolated leader n1 must not commit minority write; got %v", n.CommittedData)
		}
	}

	// ES: 2. El coordinador detecta falta de quórum en n1, elige líder en {n2, n3} con término 2 y confirma en mayoría.
	// EN: 2. The coordinator detects lack of quorum on n1, elects a leader in {n2, n3} at term 2, and commits in the majority.
	failoverWrite, err := cluster.Write("k1", "majority-v2")
	if err != nil {
		t.Fatalf("expected transparent client failover on majority {n2, n3}, got %v", err)
	}
	if failoverWrite.LeaderID == "n1" {
		t.Fatalf("expected new leader in {n2, n3}, still got n1")
	}
	if failoverWrite.Term != 2 {
		t.Fatalf("new leader term = %d, want 2", failoverWrite.Term)
	}

	if _, err := cluster.Write("k2", "added-during-partition"); err != nil {
		t.Fatal(err)
	}

	// ES: 3. Reconecta al antiguo líder n1: debe pasar a follower en término 2, truncar su entrada divergente y converger.
	// EN: 3. Reconnect former leader n1: it must step down to follower at term 2, truncate its divergent entry, and converge.
	if err := cluster.ReconnectNode("n1"); err != nil {
		t.Fatal(err)
	}

	healed := cluster.Status()
	for _, n := range healed.Nodes {
		if n.Term != 2 {
			t.Fatalf("node %s term = %d after heal, want 2", n.ID, n.Term)
		}
		if n.ID == "n1" && n.Role != RoleFollower {
			t.Fatalf("reconnected old leader n1 role = %s, want follower (step-down)", n.Role)
		}
		if n.CommittedData["k1"] != "majority-v2" || n.CommittedData["k2"] != "added-during-partition" {
			t.Fatalf("node %s did not converge after partition heal: %+v", n.ID, n.CommittedData)
		}
	}
}

// ES: TestReplicatedServiceHTTPAPIWithHttptest verifica los endpoints HTTP de estado, escritura por quórum y lectura balanceada.
// EN: TestReplicatedServiceHTTPAPIWithHttptest verifies the HTTP endpoints for status, quorum writes, and balanced reads.
func TestReplicatedServiceHTTPAPIWithHttptest(t *testing.T) {
	cluster := NewCluster()
	handler := NewClusterHTTPHandler(cluster)

	// ES: 1. GET /cluster/status devuelve 200 OK con leader_id=n1 y quorum_size=2.
	// EN: 1. GET /cluster/status returns 200 OK with leader_id=n1 and quorum_size=2.
	statusRec := httptest.NewRecorder()
	handler.ServeHTTP(statusRec, httptest.NewRequest(http.MethodGet, "/cluster/status", nil))
	if statusRec.Code != http.StatusOK {
		t.Fatalf("GET /cluster/status = %d, want 200", statusRec.Code)
	}
	var st ClusterStatus
	if err := json.Unmarshal(statusRec.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st.LeaderID != "n1" || st.QuorumSize != 2 || len(st.Nodes) != 3 {
		t.Fatalf("unexpected cluster status: %+v", st)
	}

	// ES: 2. PUT /items/session-1 devuelve 200 OK replicado por quórum.
	// EN: 2. PUT /items/session-1 returns 200 OK replicated by quorum.
	putReq := httptest.NewRequest(http.MethodPut, "/items/session-1", bytes.NewBufferString(`{"value":"active"}`))
	putRec := httptest.NewRecorder()
	handler.ServeHTTP(putRec, putReq)
	if putRec.Code != http.StatusOK {
		t.Fatalf("PUT /items/session-1 = %d, want 200; body=%s", putRec.Code, putRec.Body.String())
	}

	// ES: 3. GET /items/session-1 devuelve 200 OK servido por un nodo seguidor.
	// EN: 3. GET /items/session-1 returns 200 OK served by a follower node.
	getRec := httptest.NewRecorder()
	handler.ServeHTTP(getRec, httptest.NewRequest(http.MethodGet, "/items/session-1", nil))
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET /items/session-1 = %d, want 200", getRec.Code)
	}
	var readOut ReadResult
	if err := json.Unmarshal(getRec.Body.Bytes(), &readOut); err != nil {
		t.Fatal(err)
	}
	if readOut.Value != "active" || readOut.Role != RoleFollower {
		t.Fatalf("unexpected GET /items/session-1 response: %+v", readOut)
	}

	// ES: 4. GET /items/missing devuelve 404 Not Found.
	// EN: 4. GET /items/missing returns 404 Not Found.
	missRec := httptest.NewRecorder()
	handler.ServeHTTP(missRec, httptest.NewRequest(http.MethodGet, "/items/missing", nil))
	if missRec.Code != http.StatusNotFound {
		t.Fatalf("GET /items/missing = %d, want 404", missRec.Code)
	}

	// ES: 5. Si caen 2 de 3 nodos (sin mayoría posible), PUT devuelve 503 Service Unavailable.
	// EN: 5. If 2 of 3 nodes go down (no majority possible), PUT returns 503 Service Unavailable.
	_ = cluster.SetNodeHealthy("n2", false)
	_ = cluster.SetNodeHealthy("n3", false)
	noQuorumRec := httptest.NewRecorder()
	handler.ServeHTTP(noQuorumRec, httptest.NewRequest(http.MethodPut, "/items/session-2",
		bytes.NewBufferString(`{"value":"blocked"}`)))
	if noQuorumRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("PUT without majority quorum = %d, want 503", noQuorumRec.Code)
	}
}
