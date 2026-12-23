package main

import (
	"errors"
	"fmt"
)

// Role representa los tres estados posibles de un nodo en la maquina de estados de Raft.
type Role string

const (
	RoleFollower  Role = "follower"
	RoleCandidate Role = "candidate"
	RoleLeader    Role = "leader"
)

// ErrNotLeader indica que una propuesta llego a un nodo que no ostenta el liderazgo.
var ErrNotLeader = errors.New("node is not the leader")

// LogEntry almacena el termino en que fue propuesta la entrada y el comando replicado.
type LogEntry struct {
	Term    uint64
	Command string
}

// VoteRequest modela el RPC RequestVote de Raft (§5.2 y §5.4.1).
type VoteRequest struct {
	Term         uint64
	CandidateID  string
	LastLogIndex int
	LastLogTerm  uint64
}

// VoteResponse devuelve el termino del votante y si otorgo su voto.
type VoteResponse struct {
	Term        uint64
	VoteGranted bool
}

// AppendRequest modela el RPC AppendEntries / Heartbeat de Raft (§5.3).
type AppendRequest struct {
	Term         uint64
	LeaderID     string
	PrevLogIndex int
	PrevLogTerm  uint64
	Entries      []LogEntry
	LeaderCommit int
}

// AppendResponse informa exito o rechazo de consistencia de log junto al termino actual del seguidor.
type AppendResponse struct {
	Term    uint64
	Success bool
}

// RaftNode implementa el nucleo determinista de eleccion y replicacion de Raft sin goroutines ni sleeps.
type RaftNode struct {
	ID          string
	Role        Role
	CurrentTerm uint64
	VotedFor    string
	Log         []LogEntry // 0-indexed; -1 significa log vacio
	CommitIndex int        // -1 significa ninguna entrada confirmada aun
}

// NewRaftNode crea un nodo inicializado como Follower en el termino 0.
func NewRaftNode(id string) *RaftNode {
	return &RaftNode{
		ID:          id,
		Role:        RoleFollower,
		CommitIndex: -1,
	}
}

func (node *RaftNode) lastIndexAndTerm() (int, uint64) {
	if len(node.Log) == 0 {
		return -1, 0
	}
	idx := len(node.Log) - 1
	return idx, node.Log[idx].Term
}

func (node *RaftNode) stepDownIfHigherTerm(remoteTerm uint64) {
	if remoteTerm > node.CurrentTerm {
		node.CurrentTerm = remoteTerm
		node.Role = RoleFollower
		node.VotedFor = ""
	}
}

