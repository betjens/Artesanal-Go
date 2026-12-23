package main

import (
	"errors"
	"sync"
)

// NodeRole identifica el papel actual de un nodo dentro del protocolo de consenso por terminos.
type NodeRole string

const (
	RoleFollower  NodeRole = "follower"
	RoleCandidate NodeRole = "candidate"
	RoleLeader    NodeRole = "leader"
)

var (
	// ErrNotLeader indica que se propuso una escritura sobre un nodo que no es el lider activo.
	ErrNotLeader = errors.New("target node is not the active leader")
	// ErrQuorumNotReached indica que la escritura o eleccion no alcanzo mayoria (>= 2 de 3 nodos).
	ErrQuorumNotReached = errors.New("majority quorum not reached")
	// ErrNoHealthyNode indica que ningun nodo saludable puede atender la lectura solicitada.
	ErrNoHealthyNode = errors.New("no healthy replica available")
	// ErrUnknownNode indica un identificador de nodo inexistente en la topologia.
	ErrUnknownNode = errors.New("unknown cluster node")
)

// LogEntry representa una mutacion clave-valor asociada al termino en que fue propuesta.
type LogEntry struct {
	Term  uint64 `json:"term"`
	Key   string `json:"key"`
	Value string `json:"value"`
}

// ReplicaNode modela el estado local de consenso y almacenamiento confirmado de un miembro del cluster.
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

func newReplicaNode(id string) *ReplicaNode {
	return &ReplicaNode{
		ID:          id,
		Role:        RoleFollower,
		CommitIndex: -1,
		Store:       make(map[string]string),
		Healthy:     true,
	}
}

func (n *ReplicaNode) lastLogIndexAndTerm() (int, uint64) {
	if len(n.Log) == 0 {
		return -1, 0
	}
	idx := len(n.Log) - 1
	return idx, n.Log[idx].Term
}

func (n *ReplicaNode) stepDownIfHigherTerm(remoteTerm uint64) {
	if remoteTerm > n.CurrentTerm {
		n.CurrentTerm = remoteTerm
		n.Role = RoleFollower
		n.VotedFor = ""
	}
}

func (n *ReplicaNode) rebuildCommittedStore() {
	clearMap := make(map[string]string, len(n.Store))
	for i := 0; i <= n.CommitIndex && i < len(n.Log); i++ {
		clearMap[n.Log[i].Key] = n.Log[i].Value
	}
	n.Store = clearMap
}

type voteRequest struct {
	term         uint64
	candidateID  string
	lastLogIndex int
	lastLogTerm  uint64
}

type voteResponse struct {
	term        uint64
	voteGranted bool
}

func (n *ReplicaNode) handleVoteRequest(req voteRequest) voteResponse {
	n.stepDownIfHigherTerm(req.term)
	if req.term < n.CurrentTerm {
		return voteResponse{term: n.CurrentTerm, voteGranted: false}
	}
	canVote := n.VotedFor == "" || n.VotedFor == req.candidateID
	myIdx, myTerm := n.lastLogIndexAndTerm()
	upToDate := req.lastLogTerm > myTerm || (req.lastLogTerm == myTerm && req.lastLogIndex >= myIdx)

	if canVote && upToDate {
		n.VotedFor = req.candidateID
		return voteResponse{term: n.CurrentTerm, voteGranted: true}
	}
	return voteResponse{term: n.CurrentTerm, voteGranted: false}
}

type appendRequest struct {
	term         uint64
	leaderID     string
	prevLogIndex int
	prevLogTerm  uint64
	entries      []LogEntry
	leaderCommit int
}

type appendResponse struct {
	term    uint64
	success bool
}

func (n *ReplicaNode) handleAppendEntries(req appendRequest) appendResponse {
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
				// Trunca entradas divergentes no confirmadas de un lider antiguo aislado.
				n.Log = append([]LogEntry(nil), n.Log[:pos]...)
				n.Log = append(n.Log, entry)
			}
		} else {
			n.Log = append(n.Log, entry)
		}
	}

	if req.leaderCommit > n.CommitIndex {
		lastIdx := len(n.Log) - 1
		if req.leaderCommit < lastIdx {
			n.CommitIndex = req.leaderCommit
		} else {
			n.CommitIndex = lastIdx
		}
	}
	n.rebuildCommittedStore()
	return appendResponse{term: n.CurrentTerm, success: true}
}

