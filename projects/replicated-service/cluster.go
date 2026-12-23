// ES: Paquete main implementa un clúster replicado de tres nodos con consenso por quórum, failover y balanceo de lecturas.
// EN: Package main implements a three-node replicated cluster with quorum consensus, failover, and read load balancing.
package main

import (
	"errors"
	"maps"
	"sync"
)

// ES: NodeRole identifica el papel actual de un nodo dentro del protocolo de consenso por términos.
// EN: NodeRole identifies the current role of a node within the term-based consensus protocol.
type NodeRole string

// ES: Roles posibles de un nodo dentro de una réplica de consenso.
// EN: Possible node roles within a consensus replica group.
const (
	// ES: RoleFollower indica un nodo seguidor que replica entradas confirmadas y sirve lecturas balanceadas.
	// EN: RoleFollower indicates a follower node that replicates committed entries and serves load-balanced reads.
	RoleFollower NodeRole = "follower"
	// ES: RoleCandidate indica un nodo candidato solicitando votos para ganar liderazgo en un nuevo término.
	// EN: RoleCandidate indicates a candidate node requesting votes to win leadership in a new term.
	RoleCandidate NodeRole = "candidate"
	// ES: RoleLeader indica el nodo líder autorizado para proponer y replicar escrituras por quórum.
	// EN: RoleLeader indicates the leader node authorized to propose and replicate writes by quorum.
	RoleLeader NodeRole = "leader"
)

// ES: Errores centinela devueltos por operaciones de consenso, quórum y topología del clúster.
// EN: Sentinel errors returned by cluster consensus, quorum, and topology operations.
var (
	// ES: ErrNotLeader indica que se propuso una escritura sobre un nodo que no es el líder activo.
	// EN: ErrNotLeader indicates a write was proposed on a node that is not the active leader.
	ErrNotLeader = errors.New("target node is not the active leader")
	// ES: ErrQuorumNotReached indica que la escritura o elección no alcanzó mayoría (>= 2 de 3 nodos).
	// EN: ErrQuorumNotReached indicates that the write or election failed to reach a majority (>= 2 of 3 nodes).
	ErrQuorumNotReached = errors.New("majority quorum not reached")
	// ES: ErrNoHealthyNode indica que ningún nodo saludable puede atender la lectura solicitada.
	// EN: ErrNoHealthyNode indicates that no healthy node can serve the requested read.
	ErrNoHealthyNode = errors.New("no healthy replica available")
	// ES: ErrUnknownNode indica un identificador de nodo inexistente en la topología.
	// EN: ErrUnknownNode indicates a node identifier that does not exist in the topology.
	ErrUnknownNode = errors.New("unknown cluster node")
)

// ES: LogEntry representa una mutación clave-valor asociada al término en que fue propuesta.
// EN: LogEntry represents a key-value mutation tagged with the term in which it was proposed.
type LogEntry struct {
	Term  uint64 `json:"term"`
	Key   string `json:"key"`
	Value string `json:"value"`
}

// ES: ReplicaNode modela el estado local de consenso y almacenamiento confirmado de un miembro del clúster.
// EN: ReplicaNode models the local consensus state and committed storage of a cluster member.
type ReplicaNode struct {
	ID          string
	Role        NodeRole
	CurrentTerm uint64
	VotedFor    string
	Log         []LogEntry
	CommitIndex int
	Store       map[string]string
	Healthy     bool
	InFlight    int
}

// ES: newReplicaNode construye un nodo seguidor saludable con registro vacío y sin entradas confirmadas.
// EN: newReplicaNode constructs a healthy follower node with an empty log and no committed entries.
func newReplicaNode(id string) *ReplicaNode {
	return &ReplicaNode{
		ID:          id,
		Role:        RoleFollower,
		CommitIndex: -1,
		Store:       make(map[string]string),
		Healthy:     true,
	}
}

