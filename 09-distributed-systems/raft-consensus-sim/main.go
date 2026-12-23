// ES: Paquete main que simula de forma determinista eleccion de lider, replicacion de log y particiones de red en Raft.
// EN: Package main deterministically simulating leader election, log replication, and network partitions in Raft.
package main

import (
	"errors"
	"fmt"
)

// ES: Role representa los tres estados posibles de un nodo dentro de la maquina de estados de Raft.
// EN: Role represents the three possible states of a node within the Raft state machine.
type Role string

const (
	// ES: RoleFollower identifica a un nodo pasivo que replica entradas del lider o vota en elecciones.
	// EN: RoleFollower identifies a passive node that replicates leader entries or votes in elections.
	RoleFollower Role = "follower"
	// ES: RoleCandidate identifica a un nodo que inicio un nuevo termino para solicitar votos de mayoria.
	// EN: RoleCandidate identifies a node that incremented its term to campaign for majority votes.
	RoleCandidate Role = "candidate"
	// ES: RoleLeader identifica al unico nodo autorizado en su termino para aceptar propuestas y emitir AppendEntries.
	// EN: RoleLeader identifies the sole node authorized in its term to accept proposals and broadcast AppendEntries.
	RoleLeader Role = "leader"
)

// ES: ErrNotLeader indica que se intento proponer un comando en un nodo que no es lider.
// EN: ErrNotLeader indicates that a command proposal arrived at a node that is not the leader.
var ErrNotLeader = errors.New("node is not the leader")

// ES: LogEntry almacena el termino del lider que propuso la entrada junto con el comando replicado.
// EN: LogEntry stores the term of the leader that proposed the entry alongside the replicated command.
type LogEntry struct {
	Term    uint64
	Command string
}

// ES: VoteRequest modela los argumentos del RPC RequestVote de Raft (secciones 5.2 y 5.4.1).
// EN: VoteRequest models the arguments of Raft's RequestVote RPC (sections 5.2 and 5.4.1).
type VoteRequest struct {
	Term         uint64
	CandidateID  string
	LastLogIndex int
	LastLogTerm  uint64
}

// ES: VoteResponse contiene el termino actual del votante y si concedio el voto al candidato.
// EN: VoteResponse holds the voter's current term and whether it granted its vote to the candidate.
type VoteResponse struct {
	Term        uint64
	VoteGranted bool
}

// ES: AppendRequest modela los argumentos del RPC AppendEntries / Heartbeat de Raft (seccion 5.3).
// EN: AppendRequest models the arguments of Raft's AppendEntries / Heartbeat RPC (section 5.3).
type AppendRequest struct {
	Term         uint64
	LeaderID     string
	PrevLogIndex int
	PrevLogTerm  uint64
	Entries      []LogEntry
	LeaderCommit int
}

// ES: AppendResponse informa si el seguidor acepto las entradas y cual es su termino actual.
// EN: AppendResponse reports whether the follower accepted the entries along with its current term.
type AppendResponse struct {
	Term    uint64
	Success bool
}

// ES: RaftNode implementa el nucleo determinista de votacion, replicacion y confirmacion de Raft en memoria.
// EN: RaftNode implements Raft's deterministic in-memory voting, log replication, and commit state machine.
type RaftNode struct {
	ID          string
	Role        Role
	CurrentTerm uint64
	VotedFor    string
	// ES: Log es 0-indexed; un indice -1 representa un log vacio.
	// EN: Log is 0-indexed; an index of -1 represents an empty log.
	Log []LogEntry
	// ES: CommitIndex vale -1 cuando aun no se ha confirmado ninguna entrada.
	// EN: CommitIndex equals -1 when no log entry has been committed yet.
	CommitIndex int
}

// ES: NewRaftNode inicializa un nodo Raft como seguidor en el termino 0 sin entradas confirmadas.
// EN: NewRaftNode initializes a Raft node as a follower at term 0 with no committed entries.
func NewRaftNode(id string) *RaftNode {
	return &RaftNode{
		ID:          id,
		Role:        RoleFollower,
		CommitIndex: -1,
	}
}

// ES: lastIndexAndTerm devuelve el indice y termino de la ultima entrada del log local, o (-1, 0) si esta vacio.
// EN: lastIndexAndTerm returns the index and term of the last local log entry, or (-1, 0) when empty.
func (node *RaftNode) lastIndexAndTerm() (int, uint64) {
	if len(node.Log) == 0 {
		return -1, 0
	}
	idx := len(node.Log) - 1
	return idx, node.Log[idx].Term
}

