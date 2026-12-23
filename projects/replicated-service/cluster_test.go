package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClusterQuorumReplicationAndFollowerReadBalancing(t *testing.T) {
	cluster := NewCluster()

	wRes, err := cluster.Write("config.region", "eu-west-1")
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	if wRes.LeaderID != "n1" || wRes.Term != 1 || wRes.CommitIndex != 0 {
		t.Fatalf("unexpected WriteResult: %+v", wRes)
	}

	// Verifica que los 3 nodos confirmaron el comando en su estado materializado.
	status := cluster.Status()
	for _, node := range status.Nodes {
		if node.CommittedData["config.region"] != "eu-west-1" {
			t.Fatalf("node %s missing committed key: %+v", node.ID, node)
		}
	}

	// Las lecturas se balancean entre seguidores saludables (n2 y n3) sin sobrecargar al lider n1.
	seen := make(map[string]int)
	for i := 0; i < 4; i++ {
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

	// Si n2 tiene mayor carga en vuelo (InFlight=5), Least-In-Flight elige a n3 (InFlight=0).
	if err := cluster.SetNodeInFlight("n2", 5); err != nil {
		t.Fatal(err)
	}
	rLeast, found, err := cluster.Read("config.region")
	if err != nil || !found || rLeast.ServedBy != "n3" {
		t.Fatalf("expected Least-In-Flight to pick n3, got %+v err=%v", rLeast, err)
	}
	_ = cluster.SetNodeInFlight("n2", 0)

	// Si ambos seguidores caen, el balanceador hace fallback transparente al lider n1.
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

func TestClusterRejectsMinorityWriteLeaderFailoverAndPartitionConvergence(t *testing.T) {
	cluster := NewCluster()

	if _, err := cluster.Write("k1", "initial"); err != nil {
		t.Fatal(err)
	}

	// 1. Aislamos al lider actual n1 en una particion minoritaria {n1} vs {n2, n3}.
	if err := cluster.IsolateNode("n1"); err != nil {
		t.Fatal(err)
	}

	// Una escritura directa sobre n1 aislado DEBE fallar por falta de quórum y no confirmar el valor fantasma.
	if _, err := cluster.ProposeOnNode("n1", "k1", "stale-minority-write"); !errors.Is(err, ErrQuorumNotReached) {
		t.Fatalf("expected ErrQuorumNotReached on isolated leader n1, got %v", err)
	}
	for _, n := range cluster.Status().Nodes {
		if n.ID == "n1" && n.CommittedData["k1"] != "initial" {
			t.Fatalf("isolated leader n1 must not commit minority write; got %v", n.CommittedData)
		}
	}

	// 2. El cliente escribe a traves del coordinador: detecta que n1 no alcanza quórum,
	// promueve nuevo lider en {n2, n3} con term=2 y confirma la escritura en la mayoria!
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

	// 3. Reconectamos al antiguo lider n1: debe hacer step-down a follower en term=2,
	// truncar su entrada no confirmada ("stale-minority-write") y converger al estado confirmado.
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

func TestReplicatedServiceHTTPAPIWithHttptest(t *testing.T) {
	cluster := NewCluster()
	handler := NewClusterHTTPHandler(cluster)

	// 1. GET /cluster/status -> 200 OK con leader_id=n1 y quorum_size=2.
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

	// 2. PUT /items/session-1 -> 200 OK replicado por quórum.
	putReq := httptest.NewRequest(http.MethodPut, "/items/session-1", bytes.NewBufferString(`{"value":"active"}`))
	putRec := httptest.NewRecorder()
	handler.ServeHTTP(putRec, putReq)
	if putRec.Code != http.StatusOK {
		t.Fatalf("PUT /items/session-1 = %d, want 200; body=%s", putRec.Code, putRec.Body.String())
	}

	// 3. GET /items/session-1 -> 200 OK servido por un seguidor.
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

	// 4. GET /items/missing -> 404 Not Found.
	missRec := httptest.NewRecorder()
	handler.ServeHTTP(missRec, httptest.NewRequest(http.MethodGet, "/items/missing", nil))
	if missRec.Code != http.StatusNotFound {
		t.Fatalf("GET /items/missing = %d, want 404", missRec.Code)
	}

	// 5. Si caen 2 de 3 nodos (sin mayoria posible), PUT devuelve 503 Service Unavailable.
	_ = cluster.SetNodeHealthy("n2", false)
	_ = cluster.SetNodeHealthy("n3", false)
	noQuorumRec := httptest.NewRecorder()
	handler.ServeHTTP(noQuorumRec, httptest.NewRequest(http.MethodPut, "/items/session-2",
		bytes.NewBufferString(`{"value":"blocked"}`)))
	if noQuorumRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("PUT without majority quorum = %d, want 503", noQuorumRec.Code)
	}
}
