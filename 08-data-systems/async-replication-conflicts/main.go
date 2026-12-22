package main

import (
	"fmt"
)

type logMutation struct {
	lsn   uint64
	key   string
	value string
}

// AsyncPrimaryFollower modela replicacion lider-seguidor asincrona con cola de replicacion explicita (lag).
type AsyncPrimaryFollower struct {
	leaderLSN   uint64
	followerLSN uint64
	leaderData  map[string]string
	replicaData map[string]string
	pendingLog  []logMutation
}

// NewAsyncPrimaryFollower inicializa un lider y un seguidor vacios.
func NewAsyncPrimaryFollower() *AsyncPrimaryFollower {
	return &AsyncPrimaryFollower{
		leaderData:  make(map[string]string),
		replicaData: make(map[string]string),
	}
}

// WriteLeader aplica el cambio inmediatamente en el lider, encola la mutacion para la replica y devuelve su LSN.
func (cluster *AsyncPrimaryFollower) WriteLeader(key, value string) uint64 {
	cluster.leaderLSN++
	cluster.leaderData[key] = value
	cluster.pendingLog = append(cluster.pendingLog, logMutation{
		lsn:   cluster.leaderLSN,
		key:   key,
		value: value,
	})
	return cluster.leaderLSN
}

// AdvanceFollower aplica hasta `steps` mutaciones pendientes, simulando el avance asincrono de la replica.
func (cluster *AsyncPrimaryFollower) AdvanceFollower(steps int) {
	for i := 0; i < steps && len(cluster.pendingLog) > 0; i++ {
		next := cluster.pendingLog[0]
		cluster.pendingLog = cluster.pendingLog[1:]
		cluster.replicaData[next.key] = next.value
		cluster.followerLSN = next.lsn
	}
}

// ReadFollowerEventual lee directamente del seguidor (puede devolver datos obsoletos si followerLSN < leaderLSN).
func (cluster *AsyncPrimaryFollower) ReadFollowerEventual(key string) (string, bool) {
	v, ok := cluster.replicaData[key]
	return v, ok
}

// ReadConsistent garantiza Read-Your-Writes: si la replica aun no alcanzo `minLSN`, enruta la lectura al lider.
func (cluster *AsyncPrimaryFollower) ReadConsistent(key string, minLSN uint64) (string, bool, string) {
	if cluster.followerLSN >= minLSN {
		v, ok := cluster.replicaData[key]
		return v, ok, "follower"
	}
	v, ok := cluster.leaderData[key]
	return v, ok, "leader"
}

// VersionVector rastrea causalidad por nodo en replicacion multi-lider o sin lider (DDIA Cap. 06).
type VersionVector map[string]uint64

// Clone crea una copia independiente del vector de versiones.
func (vv VersionVector) Clone() VersionVector {
	out := make(VersionVector, len(vv))
	for node, counter := range vv {
		out[node] = counter
	}
	return out
}

// Increment registra una nueva edicion originada en `nodeID` a partir del contexto conocido.
func (vv VersionVector) Increment(nodeID string) VersionVector {
	next := vv.Clone()
	next[nodeID]++
	return next
}

// Compare determina la relacion causal entre `a` y `b`: "before", "after", "equal" o "concurrent" (conflicto real!).
func CompareVersionVectors(a, b VersionVector) string {
	aGreater, bGreater := false, false
	seen := make(map[string]struct{}, len(a)+len(b))
	for k := range a {
		seen[k] = struct{}{}
	}
	for k := range b {
		seen[k] = struct{}{}
	}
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

// MergeSiblings conserva ambos valores concurrentes (como un carrito de compras) fusionando sus vectores causales.
func MergeSiblings(valA string, vvA VersionVector, valB string, vvB VersionVector) (string, VersionVector) {
	merged := vvA.Clone()
	for node, countB := range vvB {
		if countB > merged[node] {
			merged[node] = countB
		}
	}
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

func main() {
	cluster := NewAsyncPrimaryFollower()
	lsn := cluster.WriteLeader("profile:ada", "Architect")
	_, staleFound := cluster.ReadFollowerEventual("profile:ada")
	val, _, source := cluster.ReadConsistent("profile:ada", lsn)

	base := VersionVector{"eu": 1}
	euEdit := base.Increment("eu")
	usEdit := base.Increment("us")
	relation := CompareVersionVectors(euEdit, usEdit)
	mergedVal, _ := MergeSiblings("milk", euEdit, "coffee", usEdit)

	fmt.Printf("stale-found=%t ryw=(%s from %s) relation=%s merged=%s\n",
		staleFound, val, source, relation, mergedVal)
}