// ES: stepDownIfHigherTerm actualiza CurrentTerm y degrada el nodo a Follower si descubre un termino superior.
// EN: stepDownIfHigherTerm updates CurrentTerm and steps the node down to Follower upon seeing a higher term.
func (node *RaftNode) stepDownIfHigherTerm(remoteTerm uint64) {
	if remoteTerm > node.CurrentTerm {
		node.CurrentTerm = remoteTerm
		node.Role = RoleFollower
		node.VotedFor = ""
	}
}

// ES: HandleVoteRequest verifica unicidad de voto por termino y la restriccion de completitud del log del candidato.
// EN: HandleVoteRequest enforces at-most-one vote per term and the candidate log up-to-dateness safety check.
func (node *RaftNode) HandleVoteRequest(req VoteRequest) VoteResponse {
	// ES: Si el candidato trae un termino mayor cedemos rol; si es menor rechazamos de inmediato.
	// EN: Step down if the candidate carries a higher term; reject immediately if its term is stale.
	node.stepDownIfHigherTerm(req.Term)
	if req.Term < node.CurrentTerm {
		return VoteResponse{Term: node.CurrentTerm, VoteGranted: false}
	}
	// ES: Comprobamos disponibilidad del voto y que el log del candidato sea al menos tan reciente como el propio.
	// EN: Check vote availability and verify the candidate's log is at least as up-to-date as ours.
	canVote := node.VotedFor == "" || node.VotedFor == req.CandidateID
	myLastIdx, myLastTerm := node.lastIndexAndTerm()
	candidateUpToDate := req.LastLogTerm > myLastTerm ||
		(req.LastLogTerm == myLastTerm && req.LastLogIndex >= myLastIdx)

	if canVote && candidateUpToDate {
		node.VotedFor = req.CandidateID
		return VoteResponse{Term: node.CurrentTerm, VoteGranted: true}
	}
	return VoteResponse{Term: node.CurrentTerm, VoteGranted: false}
}

// ES: HandleAppendEntries verifica coincidencia en PrevLogIndex, trunca sufijos en conflicto y avanza CommitIndex.
// EN: HandleAppendEntries verifies PrevLogIndex matching, truncates conflicting suffixes, and advances CommitIndex.
func (node *RaftNode) HandleAppendEntries(req AppendRequest) AppendResponse {
	// ES: Validamos el termino del lider y reconocemos su autoridad pasando a RoleFollower.
	// EN: Validate the leader's term and acknowledge its authority by transitioning to RoleFollower.
	node.stepDownIfHigherTerm(req.Term)
	if req.Term < node.CurrentTerm {
		return AppendResponse{Term: node.CurrentTerm, Success: false}
	}
	node.Role = RoleFollower

	// ES: Propiedad Log Matching: exigimos que la entrada en PrevLogIndex exista y coincida en Term.
	// EN: Log Matching property: require the entry at PrevLogIndex to exist and match PrevLogTerm.
	if req.PrevLogIndex >= 0 {
		if req.PrevLogIndex >= len(node.Log) || node.Log[req.PrevLogIndex].Term != req.PrevLogTerm {
			return AppendResponse{Term: node.CurrentTerm, Success: false}
		}
	}

	// ES: Anexamos entradas nuevas truncando cualquier sufijo no confirmado de un lider anterior en conflicto.
	// EN: Append new entries while truncating any uncommitted conflicting suffix from a prior isolated leader.
	insertAt := req.PrevLogIndex + 1
	for i, entry := range req.Entries {
		pos := insertAt + i
		if pos < len(node.Log) {
			if node.Log[pos].Term != entry.Term {
				node.Log = node.Log[:pos]
				node.Log = append(node.Log, entry)
			}
		} else {
			node.Log = append(node.Log, entry)
		}
	}

	// ES: Avanzamos CommitIndex hasta el minimo entre LeaderCommit y el final del log local.
	// EN: Advance CommitIndex up to the minimum of LeaderCommit and the local log's last index.
	if req.LeaderCommit > node.CommitIndex {
		lastNew := len(node.Log) - 1
		node.CommitIndex = min(req.LeaderCommit, lastNew)
	}
	return AppendResponse{Term: node.CurrentTerm, Success: true}
}

