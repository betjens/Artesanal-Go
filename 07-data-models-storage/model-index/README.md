# Modelo e índice secundario (`model-index`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Un almacén indexado únicamente por su clave primaria (`ID`) obliga a realizar un escaneo completo $O(N)$ cada vez que una consulta busca por otro atributo del dominio (como `Name` o `Email`). Un **índice secundario** es una estructura auxiliar derivada que mapea ese atributo alternativo hacia la clave primaria para resolver lecturas en $O(1)$ esperado (con tabla hash) u $O(\log N)$ (con árbol ordenado).

## 2. Modelo mental y cómo funciona

En [main.go](main.go), `Catalog` mantiene dos mapas acoplados:
- **`byID map[string]Product`:** almacenamiento primario (fuente de verdad del registro).
- **`byName map[string]string`:** índice secundario único (`Name -> ID`).
- **Mantenimiento de invariantes en escritura (`put` y `delete`):**
  1. Valida precondiciones (`ID` y `Name` no vacíos) y unicidad (`byName[product.Name]` no pertenezca a otro `ID`) **antes** de mutar cualquiera de los dos mapas.
  2. Si el producto ya existía y cambió de nombre, elimina primero la entrada antigua de `byName` para no dejar punteros huérfanos (*stale index entries*).
  3. Al eliminar por `ID`, borra también su entrada correspondiente en `byName`.

## 3. Casos de uso

- **Búsqueda $O(1)$ por clave natural alternativa (`byName` / `byEmail`):** servicios de autenticación, catálogos de e-commerce y registros de sesiones que almacenan entidades por `ID` inmutable pero atienden consultas constantes por `email`, `slug` o `api_key_hash`.
- **Restricciones `UNIQUE` previas a mutar estado:** validación atómica en memoria o capa de repositorio que rechaza nombres de usuario, códigos SKU o claves de idempotencia duplicadas antes de alterar el registro primario.
- **Sincronización de índices al renombrar o eliminar:** mantenimiento consistente de cachés locales multi-índice donde actualizar el `email` o dar de baja un usuario purga inmediatamente la entrada secundaria anterior evitando lecturas fantasma (*stale index entries*).

## 4. Pensamiento arquitectónico y trade-offs

- **Trade-off fundamental de indexación (*DDIA Cap. 04*):** los índices aceleran las lecturas, pero **ralentizan todas las escrituras** (inserción, actualización y borrado) y consumen memoria/espacio adicional.
- **Consistencia entre estructuras:** si una actualización falla a mitad o carece de sincronización concurrente, el índice secundario diverge de la tabla primaria y devuelve falsos positivos o falsos negativos.
- **Límite local:** `Catalog` no incluye `sync.RWMutex` ni persistencia; si se comparte entre goroutines, toda mutación compuesta de ambos mapas debe ejecutarse bajo el mismo cerrojo exclusivo.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: sobrescribir el registro primario al renombrar sin limpiar la clave vieja del índice.
func (c *Catalog) putBad(p Product) {
    c.byID[p.ID] = p
    c.byName[p.Name] = p.ID // El nombre anterior sigue apuntando a p.ID en c.byName (índice corrupto).
}

// CORRECTO: validar unicidad primero y purgar la clave secundaria previa si cambió.
if previous, found := catalog.byID[product.ID]; found && previous.Name != product.Name {
    delete(catalog.byName, previous.Name)
}
catalog.byID[product.ID] = product
catalog.byName[product.Name] = product.ID
```

### Errores frecuentes
- Crear índices secundarios "por si acaso" para campos que nunca se filtran en consultas críticas.
- Olvidar eliminar la entrada del índice secundario durante `delete(id)`.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** cuando la carga tiene lecturas frecuentes por un atributo distinto de la clave primaria sobre colecciones medianas o grandes.
- **Evitarlo:** en cargas intensivas de solo escritura (*write-heavy*) donde las consultas por atributos secundarios son excepcionales.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./07-data-models-storage/model-index
go test -v -cover ./07-data-models-storage/model-index
```

Salida esperada:

```text
product: coffee (500 cents)
```

## 8. Relacionado y referencias bibliográficas

- **Siguiente paso:** [Log JSON append-only](../append-log/README.md) y [Simulación de transacciones](../../08-data-systems/transaction-simulation/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 05 — *Designing Data-Intensive Applications***: Cap. 03 (*Data Models*) y Cap. 04 (*Indexing fundamentals, Secondary indexes*).