// NodeStatus describe el estado observable de un nodo para diagnostico y pruebas.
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

// ClusterStatus resume la topologia actual del cluster replicado de 3 nodos.
type ClusterStatus struct {
	LeaderID   string       `json:"leader_id"`
	Term       uint64       `json:"term"`
	QuorumSize int          `json:"quorum_size"`
	Nodes      []NodeStatus `json:"nodes"`
}

// WriteResult detalla el resultado confirmado por mayoria de una escritura.
type WriteResult struct {
	Key         string `json:"key"`
	Value       string `json:"value"`
	LeaderID    string `json:"leader_id"`
	Term        uint64 `json:"term"`
	CommitIndex int    `json:"commit_index"`
}

// ReadResult detalla el valor leido y el nodo seleccionado por el balanceador del cliente.
type ReadResult struct {
	Key      string   `json:"key"`
	Value    string   `json:"value"`
	ServedBy string   `json:"served_by"`
	Role     NodeRole `json:"role"`
	Term     uint64   `json:"term"`
}

// Cluster coordina un conjunto determinista de 3 nodos (n1, n2, n3) con quórum, failover y balanceo de lecturas.
type Cluster struct {
	mu       sync.Mutex
	order    []string
	nodes    map[string]*ReplicaNode
	blocked  map[string]map[string]bool
	leaderID string
	rrCursor int
}