// ES: CommittedCommands devuelve en orden todos los comandos confirmados hasta CommitIndex inclusive.
// EN: CommittedCommands returns in order all commands committed up to CommitIndex inclusive.
func (node *RaftNode) CommittedCommands() []string {
	if node.CommitIndex < 0 {
		return nil
	}
	// ES: Copiamos los comandos confirmados sin exponer entradas aun no confirmadas.
	// EN: Copy committed commands without exposing uncommitted tail entries.
	out := make([]string, 0, node.CommitIndex+1)
	for i := 0; i <= node.CommitIndex && i < len(node.Log); i++ {
		out = append(out, node.Log[i].Command)
	}
	return out
}

// ES: FakeCluster simula una red determinista en memoria entre nodos Raft permitiendo inyectar particiones.
// EN: FakeCluster simulates a deterministic in-memory network across Raft nodes with controllable partitions.
type FakeCluster struct {
	nodes   map[string]*RaftNode
	order   []string
	blocked map[string]map[string]bool
}

// ES: NewFakeCluster construye un cluster Raft completamente conectado con los identificadores dados.
// EN: NewFakeCluster constructs a fully connected Raft cluster with the provided node IDs.
func NewFakeCluster(ids ...string) *FakeCluster {
	// ES: Inicializamos el mapa de nodos y la matriz de enlaces bloqueados vacia.
	// EN: Initialize the node map and an empty blocked-link matrix.
	c := &FakeCluster{
		nodes:   make(map[string]*RaftNode, len(ids)),
		order:   ids,
		blocked: make(map[string]map[string]bool),
	}
	for _, id := range ids {
		c.nodes[id] = NewRaftNode(id)
	}
	return c
}

// ES: Isolate corta bidireccionalmente la comunicacion de red entre isolatedID y todos los demas nodos.
// EN: Isolate bidirectionally severs network communication between isolatedID and all remaining nodes.
func (c *FakeCluster) Isolate(isolatedID string) {
	for _, peer := range c.order {
		if peer == isolatedID {
			continue
		}
		c.setBlocked(isolatedID, peer, true)
		c.setBlocked(peer, isolatedID, true)
	}
}

// ES: HealAll elimina todos los bloqueos de red restaurando conectividad total en el cluster.
// EN: HealAll clears all network link blocks restoring full cluster connectivity.
func (c *FakeCluster) HealAll() {
	c.blocked = make(map[string]map[string]bool)
}

// ES: setBlocked marca o desmarca el bloqueo unidireccional desde el nodo a hacia el nodo b.
// EN: setBlocked sets or clears a unidirectional link block from node a to node b.
func (c *FakeCluster) setBlocked(a, b string, cut bool) {
	if c.blocked[a] == nil {
		c.blocked[a] = make(map[string]bool)
	}
	c.blocked[a][b] = cut
}

// ES: canReach informa si los paquetes enviados desde from pueden llegar actualmente a to.
// EN: canReach reports whether messages sent from node from can currently reach node to.
func (c *FakeCluster) canReach(from, to string) bool {
	return !c.blocked[from][to]
}

// ES: TriggerElection inicia una eleccion en CurrentTerm+1 para candidateID y devuelve true si logra mayoria.
// EN: TriggerElection starts an election at CurrentTerm+1 for candidateID and returns true if it wins a majority.
func (c *FakeCluster) TriggerElection(candidateID string) bool {
	// ES: El candidato incrementa su termino, pasa a RoleCandidate y vota por si mismo.
	// EN: The candidate increments its term, transitions to RoleCandidate, and votes for itself.
	cand := c.nodes[candidateID]
	cand.CurrentTerm++
	cand.Role = RoleCandidate
	cand.VotedFor = cand.ID
	votes := 1
	lastIdx, lastTerm := cand.lastIndexAndTerm()

	// ES: Solicitamos votos a cada par alcanzable en la topologia actual.
	// EN: Request votes from every reachable peer in the current network topology.
	req := VoteRequest{
		Term:         cand.CurrentTerm,
		CandidateID:  cand.ID,
		LastLogIndex: lastIdx,
		LastLogTerm:  lastTerm,
	}
	for _, peerID := range c.order {
		if peerID == cand.ID || !c.canReach(cand.ID, peerID) {
			continue
		}
		resp := c.nodes[peerID].HandleVoteRequest(req)
		if resp.Term > cand.CurrentTerm {
			cand.stepDownIfHigherTerm(resp.Term)
			return false
		}
		if resp.VoteGranted {
			votes++
		}
	}

	// ES: Al reunir quorum de votos nos proclamamos lider y enviamos el heartbeat inicial.
	// EN: Upon gathering a quorum of votes, become leader and broadcast the initial heartbeat.
	if cand.Role == RoleCandidate && votes >= len(c.order)/2+1 {
		cand.Role = RoleLeader
		c.BroadcastAppend(cand.ID)
		return true
	}
	return false
}