// HandleVoteRequest aplica las dos invariantes de votacion de Raft: un voto por termino y log al menos tan actualizado.
func (node *RaftNode) HandleVoteRequest(req VoteRequest) VoteResponse {
	node.stepDownIfHigherTerm(req.Term)
	if req.Term < node.CurrentTerm {
		return VoteResponse{Term: node.CurrentTerm, VoteGranted: false}
	}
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

// HandleAppendEntries valida consistencia en PrevLogIndex, trunca sufijos divergentes y avanza CommitIndex.
func (node *RaftNode) HandleAppendEntries(req AppendRequest) AppendResponse {
	node.stepDownIfHigherTerm(req.Term)
	if req.Term < node.CurrentTerm {
		return AppendResponse{Term: node.CurrentTerm, Success: false}
	}
	node.Role = RoleFollower

	if req.PrevLogIndex >= 0 {
		if req.PrevLogIndex >= len(node.Log) || node.Log[req.PrevLogIndex].Term != req.PrevLogTerm {
			return AppendResponse{Term: node.CurrentTerm, Success: false}
		}
	}

	insertAt := req.PrevLogIndex + 1
	for i, entry := range req.Entries {
		pos := insertAt + i
		if pos < len(node.Log) {
			if node.Log[pos].Term != entry.Term {
				node.Log = node.Log[:pos] // Trunca entradas no confirmadas de un lider aislado anterior.
				node.Log = append(node.Log, entry)
			}
		} else {
			node.Log = append(node.Log, entry)
		}
	}

	if req.LeaderCommit > node.CommitIndex {
		lastNew := len(node.Log) - 1
		if req.LeaderCommit < lastNew {
			node.CommitIndex = req.LeaderCommit
		} else {
			node.CommitIndex = lastNew
		}
	}
	return AppendResponse{Term: node.CurrentTerm, Success: true}
}

// CommittedCommands devuelve una copia de los comandos confirmados hasta CommitIndex inclusive.
func (node *RaftNode) CommittedCommands() []string {
	if node.CommitIndex < 0 {
		return nil
	}
	out := make([]string, 0, node.CommitIndex+1)
	for i := 0; i <= node.CommitIndex && i < len(node.Log); i++ {
		out = append(out, node.Log[i].Command)
	}
	return out
}

// FakeCluster simula una red determinista entre nodos Raft con soporte para particiones de red controladas.
type FakeCluster struct {
	nodes   map[string]*RaftNode
	order   []string
	blocked map[string]map[string]bool
}

// NewFakeCluster construye un cluster de N nodos completamente conectados inicialmente.
func NewFakeCluster(ids ...string) *FakeCluster {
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

// Isolate corta bidireccionalmente los enlaces de red entre `isolatedID` y el resto del cluster.
func (c *FakeCluster) Isolate(isolatedID string) {
	for _, peer := range c.order {
		if peer == isolatedID {
			continue
		}
		c.setBlocked(isolatedID, peer, true)
		c.setBlocked(peer, isolatedID, true)
	}
}

// HealAll restaura la conectividad completa entre todos los miembros del cluster.
func (c *FakeCluster) HealAll() {
	c.blocked = make(map[string]map[string]bool)
}

func (c *FakeCluster) setBlocked(a, b string, cut bool) {
	if c.blocked[a] == nil {
		c.blocked[a] = make(map[string]bool)
	}
	c.blocked[a][b] = cut
}

func (c *FakeCluster) canReach(from, to string) bool {
	return !c.blocked[from][to]
}

// TriggerElection hace que candidateID inicie una eleccion en `CurrentTerm + 1` sobre la red fake.
func (c *FakeCluster) TriggerElection(candidateID string) bool {
	cand := c.nodes[candidateID]
	cand.CurrentTerm++
	cand.Role = RoleCandidate
	cand.VotedFor = cand.ID
	votes := 1
	lastIdx, lastTerm := cand.lastIndexAndTerm()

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

	if cand.Role == RoleCandidate && votes >= len(c.order)/2+1 {
		cand.Role = RoleLeader
		c.BroadcastAppend(cand.ID)
		return true
	}
	return false
}

// Propose agrega un comando al lider y lo replica; devuelve true solo si alcanza quórum de confirmacion.
func (c *FakeCluster) Propose(leaderID, command string) (bool, error) {
	leader := c.nodes[leaderID]
	if leader.Role != RoleLeader {
		return false, ErrNotLeader
	}
	leader.Log = append(leader.Log, LogEntry{Term: leader.CurrentTerm, Command: command})
	acks := c.BroadcastAppend(leaderID)
	if leader.Role != RoleLeader || acks < len(c.order)/2+1 {
		return false, nil
	}
	leader.CommitIndex = len(leader.Log) - 1
	// Difundir el nuevo CommitIndex a los seguidores alcanzables.
	c.BroadcastAppend(leaderID)
	return true, nil
}

// BroadcastAppend envia AppendEntries desde leaderID a todos los pares alcanzables.
func (c *FakeCluster) BroadcastAppend(leaderID string) int {
	leader := c.nodes[leaderID]
	if leader.Role != RoleLeader {
		return 0
	}
	acks := 1
	for _, peerID := range c.order {
		if peerID == leaderID || !c.canReach(leaderID, peerID) {
			continue
		}
		// Sincronizamos retrocediendo PrevLogIndex hasta encontrar el prefijo comun (backtracking de Raft).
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

func main() {
	cluster := NewFakeCluster("n1", "n2", "n3")
	elected := cluster.TriggerElection("n1")
	committed, _ := cluster.Propose("n1", "set k=v1")
	fmt.Printf("leader-n1=%t committed=%t n3-log=%v\n",
		elected, committed, cluster.nodes["n3"].CommittedCommands())
}
