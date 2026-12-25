# Quorum (`quorum`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

En un sistema distribuido los nodos pueden caer, pausarse o quedar incomunicados temporalmente; esperar respuesta del 100 % de los miembros paralizaría el sistema ante el fallo de un único nodo, mientras que aceptar respuesta de 1 solo nodo permitiría decisiones contradictorias (*split-brain*). Un **quorum de mayoría estricta** ($\lfloor n/2 \rfloor + 1$) garantiza matemáticamente que cualesquiera dos subconjuntos mayoritarios de un grupo de $n$ miembros **comparten al menos un nodo en común**.

## 2. Modelo mental y cómo funciona

En [main.go](main.go), `hasQuorum(acknowledgements, members int) bool` verifica tres condiciones simultáneas:
1. El grupo tiene membresía válida (`members > 0`).
2. Las confirmaciones alcanzan la mayoría estricta (`acknowledgements >= members/2 + 1`).
3. Las confirmaciones no exceden el tamaño del grupo (`acknowledgements <= members`), detectando conteos duplicados o membresías desincronizadas.

| Tamaño del clúster ($n$) | Quorum requerido ($\lfloor n/2 \rfloor + 1$) | Fallos de nodos tolerados |
|---|---|---|
| `3` | `2` | `1` |
| `4` | `3` | `1` *(misma tolerancia que 3, pero requiere 1 voto más)* |
| `5` | `3` | `2` |

*(Por esta razón los clústeres de consenso como Raft o etcd suelen desplegarse con un número **impar** de nodos: 3 o 5).*

## 3. Casos de uso

- **Elección de líder y confirmación de escrituras en motores de consenso:** cálculo de mayoría estricta ($\lfloor n/2 \rfloor + 1$) en planos de control como `etcd`, Consul o controladores KRaft para garantizar que ningún término elija dos líderes y toda entrada confirmada sobreviva en la siguiente mayoría.
- **Lecturas y escrituras por quórum sintonizable ($R + W > N$):** almacenes distribuidos sin líder (*Dynamo-style* como Cassandra o Riak) donde exigir intersección entre réplicas escritas y leídas garantiza observar siempre la última versión confirmada aunque fallen nodos individuales.
- **Dimensionamiento impar y validación defensiva de membresía:** verificación de topologías de producción (desplegar 3 o 5 réplicas en zonas de disponibilidad distintas en vez de 4) y rechazo de conteos fuera de rango (`acknowledgements > members`) causados por votos reintentados sin deduplicar por `NodeID`.

## 4. Pensamiento arquitectónico, límites y trade-offs

- **Un cálculo de mayoría NO es consenso completo:** `hasQuorum` solo evalúa la desigualdad aritmética. Un protocolo de consenso real requiere además:
  1. **Términos o épocas monotónicas** para invalidar líderes obsoletos tras una partición de red.
  2. **Deduplicación de votos por identidad de nodo** (recibir 3 respuestas del mismo nodo reintentando no son 3 votos distintos).
  3. **Membresía acordada** (si dos mitades creen que $n$ es distinto, pueden formarse dos mayorías disjuntas).
  4. **Modelo de fallos no bizantinos (*crash-recovery*):** si existen nodos maliciosos o corruptos (*Byzantine faults*), $n/2 + 1$ no basta (se requieren $3f + 1$ nodos).

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: usar `>= members/2` (en n=4 aceptaría 2 de 4, permitiendo empate 2 vs 2 = split-brain)
// o no validar `acknowledgements <= members` ni `members > 0`.
func hasQuorumBad(ack, members int) bool {
    return ack >= members/2
}

// CORRECTO: mayoría estricta `members/2 + 1` con límites inferior y superior validados.
func hasQuorum(acknowledgements, members int) bool {
    return members > 0 && acknowledgements >= members/2+1 && acknowledgements <= members
}
```

### Errores frecuentes
- Desplegar 4 nodos pensando que tolera más caídas de nodo que 3 (ambos toleran solo 1 nodo caído, y 4 es menos disponible porque exige 3 nodos vivos en lugar de 2).
- Contar confirmaciones sin deduplicar el `NodeID` emisor.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** como regla de intersección dentro de protocolos con membresía conocida e identificadores únicos por réplica.
- **Evitarlo:** cuando una operación puede resolverse con una única fuente de verdad o partición independiente sin coste de coordinación entre nodos.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./09-distributed-systems/quorum
go test -v -cover ./09-distributed-systems/quorum
```

Salida esperada:

```text
3 of 5: true
2 of 5: false
```

## 8. Relacionado y referencias bibliográficas

- **Relacionado con:** [Particionado y replicación](../../08-data-systems/partition-replication/README.md) y [Descubrimiento de servicios y round-robin](../service-discovery/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 03 — *Distributed Services with Go***: Cap. 08 (*Distributed Coordination & Consensus / Raft fundamentals*).
  - **Libro 05 — *Designing Data-Intensive Applications***: Cap. 06 (*Quorums for reading and writing*), Cap. 09 (*Majority voting, Byzantine faults*) y Cap. 10 (*Consensus*).