// ES: Propose agrega un comando al log del lider y avanza CommitIndex solo si logra replicarse en mayoria.
// EN: Propose appends a command to the leader's log and advances CommitIndex only if replicated to a majority.
func (c *FakeCluster) Propose(leaderID, command string) (bool, error) {
	// ES: Verificamos que el nodo sea lider, anexamos localmente y difundimos AppendEntries.
	// EN: Verify leadership, append locally to the leader's log, and broadcast AppendEntries.
	leader := c.nodes[leaderID]
	if leader.Role != RoleLeader {
		return false, ErrNotLeader
	}
	leader.Log = append(leader.Log, LogEntry{Term: leader.CurrentTerm, Command: command})
	acks := c.BroadcastAppend(leaderID)
	if leader.Role != RoleLeader || acks < len(c.order)/2+1 {
		return false, nil
	}
	// ES: Una vez alcanzada la mayoria, confirmamos la entrada y propagamos el nuevo CommitIndex.
	// EN: Once a majority acknowledges the entry, advance CommitIndex and propagate it to followers.
	leader.CommitIndex = len(leader.Log) - 1
	c.BroadcastAppend(leaderID)
	return true, nil
}

// ES: BroadcastAppend sincroniza el log de leaderID con todos los seguidores alcanzables mediante backtracking de PrevLogIndex.
// EN: BroadcastAppend synchronizes leaderID's log across all reachable followers via PrevLogIndex backtracking.
func (c *FakeCluster) BroadcastAppend(leaderID string) int {
	leader := c.nodes[leaderID]
	if leader.Role != RoleLeader {
		return 0
	}
	acks := 1
	// ES: Para cada seguidor alcanzable retrocedemos PrevLogIndex hasta hallar el prefijo comun.
	// EN: For each reachable follower, decrement PrevLogIndex backward until finding the matching prefix.
	for _, peerID := range c.order {
		if peerID == leaderID || !c.canReach(leaderID, peerID) {
			continue
		}
		peer := c.nodes[peerID]
		for prev := len(leader.Log) - 1; prev >= -1; prev-- {
			var prevTerm uint64
			if prev >= 0 {
				prevTerm = leader.Log[prev].Term
			}
			entries := append([]LogEntry(nil), leader.Log[prev+1:]...)
			resp := peer.HandleAppendEntries(AppendRequest{
				Term:         leader.CurrentTerm,
				LeaderID:     leader.ID,
				PrevLogIndex: prev,
				PrevLogTerm:  prevTerm,
				Entries:      entries,
				LeaderCommit: leader.CommitIndex,
			})
			// ES: Si un par informa un termino superior, el lider cede el rol inmediatamente.
			// EN: If a peer reports a higher term, the leader immediately steps down.
			if resp.Term > leader.CurrentTerm {
				leader.stepDownIfHigherTerm(resp.Term)
				return acks
			}
			if resp.Success {
				acks++
				break
			}
		}
	}
	return acks
}

// ES: main crea un cluster Raft de 3 nodos, elige lider a n1 y replica un comando confirmado hasta n3.
// EN: main creates a 3-node Raft cluster, elects n1 as leader, and replicates a committed command to n3.
func main() {
	// ES: Ejecutamos eleccion y propuesta verificando convergencia del log confirmado en los seguidores.
	// EN: Run leader election and command proposal verifying committed log convergence on followers.
	cluster := NewFakeCluster("n1", "n2", "n3")
	elected := cluster.TriggerElection("n1")
	committed, _ := cluster.Propose("n1", "set k=v1")
	fmt.Printf("leader-n1=%t committed=%t n3-log=%v\n",
		elected, committed, cluster.nodes["n3"].CommittedCommands())
}