// ES: lastLogIndexAndTerm devuelve el índice y término de la última entrada del log local, o (-1, 0) si está vacío.
// EN: lastLogIndexAndTerm returns the index and term of the last local log entry, or (-1, 0) when empty.
func (n *ReplicaNode) lastLogIndexAndTerm() (int, uint64) {
	if len(n.Log) == 0 {
		return -1, 0
	}
	idx := len(n.Log) - 1
	return idx, n.Log[idx].Term
}

// ES: stepDownIfHigherTerm degrada el nodo a seguidor y limpia su voto si observa un término remoto superior.
// EN: stepDownIfHigherTerm demotes the node to follower and clears its vote upon observing a higher remote term.
func (n *ReplicaNode) stepDownIfHigherTerm(remoteTerm uint64) {
	if remoteTerm > n.CurrentTerm {
		n.CurrentTerm = remoteTerm
		n.Role = RoleFollower
		n.VotedFor = ""
	}
}

// ES: rebuildCommittedStore materializa en el mapa local únicamente las entradas del log hasta CommitIndex.
// EN: rebuildCommittedStore materializes into the local map only log entries up to CommitIndex.
func (n *ReplicaNode) rebuildCommittedStore() {
	clearMap := make(map[string]string, len(n.Store))
	for i := 0; i <= n.CommitIndex && i < len(n.Log); i++ {
		clearMap[n.Log[i].Key] = n.Log[i].Value
	}
	n.Store = clearMap
}

// ES: voteRequest encapsula los parámetros de solicitud de voto durante una elección de líder.
// EN: voteRequest encapsulates the vote request parameters during a leader election.
type voteRequest struct {
	term         uint64
	candidateID  string
	lastLogIndex int
	lastLogTerm  uint64
}

// ES: voteResponse comunica el término actual del votante y si otorgó su voto al candidato.
// EN: voteResponse reports the voter's current term and whether it granted its vote to the candidate.
type voteResponse struct {
	term        uint64
	voteGranted bool
}

// ES: handleVoteRequest evalúa una petición de voto verificando monotonía de término y frescura del log.
// EN: handleVoteRequest evaluates a vote request checking term monotonicity and log up-to-dateness.
func (n *ReplicaNode) handleVoteRequest(req voteRequest) voteResponse {
	// ES: Actualiza término local si el candidato trae uno mayor y rechaza términos obsoletos.
	// EN: Advance local term if the candidate brings a higher one and reject stale terms.
	n.stepDownIfHigherTerm(req.term)
	if req.term < n.CurrentTerm {
		return voteResponse{term: n.CurrentTerm, voteGranted: false}
	}

	// ES: Concede el voto solo si aún no votó por otro candidato y el log remoto está al día.
	// EN: Grant the vote only if not already voted for another candidate and the remote log is up to date.
	canVote := n.VotedFor == "" || n.VotedFor == req.candidateID
	myIdx, myTerm := n.lastLogIndexAndTerm()
	upToDate := req.lastLogTerm > myTerm || (req.lastLogTerm == myTerm && req.lastLogIndex >= myIdx)

	if canVote && upToDate {
		n.VotedFor = req.candidateID
		return voteResponse{term: n.CurrentTerm, voteGranted: true}
	}
	return voteResponse{term: n.CurrentTerm, voteGranted: false}
}

// ES: appendRequest transporta entradas a replicar y el índice confirmado actual del líder.
// EN: appendRequest carries log entries to replicate along with the leader's current commit index.
type appendRequest struct {
	term         uint64
	leaderID     string
	prevLogIndex int
	prevLogTerm  uint64
	entries      []LogEntry
	leaderCommit int
}

// ES: appendResponse informa si el seguidor aceptó la replicación y su término vigente.
// EN: appendResponse reports whether the follower accepted the replication and its current term.
type appendResponse struct {
	term    uint64
	success bool
}

