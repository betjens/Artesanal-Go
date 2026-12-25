# Composición avanzada de canales: `or`, `orDone`, `tee` y `bridge` (`channel-composition`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

A medida que los pipelines concurrentes crecen, repetir bucles `for { select { case <-ctx.Done(): ... } }` en cada consumidor oscurece la lógica del dominio. **Libro 02 (*Concurrency in Go*, Cap. 05)** define cuatro combinadores de orden superior sobre canales —junto con la técnica de **canales `nil` en `select`**— que permiten componer flujos asíncronos con la misma limpieza que los pipes de Unix.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **`or(channels ...<-chan struct{})`:** fusiona un número arbitrario de señales de cancelación formando un árbol recursivo de goroutines (de a 3 canales por nodo + `orDone` compartido para desmontar el árbol completo en cuanto **cualquiera** de los canales se cierra).
2. **`orDone(ctx, in)`:** envuelve la lectura de un canal potencialmente bloqueado con `ctx.Done()`, permitiendo al código consumidor escribir un simple `for val := range orDone(ctx, in)` sin anidar `select` múltiples.
3. **`tee(ctx, in)` y el patrón del canal `nil` en `select`:**
   - Leer de o enviar a un canal cuyo valor es `nil` se bloquea para siempre; por ello, **dentro de un `select`, cualquier `case` con un canal `nil` queda dinámicamente deshabilitado**.
   - Para entregar el mismo elemento a `out1` y `out2` sin importar qué consumidor esté listo primero, `tee` copia `ch1, ch2 := out1, out2` y ejecuta dos iteraciones de `select`: en cuanto un brazo envía, pone su copia local (`ch1 = nil` o `ch2 = nil`) para que la segunda vuelta envíe obligatoriamente al otro brazo.
4. **`bridge(ctx, chanStream)`:** consume secuencialmente un canal cuyos elementos son a su vez canales (`<-chan (<-chan T)`), exponiéndolos al consumidor como un único stream plano.

## 3. Casos de uso

- **`or` (fusión de señales de parada):** detener un worker o descarga larga en cuanto ocurra el primero de varios eventos: señal `SIGTERM` del pod, revocación de la sesión del usuario, expiración de un *lease* de liderazgo o timeout de la tarea.
- **`orDone` (consumo limpio con cancelación):** iterar en servicios de streaming sobre canales producidos por librerías o subsistemas lentos sin duplicar bloques `select` anidados en cada consumidor.
- **`tee` (replicación local de flujos con canales `nil`):** enviar cada transacción entrante en tiempo real tanto al motor de persistencia primaria como a un consumidor local de auditoría o detección de anomalías.
- **`bridge` (aplanado de secuencias de canales):** clientes que recorren APIs paginadas o segmentos rotativos de log donde cada página/segmento se abre asíncronamente como un sub-canal `<-chan Record`, entregando al dominio un flujo continuo único.

## 4. Pensamiento arquitectónico y trade-offs

- **Acoplamiento de velocidad en `tee`:** como `tee` espera entregar el elemento actual tanto a `out1` como a `out2` antes de leer el siguiente elemento de `in`, **el consumidor más lento marca el ritmo de ambos**. Si un consumidor secundario (ej. telemetría no crítica) no debe frenar al primario, requiere un buffer intermedio con política de descarte explícita (*drop/sample*).

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: intentar escribir un tee secuencial `out1 <- v; out2 <- v`
// bloquea innecesariamente a out2 cuando out2 estaba libre pero out1 está ocupado, y ignora ctx.Done().

// INCORRECTO 2: leer un canal cerrado dentro de un select sin deshabilitarlo con `ch = nil`:
// un canal cerrado está SIEMPRE listo y devuelve el valor cero instantáneamente, quemando 100% de CPU!
case v, ok := <-in1:
    if !ok {
        in1 = nil // CORRECTO: deshabilita este case mientras el select termina de drenar in2.
    }
```

### Errores frecuentes
- Cerrar un canal `nil` (`close(nil)` lanza `panic` inmediato).
- Olvidar consumir ambos canales devueltos por `tee`, bloqueando al otro consumidor tras el primer elemento.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** para encapsular plomería repetitiva de canales en funciones genéricas reutilizables y probadas una sola vez.
- **Evitarlo:** cuando un bucle directo con un único `select` sea más evidente para quien lee el paquete.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./04-concurrency/channel-composition
go test -v -cover ./04-concurrency/channel-composition
```

Salida esperada:

```text
tee+bridge sums=(6,6)
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Pipelines CSP, Fan-out/Fan-in y Future](../csp-pipelines-fanout/README.md).
- **Siguiente paso:** [Concurrencia a escala](../concurrency-at-scale/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 02 — *Concurrency in Go***: Cap. 05 (*The `or`-channel, `or-done-channel`, `tee-channel`, `bridge-channel`*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 08 (*#63 Not being careful with goroutines and loop/select nil channels*).
