# Punteros, receptores, `iota` y composición por embedding (`pointers-structs-embedding`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Go reemplaza la herencia de clases por **métodos sobre receptores explícitos (valor o puntero)**, **enumeraciones ligeras con `iota`** y **composición mediante *struct embedding***. Entender las reglas exactas de promoción de métodos y el comportamiento de receptores `nil` permite diseñar tipos expresivos sin fugar detalles internos en la API pública.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **Receptores por valor vs puntero y receptores `nil` (`*IntNode.Sum`):**
   - En Go un método no es más que una función cuyo primer argumento implícito es el receptor: `(*IntNode).Sum(node)`.
   - A diferencia de otros lenguajes que lanzan `NullPointerException` antes de entrar al método, Go **permite invocar un método sobre un puntero `nil`**, pasando `nil` como receptor. Eso hace que estructuras recursivas como `IntNode` sean muy limpias (`if node == nil { return 0 }`).
2. **Enumeraciones seguras con `iota` (`Role`):** reservar `0` (`iota` inicial) para un estado centinela `RoleUnknown` asegura que un struct sin inicializar (`var user struct{ Role Role }`) **nunca reciba por accidente un rol válido como `RoleAdmin`** gracias al valor cero de Go.
3. **Composición intencional vs Trampa de Embedding (`SafeVault`):**
   - Embebiendo `AuditMeta` sin nombre de campo, sus campos y métodos (`vault.Attribution()`) se promueven automáticamente a `SafeVault`.
   - En cambio, `mu sync.Mutex` se declara como **campo privado con nombre**, nunca embebido. Si hubiéramos escrito `sync.Mutex` anónimo dentro de `SafeVault`, los métodos exportados `vault.Lock()` y `vault.Unlock()` pasarían a formar parte de la API pública del paquete.

## 3. Casos de uso

- **Receptores de puntero tolerantes a `nil`:** árboles de expresiones/filtros AST o punteros opcionales de configuración (`*QuotaPolicy`) cuyos métodos de lectura devuelven valores por defecto seguros cuando el receptor es `nil`, eliminando guardas `if policy != nil` repetitivas en los consumidores.
- **Enumeraciones `iota` seguras ante el valor cero (`Unknown = 0`):** modelado de roles de autorización (`RoleUnknown`, `RoleReader`, `RoleAdmin`) o estados de pago donde una carga JSON incompleta jamás debe escalar privilegios ni aprobar cobros por defecto.
- **Composición y decoración mediante *struct embedding*:** promoción explícita de metadatos de auditoría (`AuditMeta`) en entidades de dominio o envoltura de `http.ResponseWriter` en un `statusWriter` para capturar códigos HTTP en middlewares (como en [observable-api](../../14-observability/observable-api/README.md)).
- **Encapsulación privada frente al *embedding* accidental:** declaración de `mu sync.Mutex` o clientes `*sql.DB` como campos privados con nombre dentro de cachés y repositorios concurrentes, impidiendo que consumidores externos invoquen `.Lock()` y provoquen interbloqueos.

## 4. Pensamiento arquitectónico y trade-offs

- **Consistencia de receptores:** si **algún** método de un tipo requiere receptor de puntero (`*T`, porque muta estado o el struct contiene un `sync.Mutex`), la convención idiomática es usar receptores `*T` en todos los métodos de ese tipo para mantener uniforme su *method set* frente a interfaces (recuerda: `*T` posee los métodos de `T` y `*T`, mientras que un valor `T` no satisface interfaces que exijan métodos definidos sobre `*T`).
- **Embedding no es herencia ni polimorfismo de subtipos:** aunque `SafeVault` embeba `AuditMeta`, una función `func f(m AuditMeta)` **no acepta** un `SafeVault`; sí acepta cualquier interfaz que `AuditMeta` satisfaga gracias a los métodos promovidos.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: empezar iota directamente con RoleAdmin = 0 (cualquier struct cero sería Admin!)
const (
    RoleAdminBad Role = iota // Peligro: Role(0) == RoleAdminBad.
    RoleReaderBad
)

// INCORRECTO 2: embeber sync.Mutex en un tipo exportado exponiendo Lock()/Unlock() al exterior.
type BadVault struct {
    sync.Mutex // Promueve BadVault.Lock() públicamente, acoplando y permitiendo deadlocks externos.
}

// CORRECTO: `RoleUnknown = iota` en 0 y `mu sync.Mutex` como campo privado con nombre.
```

### Errores frecuentes
- Embeber structs internos en tipos que se serializan con `encoding/json` sin advertir que `encoding/json` aplana los campos exportados del struct embebido (y si el embebido implementa `json.Marshaler`, secuestra la serialización de todo el struct padre!).
- No documentar cuándo un método sobre `*T` admite receptor `nil` y cuándo requiere instancia inicializada.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar *struct embedding*:** para delegar una interfaz (decoradores como `ResponseWriter`) o promover metadatos que genuinamente pertenecen al contrato público del tipo contenedor.
- **Evitar *struct embedding*:** cuando solo quieres reutilizar una dependencia interna o primitiva de sincronización; usa siempre un campo con nombre privado.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./02-data-structures-memory/pointers-structs-embedding
go test -v -cover ./02-data-structures-memory/pointers-structs-embedding
```

Salida esperada:

```text
tree-sum=15 role=admin attribution=by:ada
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Interfaces](../../01-go-language/interfaces/README.md) y [Capacidad de slices y fugas](../slice-internals-leaks/README.md).
- **Siguiente paso:** [Funciones, closures y `defer`](../../03-types-functions-errors/functions-closures-defer/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 01 — *Learning Go***: Cap. 06 (*Pointers*) y Cap. 07 (*Value vs Pointer receivers, Nil receivers, Enumerations with `iota`, Composition & Embedding*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 01 (*#10 Not being aware of the possible problems with type embedding*), Cap. 02 (*Unknown zero enum value*) y Cap. 05 (*#42 Not knowing which type of receiver to use*).