// ES: handleAppendEntries reconcilia el log del seguidor con el líder, truncando entradas divergentes no confirmadas.
// EN: handleAppendEntries reconciles the follower log with the leader, truncating divergent uncommitted entries.
func (n *ReplicaNode) handleAppendEntries(req appendRequest) appendResponse {
	// ES: Verifica el término del líder y comprueba coincidencia en la entrada previa del log.
	// EN: Verify the leader term and check consistency at the previous log entry.
	n.stepDownIfHigherTerm(req.term)
	if req.term < n.CurrentTerm {
		return appendResponse{term: n.CurrentTerm, success: false}
	}
	n.Role = RoleFollower

	if req.prevLogIndex >= 0 {
		if req.prevLogIndex >= len(n.Log) || n.Log[req.prevLogIndex].Term != req.prevLogTerm {
			return appendResponse{term: n.CurrentTerm, success: false}
		}
	}

	insertPos := req.prevLogIndex + 1
	for i, entry := range req.entries {
		pos := insertPos + i
		if pos < len(n.Log) {
			if n.Log[pos].Term != entry.Term {
				// ES: Trunca entradas divergentes no confirmadas provenientes de un líder antiguo aislado.
				// EN: Truncate divergent uncommitted entries originating from an isolated old leader.
				n.Log = append([]LogEntry(nil), n.Log[:pos]...)
				n.Log = append(n.Log, entry)
			}
		} else {
			n.Log = append(n.Log, entry)
		}
	}

	// ES: Avanza el índice confirmado y reconstruye el almacén clave-valor materializado.
	// EN: Advance the commit index and rebuild the materialized key-value store.
	if req.leaderCommit > n.CommitIndex {
		lastIdx := len(n.Log) - 1
		n.CommitIndex = min(req.leaderCommit, lastIdx)
	}
	n.rebuildCommittedStore()
	return appendResponse{term: n.CurrentTerm, success: true}
}

// ES: NodeStatus describe el estado observable de un nodo individual para diagnóstico y pruebas.
// EN: NodeStatus describes the observable state of an individual node for diagnostics and testing.
type NodeStatus struct {
	ID            string            `json:"id"`
	Role          NodeRole          `json:"role"`
	Term          uint64            `json:"term"`
	CommitIndex   int               `json:"commit_index"`
	LogLength     int               `json:"log_length"`
	Healthy       bool              `json:"healthy"`
	Isolated      bool              `json:"isolated"`
	CommittedData map[string]string `json:"committed_data"`
}

// ES: ClusterStatus resume la topología actual y el estado de consenso del clúster de tres nodos.
// EN: ClusterStatus summarizes the current topology and consensus state of the three-node cluster.
type ClusterStatus struct {
	LeaderID   string       `json:"leader_id"`
	Term       uint64       `json:"term"`
	QuorumSize int          `json:"quorum_size"`
	Nodes      []NodeStatus `json:"nodes"`
}

// ES: WriteResult detalla el resultado confirmado por mayoría de una escritura replicada.
// EN: WriteResult details the majority-committed result of a replicated write.
type WriteResult struct {
	Key         string `json:"key"`
	Value       string `json:"value"`
	LeaderID    string `json:"leader_id"`
	Term        uint64 `json:"term"`
	CommitIndex int    `json:"commit_index"`
}

// ES: ReadResult detalla el valor leído y la réplica seleccionada por el balanceador de lecturas.
// EN: ReadResult details the read value and the replica chosen by the read load balancer.
type ReadResult struct {
	Key      string   `json:"key"`
	Value    string   `json:"value"`
	ServedBy string   `json:"served_by"`
	Role     NodeRole `json:"role"`
	Term     uint64   `json:"term"`
}

// ES: Cluster coordina un conjunto determinista de tres nodos (n1, n2, n3) con quórum, failover y balanceo de lecturas.
// EN: Cluster coordinates a deterministic three-node set (n1, n2, n3) with quorum, failover, and read balancing.
type Cluster struct {
	mu       sync.Mutex
	order    []string
	nodes    map[string]*ReplicaNode
	blocked  map[string]map[string]bool
	leaderID string
	rrCursor int
}