// NewCluster inicializa los 3 nodos (n1, n2, n3) y elige a n1 como lider inicial en el termino 1.
func NewCluster() *Cluster {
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

func (c *Cluster) quorumSize() int {
	return len(c.order)/2 + 1
}

func (c *Cluster) canCommunicateLocked(a, b string) bool {
	na, okA := c.nodes[a]
	nb, okB := c.nodes[b]
	if !okA || !okB || !na.Healthy || !nb.Healthy {
		return false
	}
	return !c.blocked[a][b] && !c.blocked[b][a]
}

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

// IsolateNode corta todos los enlaces de red entre nodeID y los demas miembros del cluster.
func (c *Cluster) IsolateNode(nodeID string) error {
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

// ReconnectNode restaura la conectividad de red de nodeID y sincroniza el estado confirmado desde el lider vigente.
func (c *Cluster) ReconnectNode(nodeID string) error {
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

// HealAll elimina todas las particiones de red y converge a todos los miembros alcanzables.
func (c *Cluster) HealAll() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.blocked = make(map[string]map[string]bool)
	c.syncFromHighestLeaderLocked()
}

// SetNodeHealthy modifica la disponibilidad operativa simulada de un nodo individual.
func (c *Cluster) SetNodeHealthy(nodeID string, healthy bool) error {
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

// SetNodeInFlight permite simular carga en vuelo para verificar el picker Least-In-Flight en pruebas.
func (c *Cluster) SetNodeInFlight(nodeID string, inFlight int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	node, ok := c.nodes[nodeID]
	if !ok {
		return ErrUnknownNode
	}
	node.InFlight = inFlight
	return nil
}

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

// ElectLeader dispara una eleccion determinista con candidateID en term + 1 exigiendo mayoria (>= 2 de 3).
func (c *Cluster) ElectLeader(candidateID string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.nodes[candidateID]; !ok {
		return false, ErrUnknownNode
	}
	return c.electLeaderLocked(candidateID)
}

func (c *Cluster) electLeaderLocked(candidateID string) (bool, error) {
	cand := c.nodes[candidateID]
	if !cand.Healthy {
		return false, ErrQuorumNotReached
	}

	// Usamos el mayor termino conocido entre los pares alcanzables + 1 para garantizar progreso monotono.
	nextTerm := cand.CurrentTerm + 1
	for _, peerID := range c.order {
		if peerID != candidateID && c.canCommunicateLocked(candidateID, peerID) {
			if c.nodes[peerID].CurrentTerm+1 > nextTerm {
				nextTerm = c.nodes[peerID].CurrentTerm + 1
			}
		}
	}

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

	if cand.Role == RoleCandidate && votes >= c.quorumSize() {
		cand.Role = RoleLeader
		c.leaderID = cand.ID
		c.broadcastAppendLocked(cand.ID)
		return true, nil
	}
	cand.Role = RoleFollower
	return false, ErrQuorumNotReached
}

func (c *Cluster) broadcastAppendLocked(leaderID string) int {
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

// ProposeOnNode intenta replicar una escritura directamente desde nodeID sin failover automatico.
// Util para demostrar que un lider antiguo aislado en minoria NO puede confirmar escrituras.
func (c *Cluster) ProposeOnNode(nodeID, key, value string) (WriteResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.nodes[nodeID]; !ok {
		return WriteResult{}, ErrUnknownNode
	}
	return c.proposeOnNodeLocked(nodeID, key, value)
}

func (c *Cluster) proposeOnNodeLocked(nodeID, key, value string) (WriteResult, error) {
	leader := c.nodes[nodeID]
	if !leader.Healthy || leader.Role != RoleLeader {
		return WriteResult{}, ErrNotLeader
	}
	leader.Log = append(leader.Log, LogEntry{
		Term:  leader.CurrentTerm,
		Key:   key,
		Value: value,
	})

	acks := c.broadcastAppendLocked(nodeID)
	if leader.Role != RoleLeader || acks < c.quorumSize() {
		return WriteResult{}, ErrQuorumNotReached
	}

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

// Write actua como coordinador/cliente con descubrimiento y failover: envia la escritura al lider activo
// y, si este quedo aislado o caido, promueve eleccion en la mayoria restante antes de reintentar.
func (c *Cluster) Write(key, value string) (WriteResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.leaderID != "" {
		if res, err := c.proposeOnNodeLocked(c.leaderID, key, value); err == nil {
			return res, nil
		}
	}

	// El lider conocido fallo o quedo en minoria: intentamos elegir nuevo lider en la particion mayoritaria.
	previousLeader := c.leaderID
	for _, candidateID := range c.order {
		if candidateID == previousLeader {
			continue
		}
		if elected, _ := c.electLeaderLocked(candidateID); elected {
			return c.proposeOnNodeLocked(c.leaderID, key, value)
		}
	}
	// Ultimo intento por si el propio previousLeader recupero quórum.
	if previousLeader != "" {
		if elected, _ := c.electLeaderLocked(previousLeader); elected {
			return c.proposeOnNodeLocked(c.leaderID, key, value)
		}
	}
	return WriteResult{}, ErrQuorumNotReached
}

// Read balancea lecturas entre seguidores saludables alcanzables (Least-In-Flight + round-robin) con fallback al lider.
func (c *Cluster) Read(key string) (ReadResult, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	target := c.pickReadReplicaLocked(false)
	if target == nil {
		target = c.pickReadReplicaLocked(true)
	}
	if target == nil {
		return ReadResult{}, false, ErrNoHealthyNode
	}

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

func (c *Cluster) pickReadReplicaLocked(allowLeader bool) *ReplicaNode {
	n := len(c.order)
	bestIdx := -1
	for offset := 0; offset < n; offset++ {
		idx := (c.rrCursor + offset) % n
		id := c.order[idx]
		node := c.nodes[id]
		if !node.Healthy {
			continue
		}
		// Evita leer de un seguidor/lider completamente aislado cuando existen otros nodos en el cluster.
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
		// Si un unico nodo sano sobrevive aislado y allowLeader=true, permite fallback solo si es lider o unica replica.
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

// Status devuelve una instantanea completa e inmutable del estado de los 3 nodos del cluster.
func (c *Cluster) Status() ClusterStatus {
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
		for k, v := range n.Store {
			copiedStore[k] = v
		}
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
