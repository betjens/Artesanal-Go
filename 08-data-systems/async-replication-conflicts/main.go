// ES: Paquete main que modela replicacion asincrona lider-seguidor (Read-Your-Writes) y vectores de version para conflictos concurrentes.
// EN: Package main modeling asynchronous leader-follower replication (Read-Your-Writes) and version vectors for concurrent conflicts.
package main

import (
	"fmt"
	"maps"
)

// ES: logMutation representa una entrada pendiente en el flujo de replicacion hacia el seguidor.
// EN: logMutation represents a pending entry in the replication stream toward the follower.
type logMutation struct {
	lsn   uint64
	key   string
	value string
}

// ES: AsyncPrimaryFollower modela replicacion lider-seguidor asincrona con cola explicita de retraso (lag).
// EN: AsyncPrimaryFollower models asynchronous leader-follower replication with an explicit replication lag queue.
type AsyncPrimaryFollower struct {
	leaderLSN   uint64
	followerLSN uint64
	leaderData  map[string]string
	replicaData map[string]string
	pendingLog  []logMutation
}

// ES: NewAsyncPrimaryFollower inicializa un lider y una replica seguidora vacios.
// EN: NewAsyncPrimaryFollower initializes an empty leader and follower replica.
func NewAsyncPrimaryFollower() *AsyncPrimaryFollower {
	return &AsyncPrimaryFollower{
		leaderData:  make(map[string]string),
		replicaData: make(map[string]string),
	}
}

// ES: WriteLeader aplica la escritura inmediatamente en el lider, encola la mutacion para la replica y devuelve su LSN.
// EN: WriteLeader applies the write immediately on the leader, queues the mutation for the replica, and returns its LSN.
func (cluster *AsyncPrimaryFollower) WriteLeader(key, value string) uint64 {
	// ES: Incrementamos el LSN monotonico del lider y encolamos el cambio para replicacion asincrona.
	// EN: Increment the leader's monotonic LSN and enqueue the change for asynchronous replication.
	cluster.leaderLSN++
	cluster.leaderData[key] = value
	cluster.pendingLog = append(cluster.pendingLog, logMutation{
		lsn:   cluster.leaderLSN,
		key:   key,
		value: value,
	})
	return cluster.leaderLSN
}

// ES: AdvanceFollower aplica hasta steps mutaciones pendientes, simulando el progreso asincrono del seguidor.
// EN: AdvanceFollower applies up to steps pending mutations, simulating asynchronous follower catch-up.
func (cluster *AsyncPrimaryFollower) AdvanceFollower(steps int) {
	for i := 0; i < steps && len(cluster.pendingLog) > 0; i++ {
		next := cluster.pendingLog[0]
		cluster.pendingLog = cluster.pendingLog[1:]
		cluster.replicaData[next.key] = next.value
		cluster.followerLSN = next.lsn
	}
}

// ES: ReadFollowerEventual lee directamente del seguidor, pudiendo devolver datos obsoletos si followerLSN < leaderLSN.
// EN: ReadFollowerEventual reads directly from the follower, potentially returning stale data if followerLSN < leaderLSN.
func (cluster *AsyncPrimaryFollower) ReadFollowerEventual(key string) (string, bool) {
	v, ok := cluster.replicaData[key]
	return v, ok
}

// ES: ReadConsistent garantiza Read-Your-Writes enrutando al lider si el seguidor aun no alcanzo minLSN.
// EN: ReadConsistent guarantees Read-Your-Writes by routing to the leader if the follower has not reached minLSN yet.
func (cluster *AsyncPrimaryFollower) ReadConsistent(key string, minLSN uint64) (string, bool, string) {
	// ES: Verificamos la marca de agua del seguidor contra el token causal minLSN del cliente.
	// EN: Check the follower's watermark against the client's causal minLSN token.
	if cluster.followerLSN >= minLSN {
		v, ok := cluster.replicaData[key]
		return v, ok, "follower"
	}
	v, ok := cluster.leaderData[key]
	return v, ok, "leader"
}

// ES: VersionVector rastrea causalidad por nodo en topologias de replicacion multi-lider o sin lider.
// EN: VersionVector tracks per-node causality in multi-leader or leaderless replication topologies.
type VersionVector map[string]uint64