// ES: NewCluster inicializa los tres nodos (n1, n2, n3) y elige a n1 como líder inicial en el término 1.
// EN: NewCluster initializes the three nodes (n1, n2, n3) and elects n1 as the initial leader in term 1.
func NewCluster() *Cluster {
	// ES: Crea las instancias de nodos y dispara la elección inicial sobre n1.
	// EN: Create the node instances and trigger the initial election on n1.
	ids := []string{"n1", "n2", "n3"}
	c := &Cluster{
		order:   ids,
		nodes:   make(map[string]*ReplicaNode, len(ids)),
		blocked: make(map[string]map[string]bool),
	}
	for _, id := range ids {
		c.nodes[id] = newReplicaNode(id)
	}
	_, _ = c.electLeaderLocked("n1")
	return c
}

// ES: quorumSize calcula el tamaño de mayoría estricta requerido para elecciones y escrituras.
// EN: quorumSize calculates the strict majority size required for elections and writes.
func (c *Cluster) quorumSize() int {
	return len(c.order)/2 + 1
}

// ES: canCommunicateLocked verifica si dos nodos existen, están saludables y no sufren partición de red entre sí.
// EN: canCommunicateLocked checks whether two nodes exist, are healthy, and have no network partition between them.
func (c *Cluster) canCommunicateLocked(a, b string) bool {
	// ES: Comprueba salud de ambos extremos y ausencia de bloqueo bidireccional simulado.
	// EN: Verify health of both endpoints and absence of simulated bidirectional link blocks.
	na, okA := c.nodes[a]
	nb, okB := c.nodes[b]
	if !okA || !okB || !na.Healthy || !nb.Healthy {
		return false
	}
	return !c.blocked[a][b] && !c.blocked[b][a]
}

// ES: isNodeIsolatedLocked determina si un nodo tiene bloqueados todos sus enlaces con el resto del clúster.
// EN: isNodeIsolatedLocked determines whether a node has all links blocked to the rest of the cluster.
func (c *Cluster) isNodeIsolatedLocked(id string) bool {
	peersReachable := 0
	for _, other := range c.order {
		if other == id {
			continue
		}
		if !c.blocked[id][other] && !c.blocked[other][id] {
			peersReachable++
		}
	}
	return peersReachable == 0
}

// ES: IsolateNode corta todos los enlaces de red entre nodeID y los demás miembros del clúster.
// EN: IsolateNode severs all network links between nodeID and the remaining cluster members.
func (c *Cluster) IsolateNode(nodeID string) error {
	// ES: Valida el nodo bajo bloqueo y registra bloqueos simétricos hacia cada par.
	// EN: Validate the node under lock and record symmetric link blocks toward every peer.
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.nodes[nodeID]; !ok {
		return ErrUnknownNode
	}
	for _, peer := range c.order {
		if peer == nodeID {
			continue
		}
		if c.blocked[nodeID] == nil {
			c.blocked[nodeID] = make(map[string]bool)
		}
		if c.blocked[peer] == nil {
			c.blocked[peer] = make(map[string]bool)
		}
		c.blocked[nodeID][peer] = true
		c.blocked[peer][nodeID] = true
	}
	return nil
}

// ES: ReconnectNode restaura la conectividad de red de nodeID y sincroniza el estado confirmado desde el líder vigente.
// EN: ReconnectNode restores network connectivity for nodeID and syncs committed state from the active leader.
func (c *Cluster) ReconnectNode(nodeID string) error {
	// ES: Elimina las reglas de partición asociadas al nodo y propaga entradas desde el líder de mayor término.
	// EN: Remove partition rules tied to the node and propagate entries from the highest-term leader.
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.nodes[nodeID]; !ok {
		return ErrUnknownNode
	}
	delete(c.blocked, nodeID)
	for _, peer := range c.order {
		delete(c.blocked[peer], nodeID)
	}
	c.syncFromHighestLeaderLocked()
	return nil
}

// ES: HealAll elimina todas las particiones de red simuladas y converge a todos los miembros alcanzables.
// EN: HealAll clears all simulated network partitions and converges all reachable members.
func (c *Cluster) HealAll() {
	// ES: Reinicia la matriz de enlaces bloqueados y replica el estado confirmado vigente.
	// EN: Reset the blocked link matrix and replicate the current committed state.
	c.mu.Lock()
	defer c.mu.Unlock()
	c.blocked = make(map[string]map[string]bool)
	c.syncFromHighestLeaderLocked()
}

// ES: SetNodeHealthy modifica la disponibilidad operativa simulada de un nodo individual.
// EN: SetNodeHealthy updates the simulated operational health of an individual node.
func (c *Cluster) SetNodeHealthy(nodeID string, healthy bool) error {
	// ES: Actualiza la bandera de salud y resincroniza el nodo cuando vuelve a estar sano.
	// EN: Update the health flag and resync the node when it becomes healthy again.
	c.mu.Lock()
	defer c.mu.Unlock()
	node, ok := c.nodes[nodeID]
	if !ok {
		return ErrUnknownNode
	}
	node.Healthy = healthy
	if healthy {
		c.syncFromHighestLeaderLocked()
	}
	return nil
}

// ES: SetNodeInFlight permite simular carga en vuelo para verificar el selector Least-In-Flight en pruebas.
// EN: SetNodeInFlight allows simulating in-flight load to verify the Least-In-Flight picker in tests.
func (c *Cluster) SetNodeInFlight(nodeID string, inFlight int) error {
	// ES: Fija el contador de solicitudes activas sobre el nodo especificado bajo exclusión mutua.
	// EN: Set the active in-flight request counter on the specified node under mutual exclusion.
	c.mu.Lock()
	defer c.mu.Unlock()
	node, ok := c.nodes[nodeID]
	if !ok {
		return ErrUnknownNode
	}
	node.InFlight = inFlight
	return nil
}

// ES: syncFromHighestLeaderLocked localiza al líder saludable de mayor término y difunde su log a los pares conectados.
// EN: syncFromHighestLeaderLocked locates the highest-term healthy leader and broadcasts its log to connected peers.
func (c *Cluster) syncFromHighestLeaderLocked() {
	var bestLeader *ReplicaNode
	for _, id := range c.order {
		n := c.nodes[id]
		if n.Healthy && n.Role == RoleLeader {
			if bestLeader == nil || n.CurrentTerm > bestLeader.CurrentTerm {
				bestLeader = n
			}
		}
	}
	if bestLeader != nil {
		c.leaderID = bestLeader.ID
		c.broadcastAppendLocked(bestLeader.ID)
	}
}

// ES: ElectLeader dispara una elección determinista con candidateID exigiendo mayoría (>= 2 de 3).
// EN: ElectLeader triggers a deterministic election with candidateID requiring a majority (>= 2 of 3).
func (c *Cluster) ElectLeader(candidateID string) (bool, error) {
	// ES: Valida la existencia del candidato antes de ejecutar la elección bajo cerrojo.
	// EN: Validate candidate existence before running the election under lock.
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.nodes[candidateID]; !ok {
		return false, ErrUnknownNode
	}
	return c.electLeaderLocked(candidateID)
}