// ES: Clone crea una copia independiente del vector de versiones.
// EN: Clone creates an independent copy of the version vector.
func (vv VersionVector) Clone() VersionVector {
	out := make(VersionVector, len(vv))
	maps.Copy(out, vv)
	return out
}

// ES: Increment registra una nueva escritura originada en nodeID partiendo del contexto causal conocido.
// EN: Increment records a new write originating at nodeID starting from the known causal context.
func (vv VersionVector) Increment(nodeID string) VersionVector {
	next := vv.Clone()
	next[nodeID]++
	return next
}

// ES: CompareVersionVectors determina la relacion causal entre a y b: before, after, equal o concurrent.
// EN: CompareVersionVectors determines the causal relationship between a and b: before, after, equal, or concurrent.
func CompareVersionVectors(a, b VersionVector) string {
	// ES: Reunimos la union de todos los nodos presentes en ambos vectores causales.
	// EN: Collect the union of all nodes present across both causal vectors.
	aGreater, bGreater := false, false
	seen := make(map[string]struct{}, len(a)+len(b))
	for k := range a {
		seen[k] = struct{}{}
	}
	for k := range b {
		seen[k] = struct{}{}
	}
	// ES: Comparamos contadores componente a componente para detectar dominancia o divergencia.
	// EN: Compare counters component by component to detect dominance or concurrent divergence.
	for node := range seen {
		va, vb := a[node], b[node]
		if va > vb {
			aGreater = true
		} else if vb > va {
			bGreater = true
		}
	}
	switch {
	case !aGreater && !bGreater:
		return "equal"
	case aGreater && !bGreater:
		return "after"
	case !aGreater && bGreater:
		return "before"
	default:
		return "concurrent"
	}
}

// ES: MergeSiblings resuelve hermanos concurrentes preservando ambos valores y fusionando sus vectores causales.
// EN: MergeSiblings resolves concurrent siblings by preserving both values and merging their causal vectors.
func MergeSiblings(valA string, vvA VersionVector, valB string, vvB VersionVector) (string, VersionVector) {
	// ES: Calculamos el maximo punto a punto para construir el vector de versiones fusionado.
	// EN: Compute the pointwise maximum to build the merged version vector.
	merged := vvA.Clone()
	for node, countB := range vvB {
		if countB > merged[node] {
			merged[node] = countB
		}
	}
	// ES: Si hay orden causal prevalece el mas reciente; si son concurrentes, combinamos deterministicamente.
	// EN: If causally ordered, keep the newer value; if concurrent, combine both values deterministically.
	switch CompareVersionVectors(vvA, vvB) {
	case "after", "equal":
		return valA, merged
	case "before":
		return valB, merged
	default:
		if valA <= valB {
			return valA + "+" + valB, merged
		}
		return valB + "+" + valA, merged
	}
}

// ES: main demuestra lecturas Read-Your-Writes ante lag de replicacion y fusion de conflictos con vectores de version.
// EN: main demonstrates Read-Your-Writes under replication lag and conflict merging using version vectors.
func main() {
	// ES: Escribimos en el lider y contrastamos lectura eventual frente a lectura consistente con minLSN.
	// EN: Write to the leader and contrast eventual follower read against consistent minLSN read.
	cluster := NewAsyncPrimaryFollower()
	lsn := cluster.WriteLeader("profile:ada", "Architect")
	_, staleFound := cluster.ReadFollowerEventual("profile:ada")
	val, _, source := cluster.ReadConsistent("profile:ada", lsn)

	// ES: Simulamos ediciones concurrentes en dos regiones y fusionamos ambos valores hermanos.
	// EN: Simulate concurrent edits across two regions and merge both sibling values.
	base := VersionVector{"eu": 1}
	euEdit := base.Increment("eu")
	usEdit := base.Increment("us")
	relation := CompareVersionVectors(euEdit, usEdit)
	mergedVal, _ := MergeSiblings("milk", euEdit, "coffee", usEdit)

	fmt.Printf("stale-found=%t ryw=(%s from %s) relation=%s merged=%s\n",
		staleFound, val, source, relation, mergedVal)
}