// ES: electLeaderLocked ejecuta una ronda de votación para candidateID en el siguiente término monótono.
// EN: electLeaderLocked runs a voting round for candidateID in the next monotonic term.
func (c *Cluster) electLeaderLocked(candidateID string) (bool, error) {
	cand := c.nodes[candidateID]
	if !cand.Healthy {
		return false, ErrQuorumNotReached
	}

	// ES: Usa el mayor término conocido entre los pares alcanzables más 1 para garantizar progreso monótono.
	// EN: Use the highest known term among reachable peers plus 1 to guarantee monotonic progress.
	nextTerm := cand.CurrentTerm + 1
	for _, peerID := range c.order {
		if peerID != candidateID && c.canCommunicateLocked(candidateID, peerID) {
			if c.nodes[peerID].CurrentTerm+1 > nextTerm {
				nextTerm = c.nodes[peerID].CurrentTerm + 1
			}
		}
	}

	// ES: Transiciona a candidato, vota por sí mismo y solicita votos a los nodos alcanzables.
	// EN: Transition to candidate, vote for self, and request votes from reachable peers.
	cand.CurrentTerm = nextTerm
	cand.Role = RoleCandidate
	cand.VotedFor = cand.ID
	votes := 1
	lastIdx, lastTerm := cand.lastLogIndexAndTerm()

	req := voteRequest{
		term:         cand.CurrentTerm,
		candidateID:  cand.ID,
		lastLogIndex: lastIdx,
		lastLogTerm:  lastTerm,
	}

	for _, peerID := range c.order {
		if peerID == cand.ID || !c.canCommunicateLocked(cand.ID, peerID) {
			continue
		}
		resp := c.nodes[peerID].handleVoteRequest(req)
		if resp.term > cand.CurrentTerm {
			cand.stepDownIfHigherTerm(resp.term)
			return false, ErrQuorumNotReached
		}
		if resp.voteGranted {
			votes++
		}
	}

	// ES: Si alcanza quórum se proclama líder y sincroniza su log; de lo contrario vuelve a seguidor.
	// EN: Upon reaching quorum become leader and sync logs; otherwise step back to follower.
	if cand.Role == RoleCandidate && votes >= c.quorumSize() {
		cand.Role = RoleLeader
		c.leaderID = cand.ID
		c.broadcastAppendLocked(cand.ID)
		return true, nil
	}
	cand.Role = RoleFollower
	return false, ErrQuorumNotReached
}

// ES: broadcastAppendLocked replica el log del líder hacia cada seguidor alcanzable retrocediendo prevLogIndex si difieren.
// EN: broadcastAppendLocked replicates the leader log to each reachable follower, decrementing prevLogIndex on mismatch.
func (c *Cluster) broadcastAppendLocked(leaderID string) int {
	// ES: Verifica que el emisor siga siendo un líder saludable y cuenta su propia confirmación local.
	// EN: Verify the sender is still a healthy leader and count its own local acknowledgment.
	leader := c.nodes[leaderID]
	if !leader.Healthy || leader.Role != RoleLeader {
		return 0
	}
	acks := 1
	for _, peerID := range c.order {
		if peerID == leaderID || !c.canCommunicateLocked(leaderID, peerID) {
			continue
		}
		peer := c.nodes[peerID]
		// ES: Retrocede el punto de anclaje hasta encontrar el prefijo común con el seguidor.
		// EN: Walk backward from the log tail until finding the common prefix with the follower.
		for prev := len(leader.Log) - 1; prev >= -1; prev-- {
			var prevTerm uint64
			if prev >= 0 {
				prevTerm = leader.Log[prev].Term
			}
			entries := append([]LogEntry(nil), leader.Log[prev+1:]...)
			resp := peer.handleAppendEntries(appendRequest{
				term:         leader.CurrentTerm,
				leaderID:     leader.ID,
				prevLogIndex: prev,
				prevLogTerm:  prevTerm,
				entries:      entries,
				leaderCommit: leader.CommitIndex,
			})
			if resp.term > leader.CurrentTerm {
				leader.stepDownIfHigherTerm(resp.term)
				return acks
			}
			if resp.success {
				acks++
				break
			}
		}
	}
	return acks
}

// ES: ProposeOnNode intenta replicar una escritura directamente desde nodeID sin failover automático.
// EN: ProposeOnNode attempts to replicate a write directly from nodeID without automatic failover.
func (c *Cluster) ProposeOnNode(nodeID, key, value string) (WriteResult, error) {
	// ES: Comprueba que el identificador pertenezca al clúster antes de proponer en ese nodo.
	// EN: Check that the identifier belongs to the cluster before proposing on that node.
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.nodes[nodeID]; !ok {
		return WriteResult{}, ErrUnknownNode
	}
	return c.proposeOnNodeLocked(nodeID, key, value)
}

// ES: proposeOnNodeLocked añade una entrada al líder indicado y solo la confirma si obtiene quórum de réplicas.
// EN: proposeOnNodeLocked appends an entry on the given leader and commits it only if a replica quorum acknowledges it.
func (c *Cluster) proposeOnNodeLocked(nodeID, key, value string) (WriteResult, error) {
	// ES: Rechaza la escritura si el nodo objetivo está caído o no ostenta el rol de líder.
	// EN: Reject the write if the target node is unhealthy or does not hold the leader role.
	leader := c.nodes[nodeID]
	if !leader.Healthy || leader.Role != RoleLeader {
		return WriteResult{}, ErrNotLeader
	}
	leader.Log = append(leader.Log, LogEntry{
		Term:  leader.CurrentTerm,
		Key:   key,
		Value: value,
	})

	// ES: Difunde la entrada a los seguidores y verifica si se alcanzó mayoría de confirmaciones.
	// EN: Broadcast the entry to followers and check whether a majority of acknowledgments was reached.
	acks := c.broadcastAppendLocked(nodeID)
	if leader.Role != RoleLeader || acks < c.quorumSize() {
		return WriteResult{}, ErrQuorumNotReached
	}

	// ES: Avanza CommitIndex en el líder y notifica el nuevo índice confirmado a los seguidores.
	// EN: Advance CommitIndex on the leader and notify followers of the newly committed index.
	leader.CommitIndex = len(leader.Log) - 1
	leader.rebuildCommittedStore()
	c.broadcastAppendLocked(nodeID)

	return WriteResult{
		Key:         key,
		Value:       value,
		LeaderID:    leader.ID,
		Term:        leader.CurrentTerm,
		CommitIndex: leader.CommitIndex,
	}, nil
}

// ES: Write envía la escritura al líder activo y ejecuta failover eligiendo nuevo líder en la mayoría si el actual falló.
// EN: Write sends the write to the active leader and fails over by electing a new leader in the majority if needed.
func (c *Cluster) Write(key, value string) (WriteResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.leaderID != "" {
		if res, err := c.proposeOnNodeLocked(c.leaderID, key, value); err == nil {
			return res, nil
		}
	}

	// ES: El líder conocido falló o quedó en minoría: intenta elegir nuevo líder en la partición mayoritaria.
	// EN: The known leader failed or is in a minority: try electing a new leader in the majority partition.
	previousLeader := c.leaderID
	for _, candidateID := range c.order {
		if candidateID == previousLeader {
			continue
		}
		if elected, _ := c.electLeaderLocked(candidateID); elected {
			return c.proposeOnNodeLocked(c.leaderID, key, value)
		}
	}

	// ES: Último intento sobre el líder previo por si recuperó conectividad y quórum.
	// EN: Final attempt on the previous leader in case it regained connectivity and quorum.
	if previousLeader != "" {
		if elected, _ := c.electLeaderLocked(previousLeader); elected {
			return c.proposeOnNodeLocked(c.leaderID, key, value)
		}
	}
	return WriteResult{}, ErrQuorumNotReached
}

// ES: Read balancea lecturas entre seguidores saludables alcanzables (Least-In-Flight + round-robin) con respaldo al líder.
// EN: Read load-balances reads across healthy reachable followers (Least-In-Flight + round-robin) with leader fallback.
func (c *Cluster) Read(key string) (ReadResult, bool, error) {
	// ES: Selecciona primero un seguidor elegible y recurre al líder si no hay seguidores disponibles.
	// EN: Pick an eligible follower first and fall back to the leader if no followers are available.
	c.mu.Lock()
	defer c.mu.Unlock()

	target := c.pickReadReplicaLocked(false)
	if target == nil {
		target = c.pickReadReplicaLocked(true)
	}
	if target == nil {
		return ReadResult{}, false, ErrNoHealthyNode
	}

	// ES: Contabiliza la lectura en vuelo sobre la réplica elegida y consulta su estado confirmado.
	// EN: Track the in-flight read on the selected replica and query its committed store.
	target.InFlight++
	val, exists := target.Store[key]
	target.InFlight--

	if !exists {
		return ReadResult{ServedBy: target.ID, Role: target.Role, Term: target.CurrentTerm}, false, nil
	}
	return ReadResult{
		Key:      key,
		Value:    val,
		ServedBy: target.ID,
		Role:     target.Role,
		Term:     target.CurrentTerm,
	}, true, nil
}

// ES: pickReadReplicaLocked escoge la réplica saludable no aislada con menor carga en vuelo avanzando el cursor circular.
// EN: pickReadReplicaLocked picks the non-isolated healthy replica with the lowest in-flight load while advancing the round-robin cursor.
func (c *Cluster) pickReadReplicaLocked(allowLeader bool) *ReplicaNode {
	n := len(c.order)
	bestIdx := -1
	for offset := range n {
		idx := (c.rrCursor + offset) % n
		id := c.order[idx]
		node := c.nodes[id]
		if !node.Healthy {
			continue
		}
		// ES: Evita leer de un nodo completamente aislado cuando existen otros miembros en el clúster.
		// EN: Avoid reading from a completely isolated node when other cluster members exist.
		if c.isNodeIsolatedLocked(id) {
			continue
		}
		if !allowLeader && node.Role == RoleLeader {
			continue
		}
		if bestIdx == -1 || node.InFlight < c.nodes[c.order[bestIdx]].InFlight {
			bestIdx = idx
		}
	}
	if bestIdx == -1 {
		// ES: Si solo sobrevive aislado el líder saludable y allowLeader es verdadero, permite respaldo de lectura.
		// EN: If only the healthy leader survives in isolation and allowLeader is true, permit read fallback.
		if allowLeader {
			for idx, id := range c.order {
				if c.nodes[id].Healthy && id == c.leaderID {
					bestIdx = idx
					break
				}
			}
		}
		if bestIdx == -1 {
			return nil
		}
	}
	c.rrCursor = (bestIdx + 1) % n
	return c.nodes[c.order[bestIdx]]
}

// ES: Status devuelve una instantánea completa e inmutable del estado de los tres nodos del clúster.
// EN: Status returns a complete, immutable snapshot of the state of all three cluster nodes.
func (c *Cluster) Status() ClusterStatus {
	// ES: Clona los datos confirmados y metadatos de cada nodo bajo exclusión mutua.
	// EN: Clone committed data and metadata for each node under mutual exclusion.
	c.mu.Lock()
	defer c.mu.Unlock()

	var currentTerm uint64
	outNodes := make([]NodeStatus, 0, len(c.order))
	for _, id := range c.order {
		n := c.nodes[id]
		if n.CurrentTerm > currentTerm {
			currentTerm = n.CurrentTerm
		}
		copiedStore := make(map[string]string, len(n.Store))
		maps.Copy(copiedStore, n.Store)
		outNodes = append(outNodes, NodeStatus{
			ID:            n.ID,
			Role:          n.Role,
			Term:          n.CurrentTerm,
			CommitIndex:   n.CommitIndex,
			LogLength:     len(n.Log),
			Healthy:       n.Healthy,
			Isolated:      c.isNodeIsolatedLocked(n.ID),
			CommittedData: copiedStore,
		})
	}

	return ClusterStatus{
		LeaderID:   c.leaderID,
		Term:       currentTerm,
		QuorumSize: c.quorumSize(),
		Nodes:      outNodes,
	}
}
