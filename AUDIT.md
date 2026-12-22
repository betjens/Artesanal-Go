# AUDIT.md --- Auditoría de Artesanal Go

> **Propósito:** auditar que la guía Artesanal Go sea fiel al contexto
> técnico de los nueve libros de referencia, mantenga Go como lenguaje
> de implementación y permita ejecutar, probar y demostrar sus ejemplos
> sin depender innecesariamente de tecnologías externas.
>
> **Modo de uso:** entregar este archivo al agente que auditará el
> repositorio. El agente debe inspeccionar el contenido real, ejecutar
> las comprobaciones posibles y registrar evidencia. No debe marcar un
> criterio como aprobado por el mero hecho de que exista un título o una
> mención.

------------------------------------------------------------------------

## 0. Reglas obligatorias de la auditoría

### 0.1 Fuente de verdad

-   [ ] La auditoría considera los nueve libros y sus índices de
    conceptos como contexto de referencia. Ubicados en CONTEXT.md.
-   [ ] Los conceptos se evalúan según su pertinencia para el alcance
    declarado de la guía; no se exige implementar indiscriminadamente
    cada tema de los libros.
-   [ ] Cada concepto incluido en la guía puede relacionarse con uno o
    varios temas del contexto bibliográfico.
-   [ ] No se atribuyen a los libros afirmaciones, técnicas o
    recomendaciones que no estén respaldadas por el material de
    referencia.
-   [ ] Cuando la guía amplía el contexto con conocimiento adicional, lo
    identifica como ampliación y no como contenido atribuido a un libro.
-   [ ] Las omisiones importantes se documentan con justificación: fuera
    de alcance, avanzado, duplicado, dependiente de infraestructura o
    pendiente.

### 0.2 Go como lenguaje único de implementación

-   [ ] La lógica de dominio y los ejemplos ejecutables están
    implementados en Go.
-   [ ] Los ejemplos de algoritmos, estructuras de datos, concurrencia,
    redes, persistencia, servicios y pruebas utilizan Go.
-   [ ] No hay implementaciones funcionales paralelas en Python,
    JavaScript, Java, Rust, C#, Ruby, PHP u otros lenguajes.
-   [ ] No se necesita un runtime de otro lenguaje para ejecutar los
    ejercicios principales.
-   [ ] Los scripts auxiliares no contienen lógica de negocio que
    debería estar en Go.
-   [ ] Los comandos de shell, Makefiles o herramientas de sistema se
    limitan a orquestar tareas; no sustituyen implementaciones Go.
-   [ ] Si se muestra código de otro lenguaje por comparación o
    interoperabilidad, está claramente identificado como material
    explicativo y no es requisito para ejecutar la guía.
-   [ ] Cgo no se introduce como dependencia accidental: si aparece,
    está justificado, aislado y documentado.

**Regla de rechazo:** si un ejercicio necesita ejecutar código de otro
lenguaje para demostrar su objetivo principal, no cumple este contrato.
Debe migrarse a Go o rediseñarse.

### 0.3 Dependencias y librerías

-   [ ] Se prioriza la biblioteca estándar de Go.
-   [ ] Toda dependencia externa está identificada en `go.mod` y
    justificada en la documentación del concepto que la utiliza.
-   [ ] No se incorporan librerías de terceros ajenas al ecosistema
    oficial de Google.
-   [ ] Las dependencias externas permitidas pertenecen a
    proyectos/librerías oficiales de Google y su procedencia puede
    verificarse.
-   [ ] No se considera que una librería es oficial de Google únicamente
    porque esté alojada en GitHub, aparezca en un tutorial o use un
    dominio parecido.
-   [ ] Se registra para cada dependencia: módulo, versión, proveedor,
    URL oficial, motivo de uso y alternativa con biblioteca estándar.
-   [ ] No hay dependencias transitivas no autorizadas ocultas detrás de
    una dependencia permitida.
-   [ ] Se evita añadir una dependencia para resolver algo que la
    biblioteca estándar ya cubre de forma adecuada.
-   [ ] Las versiones están fijadas de forma reproducible y no se usan
    dependencias abandonadas o vulnerables sin una justificación
    explícita.

**Regla de rechazo:** una dependencia no autorizada, directa o
transitiva, constituye un incumplimiento hasta que se elimine o se
apruebe explícitamente como excepción.

### 0.4 Fakes de tecnologías externas

Cuando un concepto requiera una tecnología, servicio, infraestructura,
protocolo o sistema que no forme parte de Go:

-   [ ] Existe una interfaz Go pequeña que representa la capacidad
    externa necesaria.
-   [ ] Existe una implementación fake en Go que permite ejecutar el
    ejemplo localmente.
-   [ ] El fake no requiere instalar ni iniciar la tecnología real.
-   [ ] El fake reproduce el contrato observable relevante para el
    ejercicio: entradas, salidas, errores y estados.
-   [ ] El fake permite simular fallos y condiciones límite relevantes.
-   [ ] El fake es determinista cuando el ejercicio necesita resultados
    reproducibles.
-   [ ] Las pruebas pueden ejecutarse contra el fake sin red,
    credenciales ni servicios externos.
-   [ ] La implementación real, si existe, está aislada tras la misma
    abstracción y no es requisito para completar el recorrido principal.
-   [ ] La documentación diferencia claramente fake, stub, mock,
    emulador y servicio real; no los usa como sinónimos.
-   [ ] No se presenta un fake simplificado como si implementara
    completamente el producto o protocolo real.

**Ejemplos de aplicación:**

  -----------------------------------------------------------------------
  Tecnología o servicio externo       Alternativa fake/local en Go
  ----------------------------------- -----------------------------------
  PostgreSQL / MySQL                  Repositorio fake en memoria; para
                                      enseñar SQL, separar los ejemplos
                                      SQL y permitir pruebas con una
                                      implementación controlada

  Redis / caché externa               Caché en memoria con contrato Go

  Kafka / broker de mensajes          Broker fake en memoria con canales
                                      y semántica documentada

  SMTP / proveedor de email           Servidor SMTP de prueba local o
                                      sender fake

  Kubernetes                          Fake de cliente/control plane o
                                      modelo local del contrato que se
                                      enseña

  Docker / contenedores               Ejecutar el proceso Go localmente;
                                      modelar en Go la parte conceptual
                                      que se está estudiando

  GKE / cloud                         Adaptador fake local, sin
                                      credenciales ni recursos cloud

  Serf / service discovery            Registro de servicios en memoria

  OpenTelemetry / backend de          Instrumentación mínima local o
  observabilidad                      receptor fake en Go; no exigir un
                                      collector externo

  Protobuf / gRPC                     Mantener el contrato y código Go
                                      generado cuando sean el objeto del
                                      tema; aislar compiladores,
                                      generadores y servidores externos,
                                      y ofrecer una ruta reproducible

  Sistema de archivos / red           Usar `testing/fstest`,
                                      `net/http/httptest`, `net.Pipe` u
                                      otros recursos estándar cuando
                                      correspondan
  -----------------------------------------------------------------------

La tabla es orientativa, no una exigencia de implementar todos esos
productos. El fake debe cubrir el comportamiento que enseña el
ejercicio, no recrear el producto completo.

------------------------------------------------------------------------

## 1. Protocolo de ejecución de la auditoría

### 1.1 Inspección inicial

-   [ ] Identificar la versión de Go declarada por el repositorio.
-   [ ] Leer el `README.md` raíz y los README de secciones.
-   [ ] Identificar todas las secciones, conceptos, ejemplos, ejercicios
    y proyectos.
-   [ ] Localizar todos los `go.mod`, `go.sum`, archivos `.go`, scripts
    y configuraciones.
-   [ ] Identificar tecnologías externas, servicios, herramientas y
    runtimes requeridos.
-   [ ] Identificar dependencias directas y transitivas.
-   [ ] Comprobar que la estructura real coincide con la estructura
    documentada.
-   [ ] No modificar archivos durante la primera fase de inspección.

### 1.2 Estado de cada criterio

Utilizar exclusivamente estos estados:

-   `[ ]` Pendiente de inspección.
-   `[x]` Cumple con evidencia.
-   `[!]` Incumple.
-   `[-]` No aplica, con justificación.
-   `[?]` No se puede verificar; falta información o acceso.

Cada incumplimiento debe incluir:

1.  Archivo y ubicación.
2.  Evidencia concreta.
3.  Impacto.
4.  Corrección recomendada.
5.  Prueba que demostraría la corrección.

### 1.3 Reglas para el agente auditor

-   [ ] No inventar archivos, comandos, resultados ni funcionalidades.
-   [ ] No asumir que algo funciona porque parece correcto al leerlo.
-   [ ] Ejecutar las pruebas cuando el entorno lo permita.
-   [ ] Diferenciar defectos de código, problemas de documentación y
    limitaciones del entorno.
-   [ ] No cambiar el alcance pedagógico sin documentar la propuesta.
-   [ ] No eliminar contenido avanzado únicamente porque sea difícil de
    ejecutar.
-   [ ] No reemplazar un concepto de Go por una abstracción de otro
    lenguaje.
-   [ ] No introducir dependencias para facilitar la auditoría.
-   [ ] No marcar como aprobado un ejemplo que no haya podido ejecutar;
    usar `?`.
-   [ ] Al finalizar, generar un resumen priorizado de hallazgos y no
    modificar el repositorio salvo que se solicite expresamente.

------------------------------------------------------------------------

## 2. Cobertura respecto a los nueve libros

La auditoría debe construir una matriz de trazabilidad. No es
obligatorio que cada tema tenga una sección independiente: puede estar
integrado en un concepto, ejercicio o proyecto, siempre que sea
localizable y se enseñe con profundidad suficiente.

### 2.1 Libro 01 --- Learning Go

-   [ ] Entorno Go, instalación, módulos y comandos de desarrollo
    explicados.
-   [ ] `go build`, `go run`, `gofmt`, `go vet` y herramientas básicas
    demostrados.
-   [ ] Tipos, declaraciones, constantes, variables y valores cero
    cubiertos.
-   [ ] Arrays, slices, maps y structs explicados con su comportamiento
    real.
-   [ ] Longitud, capacidad, `append`, `copy` y aliasing de slices
    tratados.
-   [ ] Flujo de control, scope, shadowing, loops, `range` y `switch`
    cubiertos.
-   [ ] Funciones, múltiples retornos, variádicas, closures y `defer`
    cubiertos.
-   [ ] Punteros, receptores, memoria y garbage collector explicados sin
    simplificaciones engañosas.
-   [ ] Métodos, composición, embedding e interfaces cubiertos.
-   [ ] Interfaces implícitas, nil interfaces, type assertions y
    dependency injection explicados.
-   [ ] Generics, constraints, type sets e inferencia cubiertos cuando
    formen parte del alcance.
-   [ ] Manejo de errores, wrapping, `errors.Is`, `errors.As`, panic y
    recover tratados.
-   [ ] Organización de módulos, paquetes, exports, `internal` y
    dependencias explicada.
-   [ ] Goroutines, channels, `select`, mutexes, atomics y
    sincronización cubiertos.
-   [ ] Biblioteca estándar relevante: `io`, `time`, `encoding/json`,
    `net/http` y logging.
-   [ ] `context.Context` y propagación de cancelación tratados.
-   [ ] Testing, table-driven tests, subtests, benchmarks, fuzzing,
    coverage y race detector cubiertos.
-   [ ] Reflection, unsafe y cgo, si se incluyen, aparecen como temas
    avanzados y con advertencias.

### 2.2 Libro 02 --- Concurrency in Go

-   [ ] Se distingue concurrencia de paralelismo.
-   [ ] Se explican race conditions, atomicidad, sincronización y modelo
    de memoria.
-   [ ] Se cubren deadlocks, livelocks y starvation.
-   [ ] Se explica CSP y la filosofía de concurrencia de Go.
-   [ ] Se documenta el ciclo de vida de goroutines.
-   [ ] Se cubren `WaitGroup`, `Mutex`, `RWMutex`, `Cond`, `Once`,
    `Pool` y atomics cuando corresponda.
-   [ ] Se explican channels buffered y unbuffered, direccionalidad,
    cierre y `select`.
-   [ ] Se enseñan patrones de pipelines, generators, fan-out, fan-in,
    tee y bridge.
-   [ ] Se contempla la prevención de goroutine leaks.
-   [ ] Se trata el backpressure y la gestión de colas.
-   [ ] Se propagan errores y cancelación entre goroutines.
-   [ ] Se estudian timeouts, heartbeats, rate limiting y resiliencia
    concurrente.
-   [ ] Se explican scheduler, GOMAXPROCS y planificación sin confundir
    abstracciones del runtime con garantías del lenguaje.
-   [ ] Los ejemplos concurrentes tienen pruebas que no dependen de
    sleeps arbitrarios.
-   [ ] Se comprueba el comportamiento con `go test -race` cuando sea
    aplicable.

### 2.3 Libro 03 --- Distributed Services with Go

-   [ ] Se explican fundamentos de sistemas distribuidos y fallos
    parciales.
-   [ ] Se construyen servicios HTTP y comunicación servicio a servicio
    con Go.
-   [ ] Se cubre serialización JSON.
-   [ ] Protobuf y gRPC, si se incluyen, tienen contratos, generación y
    ejecución reproducibles.
-   [ ] Los ejemplos de logs cubren append-only, segmentos, índices,
    persistencia y lectura.
-   [ ] Se cubren TLS, autenticación, autorización, ACL y mTLS cuando
    corresponda.
-   [ ] Se explican observabilidad, métricas, trazas y logs.
-   [ ] Se cubren service discovery, registro y resolución de servicios.
-   [ ] Se presenta replicación de logs y coordinación distribuida.
-   [ ] Raft, si se implementa, incluye invariantes, estados y pruebas
    de comportamiento.
-   [ ] Se explican balanceo, routing y estrategias de selección.
-   [ ] Kubernetes, Docker, Helm, GKE y cloud se tratan como tecnologías
    externas, no como lenguajes de implementación.
-   [ ] Los ejercicios distribuidos disponen de fakes locales en Go o
    una ruta local reproducible.
-   [ ] Ningún ejercicio requiere una cuenta cloud, cluster remoto o
    credenciales para completar el camino principal.

### 2.4 Libro 04 --- Efficient Go

-   [ ] Se enseña a definir requisitos de rendimiento antes de
    optimizar.
-   [ ] Se distingue legibilidad, corrección y eficiencia.
-   [ ] Se evita la optimización prematura.
-   [ ] Se explican compilación, runtime y características de
    rendimiento de Go.
-   [ ] Se cubren CPU, cachés, memoria, asignaciones y garbage collector
    según el alcance.
-   [ ] Se enseña análisis de complejidad y se distingue Big O de
    mediciones empíricas.
-   [ ] Se incluyen benchmarks Go reproducibles.
-   [ ] Se explican microbenchmarks, macrobenchmarks y benchmarks
    end-to-end.
-   [ ] Se controlan entradas, calentamiento cuando proceda, ruido y
    variabilidad.
-   [ ] Se explican optimizaciones del compilador y posibles efectos del
    benchmark.
-   [ ] Se cubre profiling con `pprof` y herramientas Go.
-   [ ] Se distinguen perfiles CPU, heap y goroutines.
-   [ ] Se comparan perfiles antes y después de optimizar.
-   [ ] Se tratan asignaciones, reutilización, pooling y preasignación
    con evidencia.
-   [ ] No se presenta `sync.Pool` como caché persistente ni como
    garantía de reutilización.
-   [ ] Las conclusiones de rendimiento se basan en mediciones y
    explican el entorno.

### 2.5 Libro 05 --- Designing Data-Intensive Applications

-   [ ] Se distinguen sistemas OLTP y OLAP.
-   [ ] Se analizan requisitos no funcionales: latencia, percentiles,
    fiabilidad, escalabilidad y mantenibilidad.
-   [ ] Se comparan modelos de datos relacional, documental y grafo
    cuando corresponda.
-   [ ] Se cubren almacenamiento, índices, B-Trees, LSM-Trees y
    trade-offs relevantes.
-   [ ] Se explican formatos de serialización y evolución de esquemas.
-   [ ] Se estudian replicación, lag, consistencia y resolución de
    conflictos.
-   [ ] Se cubren particionado, sharding, hotspots y rebalanceo.
-   [ ] Se explican transacciones, ACID, aislamiento, anomalías y
    serializabilidad.
-   [ ] Se cubren fallos parciales, timeouts, relojes y límites de las
    redes.
-   [ ] Se distinguen linearizability y consensus.
-   [ ] Se explican batch processing, MapReduce y stream processing
    cuando estén en alcance.
-   [ ] Se trata la corrección end-to-end de los flujos de datos.
-   [ ] Se consideran privacidad, consentimiento, gobernanza y
    responsabilidad.
-   [ ] Los sistemas externos de datos o mensajería tienen una ruta
    fake/local en Go.
-   [ ] Los ejemplos no confunden una simulación local con garantías de
    un sistema distribuido real.

### 2.6 Libro 06 --- 100 Go Mistakes and How to Avoid Them

-   [ ] Se revisan shadowing, nesting innecesario y uso de `init`.
-   [ ] Se evalúa el diseño de interfaces y se evita la contaminación de
    interfaces.
-   [ ] Se revisan generics, functional options, configuración y
    organización de paquetes.
-   [ ] Se cubren errores habituales con slices, maps, nil y capacidad.
-   [ ] Se explican efectos de `range`, evaluación de argumentos y orden
    de iteración.
-   [ ] Se revisan UTF-8, runes, bytes y manipulación de strings.
-   [ ] Se explican receptores por valor/puntero y comportamiento de nil
    receivers.
-   [ ] Se revisan `defer`, panic y manejo de errores.
-   [ ] Se cubren carreras, captura de variables de loop y uso correcto
    de primitivas concurrentes.
-   [ ] Se revisan contextos, deadlines y cancelación.
-   [ ] Se cubren pitfalls de JSON, HTTP, SQL y gestión de recursos si
    esos temas aparecen.
-   [ ] Se evitan sleeps arbitrarios en tests.
-   [ ] Se revisan benchmarks susceptibles a optimizaciones del
    compilador y observer effect.
-   [ ] Se explican escape analysis, allocations, false sharing y otros
    temas de rendimiento incluidos.
-   [ ] Cada error importante incluye ejemplo incorrecto, explicación,
    corrección y prueba o evidencia.

### 2.7 Libro 07 --- Cloud Native Go

-   [ ] Se explican escalabilidad, loose coupling, resiliencia,
    manageability y observabilidad.
-   [ ] Se justifica por qué Go encaja en servicios cloud native sin
    convertirlo en una afirmación absoluta.
-   [ ] Se cubren context, deadlines y timeouts.
-   [ ] Se implementan o explican retry, backoff, throttle, debounce y
    circuit breaker cuando estén en alcance.
-   [ ] Se estudian fan-in, fan-out, future y sharding.
-   [ ] Se construye un servicio Go con API, estado y persistencia.
-   [ ] Se explican idempotencia y concurrencia segura.
-   [ ] Se tratan TLS, certificados y HTTPS.
-   [ ] Se estudian dependability y factores de Twelve-Factor App.
-   [ ] Se distinguen estado de aplicación y estado de recursos.
-   [ ] Se estudian monolito, microservicios y serverless como
    decisiones arquitectónicas.
-   [ ] Se cubren acoplamiento, RPC y arquitectura hexagonal.
-   [ ] Se analizan fallos en cascada, sobrecarga, redundancia y health
    checks.
-   [ ] Se cubren configuración por entorno y feature flags.
-   [ ] Se explican los pilares de observabilidad.
-   [ ] Las herramientas externas de cloud/observabilidad cuentan con
    fake o alternativa local en Go.

### 2.8 Libro 08 --- Let's Go

-   [ ] Se cubren fundamentos de aplicaciones web con `net/http`.
-   [ ] Se explican routing, headers, query strings y `http.Handler`.
-   [ ] Se documentan estructura del proyecto, templates y archivos
    estáticos.
-   [ ] Se cubren configuración, logging e inyección de dependencias.
-   [ ] Se explica acceso SQL, pool de conexiones y transacciones cuando
    corresponda.
-   [ ] Se cubren templates dinámicos, caching y errores.
-   [ ] Se implementan middleware composables.
-   [ ] Se cubren formularios, parsing, validación y recuperación de
    errores.
-   [ ] Se explican sesiones y estado HTTP.
-   [ ] Se cubren TLS, autenticación, autorización y CSRF.
-   [ ] Se utiliza context en el ciclo de vida de requests.
-   [ ] Se cubren tests de handlers, middleware, formularios e
    integración.
-   [ ] Los ejemplos que usan bases de datos externas disponen de fake
    Go para el camino local.
-   [ ] No se exige instalar un router de terceros cuando `net/http`
    satisface el objetivo didáctico.

### 2.9 Libro 09 --- Let's Go Further

-   [ ] Se cubren fundamentos de APIs REST con Go.
-   [ ] Se explica diseño de JSON, envelopes y errores.
-   [ ] Se cubren decoding, validación y restricciones de entrada.
-   [ ] Se documentan configuración PostgreSQL y pool de conexiones
    cuando corresponda.
-   [ ] Se cubren migraciones y gestión de esquema.
-   [ ] Se implementan operaciones CRUD y actualizaciones parciales.
-   [ ] Se explica optimistic concurrency control.
-   [ ] Se cubren filtering, sorting, pagination y full-text search
    cuando estén en alcance.
-   [ ] Se implementan logging estructurado y manejo centralizado de
    errores.
-   [ ] Se cubren rate limiting y protección de API.
-   [ ] Se implementa graceful shutdown.
-   [ ] Se cubren registro, activación, tokens, autenticación y
    permisos.
-   [ ] Se explica CORS y preflight.
-   [ ] Se cubren métricas con herramientas disponibles en Go.
-   [ ] Se documentan build, versioning, calidad y despliegue.
-   [ ] Email y background processing tienen sender fake y worker Go
    local.
-   [ ] Reverse proxy, hosting y proveedores externos no son requisitos
    para ejecutar el proyecto principal.

------------------------------------------------------------------------

## 3. Auditoría pedagógica de cada concepto

Aplicar esta lista a cada carpeta o unidad conceptual.

### 3.1 Estructura mínima

-   [ ] El concepto tiene un nombre preciso y coherente con Go.
-   [ ] Existe una explicación del problema que resuelve.
-   [ ] Se explica cuándo usarlo y cuándo no usarlo.
-   [ ] Se describe el modelo mental antes de presentar código complejo.
-   [ ] Se explican las reglas del lenguaje o runtime que condicionan el
    comportamiento.
-   [ ] Se incluyen ejemplos Go completos y coherentes con la versión
    del proyecto.
-   [ ] El código puede copiarse y ejecutarse siguiendo instrucciones
    concretas.
-   [ ] Se explican entradas, salidas y efectos secundarios.
-   [ ] Se documentan errores frecuentes y casos límite.
-   [ ] Se incluyen casos de uso realistas.
-   [ ] Se incorpora pensamiento de arquitectura cuando el concepto
    afecta diseño, acoplamiento, límites o ciclo de vida.
-   [ ] Se explican trade-offs y alternativas.
-   [ ] Se incluyen pruebas que verifican el comportamiento.
-   [ ] Se relaciona el concepto con otros conceptos de la guía.
-   [ ] Se indican prerrequisitos y siguientes pasos.
-   [ ] Se identifica su relación con los libros de referencia.
-   [ ] La documentación no es una colección de fragmentos inconexos.

### 3.2 Calidad del código

-   [ ] El código compila con la versión de Go declarada.
-   [ ] Los nombres son idiomáticos y descriptivos.
-   [ ] Los paquetes tienen responsabilidades claras.
-   [ ] Las interfaces son pequeñas y necesarias.
-   [ ] Se aceptan interfaces y se retornan tipos concretos cuando sea
    adecuado.
-   [ ] Los errores se manejan explícitamente.
-   [ ] No se ignoran errores sin razón documentada.
-   [ ] Se evita el uso innecesario de `panic`.
-   [ ] Se gestionan correctamente recursos y cierres.
-   [ ] Se propaga `context.Context` en operaciones cancelables.
-   [ ] Se evita el estado global mutable salvo justificación.
-   [ ] La concurrencia tiene propiedad y ciclo de vida claros.
-   [ ] No hay goroutines sin estrategia de terminación.
-   [ ] Los comentarios explican decisiones o aspectos no obvios, no
    repiten literalmente el código.
-   [ ] El ejemplo tiene el menor nivel de complejidad necesario para
    enseñar el concepto.

### 3.3 Calidad de los ejemplos

-   [ ] Cada ejemplo tiene un objetivo de aprendizaje explícito.
-   [ ] Hay una ruta de ejecución desde el README de la unidad.
-   [ ] Se indica el directorio desde el que ejecutar comandos.
-   [ ] Se especifican requisitos previos reales.
-   [ ] No se omiten pasos imprescindibles.
-   [ ] Los resultados esperados están documentados cuando aportan
    valor.
-   [ ] Los ejemplos no dependen de datos, rutas o credenciales
    personales.
-   [ ] Se pueden repetir sin dejar residuos que afecten a la siguiente
    ejecución.
-   [ ] Los ejemplos de fallo muestran el fallo de forma controlada.
-   [ ] Las demostraciones de rendimiento separan resultado medido de
    explicación teórica.

------------------------------------------------------------------------

## 4. Auditoría de fakes, stubs y límites externos

### 4.1 Diseño de la abstracción

-   [ ] La abstracción expresa una capacidad requerida por el dominio,
    no replica toda la API del proveedor.
-   [ ] La interfaz se define cerca del consumidor cuando el diseño lo
    aconseja.
-   [ ] Los tipos de dominio no dependen de SDKs externos.
-   [ ] Los errores del adaptador se traducen a errores comprensibles
    para la aplicación.
-   [ ] La abstracción no oculta diferencias semánticas relevantes de la
    tecnología real.
-   [ ] El fake cumple el mismo contrato observable que el adaptador
    real para el alcance probado.

### 4.2 Implementación fake

-   [ ] Está escrita íntegramente en Go.
-   [ ] No requiere Docker, cloud, credenciales ni servicios de
    terceros.
-   [ ] Tiene estado y ciclo de vida controlados.
-   [ ] Permite preparar datos iniciales.
-   [ ] Permite simular errores, timeouts y respuestas vacías cuando
    corresponda.
-   [ ] Es segura para concurrencia si el contrato permite uso
    concurrente.
-   [ ] No usa `time.Sleep` como mecanismo principal de sincronización.
-   [ ] Expone mecanismos deterministas para probar escenarios.
-   [ ] Está claramente etiquetada como fake y no como implementación de
    producción.
-   [ ] Tiene pruebas propias.

### 4.3 Pruebas de contrato

-   [ ] Las pruebas verifican el comportamiento del consumidor contra el
    fake.
-   [ ] Si existe adaptador real, comparte pruebas de contrato cuando
    sea viable.
-   [ ] Se verifican errores, cancelación, timeout y cierre.
-   [ ] Se comprueba que no hay llamadas externas inesperadas.
-   [ ] La ruta local funciona en un entorno limpio.

------------------------------------------------------------------------

## 5. Auditoría de arquitectura y diseño

-   [ ] La guía distingue lógica de dominio, aplicación e
    infraestructura cuando el problema lo requiere.
-   [ ] Los límites entre paquetes son comprensibles.
-   [ ] Se evita crear capas sin una necesidad demostrable.
-   [ ] Se evita acoplar dominio a HTTP, SQL, cloud o proveedores.
-   [ ] Se documentan decisiones de arquitectura y sus motivos.
-   [ ] Se consideran simplicidad, mantenibilidad y evolvabilidad.
-   [ ] Se justifican monolito, microservicios o distribución en lugar
    de presentarlos como progresión obligatoria.
-   [ ] Se consideran latencia, disponibilidad, consistencia y coste
    operativo cuando corresponda.
-   [ ] Se identifican fallos parciales en ejercicios distribuidos.
-   [ ] Se explican idempotencia, reintentos y límites de los timeouts.
-   [ ] Se consideran sobrecarga, backpressure y cancelación.
-   [ ] Se evita afirmar que un fake local demuestra propiedades de un
    sistema distribuido real.
-   [ ] Las decisiones de rendimiento están respaldadas por perfiles o
    benchmarks cuando se afirma una mejora.

------------------------------------------------------------------------

## 6. Auditoría de testing y reproducibilidad

### 6.1 Pruebas Go

-   [ ] Los paquetes relevantes incluyen tests.
-   [ ] Se utilizan table-driven tests cuando mejoran claridad.
-   [ ] Se utilizan subtests para agrupar escenarios.
-   [ ] Los tests no dependen del orden salvo que se controle
    explícitamente.
-   [ ] Los tests paralelos no comparten estado mutable inseguro.
-   [ ] Se prueban errores y casos límite.
-   [ ] Se usan `httptest` para servidores y handlers HTTP.
-   [ ] Se utilizan fakes/stubs adecuados en lugar de servicios reales
    innecesarios.
-   [ ] Se utiliza fuzzing cuando aporta valor al parser, decoder o
    lógica de entrada.
-   [ ] Se incluyen benchmarks solo cuando existe una pregunta de
    rendimiento concreta.
-   [ ] Se utiliza el race detector en código concurrente.
-   [ ] No se confunde cobertura alta con calidad o corrección.

### 6.2 Comandos de validación

El agente debe adaptar los comandos a la estructura real. Como mínimo,
comprobar los equivalentes aplicables de:

``` bash
go version
go env
go mod tidy
go test ./...
go vet ./...
go test -race ./...
go test -cover ./...
go build ./...
```

-   [ ] Se documenta qué comandos son obligatorios y cuáles opcionales.
-   [ ] Los comandos funcionan desde una ubicación documentada.
-   [ ] `go mod tidy` no introduce dependencias inesperadas ni deja
    cambios sin explicar.
-   [ ] Las pruebas no necesitan acceso a Internet salvo que el test
    esté explícitamente clasificado como integración externa.
-   [ ] La compilación de los ejemplos no depende de archivos generados
    ausentes.
-   [ ] Los tests de integración están separados de los tests unitarios
    cuando requieren infraestructura.

### 6.3 Reproducibilidad

-   [ ] La versión de Go está declarada y es compatible con el código.
-   [ ] La estructura de módulos está documentada.
-   [ ] Los datos de prueba son locales y versionados cuando
    corresponde.
-   [ ] Los pasos de generación de código están documentados.
-   [ ] Las versiones de herramientas externas necesarias para generar
    artefactos están fijadas.
-   [ ] Existe una ruta de ejecución desde un checkout limpio.
-   [ ] Se explican las limitaciones por sistema operativo o
    arquitectura.
-   [ ] Los resultados no dependen de credenciales, variables secretas o
    recursos personales.

------------------------------------------------------------------------

## 7. Auditoría de rendimiento y complejidad

-   [ ] Se diferencia análisis asintótico de rendimiento medido.
-   [ ] Se declaran las variables de entrada y el modelo de coste.
-   [ ] Se justifican las complejidades temporales y espaciales.
-   [ ] Se identifican operaciones dominantes y costes ocultos.
-   [ ] Se tienen en cuenta allocations y presión del GC cuando sea
    pertinente.
-   [ ] Se evita extrapolar resultados de microbenchmarks directamente a
    producción.
-   [ ] Se comparan implementaciones funcionalmente equivalentes.
-   [ ] Se controla el tamaño y distribución de las entradas.
-   [ ] Se documenta el entorno de medición.
-   [ ] Se explican variaciones y ruido.
-   [ ] Se usa profiling para localizar cuellos de botella antes de
    proponer optimizaciones.
-   [ ] Se vuelve a ejecutar la suite funcional después de optimizar.
-   [ ] Se documenta cualquier trade-off de memoria, legibilidad o
    complejidad.

------------------------------------------------------------------------

## 8. Auditoría de seguridad y robustez

-   [ ] Las entradas externas se validan.
-   [ ] Los errores no filtran secretos.
-   [ ] Las credenciales no están hardcodeadas.
-   [ ] Los ejemplos TLS distinguen certificados de prueba y
    certificados de producción.
-   [ ] Se explican autenticación y autorización como problemas
    diferentes.
-   [ ] Se consideran CSRF, CORS y seguridad HTTP en los temas web
    correspondientes.
-   [ ] Se documentan límites de tamaño y timeouts en servicios.
-   [ ] Se evita confiar en datos procedentes de servicios externos.
-   [ ] Se consideran carreras y acceso concurrente a datos.
-   [ ] Se explica el alcance de los fakes: no sustituyen pruebas de
    seguridad de producción.
-   [ ] Las dependencias permitidas se revisan por vulnerabilidades.
-   [ ] Los ejemplos no contienen tokens, claves privadas ni datos
    personales reales.

------------------------------------------------------------------------

## 9. Auditoría de documentación y navegación

### README raíz

-   [ ] Explica el propósito y alcance de Artesanal Go.
-   [ ] Declara la versión de Go.
-   [ ] Explica instalación y requisitos.
-   [ ] Incluye comandos para ejecutar, probar, validar y construir.
-   [ ] Describe la estructura del repositorio.
-   [ ] Explica la organización de secciones y conceptos.
-   [ ] Documenta la política de dependencias.
-   [ ] Documenta la política de fakes y tecnologías externas.
-   [ ] Incluye el estado general de implementación sin afirmar avances
    no verificados.
-   [ ] Enlaza a las secciones y a `AUDIT.md`.

### README de cada sección

-   [ ] Explica el objetivo pedagógico de la sección.
-   [ ] Lista los conceptos y su orden recomendado.
-   [ ] Explica prerrequisitos.
-   [ ] Incluye casos de uso.
-   [ ] Incorpora pensamiento de arquitectura.
-   [ ] Describe cómo ejecutar y probar los ejemplos.
-   [ ] Identifica dependencias externas y sus fakes.
-   [ ] Enlaza a conceptos relacionados.
-   [ ] Indica qué temas son fundamentos, profundización o avanzados.

### README de cada concepto

-   [ ] Define el concepto.
-   [ ] Explica por qué existe.
-   [ ] Explica cuándo usarlo y cuándo evitarlo.
-   [ ] Incluye código Go ejecutable.
-   [ ] Explica decisiones relevantes línea a línea cuando el nivel del
    concepto lo requiera.
-   [ ] Incluye casos de uso.
-   [ ] Explica trade-offs y consecuencias arquitectónicas.
-   [ ] Incluye errores frecuentes.
-   [ ] Incluye pruebas y comandos.
-   [ ] Documenta fakes si hay dependencias externas.
-   [ ] Identifica su relación con los libros.

------------------------------------------------------------------------

## 10. Auditoría de herramientas y tecnologías no Go

Para cada tecnología detectada, registrar:

  -----------------------------------------------------------------------
  Campo                               Información requerida
  ----------------------------------- -----------------------------------
  Tecnología                          Nombre y propósito

  Tipo                                Lenguaje, runtime, servicio,
                                      infraestructura, protocolo o
                                      herramienta

  Uso                                 Qué parte del ejercicio depende de
                                      ella

  ¿Es obligatoria?                    Sí / No

  Alternativa Go                      Biblioteca estándar, implementación
                                      Go o fake

  Fake disponible                     Ruta del código Go

  Ejecución local                     Comando verificable

  Dependencia externa                 Módulo, binario, servicio o
                                      credencial

  Decisión                            Mantener, aislar, simular o
                                      eliminar
  -----------------------------------------------------------------------

-   [ ] No hay lenguajes secundarios requeridos para implementar los
    ejercicios.
-   [ ] Los servicios externos están detrás de adaptadores.
-   [ ] Las rutas de aprendizaje principales funcionan localmente.
-   [ ] Las herramientas externas de generación están justificadas y
    aisladas.
-   [ ] Los comandos shell no esconden implementaciones en otros
    lenguajes.
-   [ ] Los ejemplos de Docker/Kubernetes/cloud no se confunden con
    código Go.
-   [ ] Los protocolos y formatos externos se pueden estudiar desde
    implementaciones Go.
-   [ ] Toda excepción a la política está registrada y aprobada.

------------------------------------------------------------------------

## 11. Detección técnica en el repositorio

El agente debe inspeccionar, como mínimo:

-   [ ] Archivos `go.mod` y `go.sum` para identificar módulos y
    versiones.
-   [ ] Archivos `.go` para comprobar el lenguaje de implementación.
-   [ ] Archivos `.py`, `.js`, `.ts`, `.java`, `.rs`, `.sh`, `.rb`,
    `.php` y similares para detectar código secundario.
-   [ ] `Dockerfile`, `docker-compose.yml`, manifiestos Kubernetes y
    Helm para detectar infraestructura obligatoria.
-   [ ] Makefiles y scripts para detectar lógica no Go.
-   [ ] CI workflows para detectar runtimes, descargas y servicios
    externos.
-   [ ] Imports de cada paquete para identificar dependencias reales.
-   [ ] Tests para comprobar si dependen de red, credenciales o
    servicios externos.
-   [ ] Documentación para localizar instrucciones incompatibles con la
    política.

Comandos iniciales orientativos:

``` bash
find . -name go.mod -o -name go.sum
find . -type f \( -name '*.go' -o -name '*.py' -o -name '*.js' -o -name '*.ts' -o -name '*.java' -o -name '*.rs' -o -name '*.sh' \)
grep -R --include='go.mod' -nE '^[[:space:]]*(require|replace)|^[[:space:]]+[^/[:space:]]+/' .
go list -m all
go list -deps ./...
```

Los comandos son puntos de partida: el agente debe adaptarlos a la
plataforma y estructura real, evitar directorios generados o vendor
cuando proceda y no interpretar la mera presencia de un archivo como
prueba automática de incumplimiento. Un script puede ser legítimo como
orquestación; debe inspeccionarse su contenido.

------------------------------------------------------------------------

## 12. Matriz de trazabilidad bibliográfica

Crear o mantener una tabla con una fila por concepto de la guía:

  -----------------------------------------------------------------------------
  Sección     Concepto de Libro(s)         Tema(s) de   Evidencia   Estado
              Artesanal   relacionado(s)   referencia   en la guía  
              Go                                                    
  ----------- ----------- ---------------- ------------ ----------- -----------
                                                                    

  -----------------------------------------------------------------------------

-   [ ] Todos los conceptos tienen trazabilidad o están identificados
    como ampliaciones.
-   [ ] Las relaciones múltiples se registran sin duplicar
    artificialmente conceptos.
-   [ ] Se identifican conceptos de referencia que no aparecen en la
    guía.
-   [ ] Las omisiones se clasifican por importancia y motivo.
-   [ ] Se detectan duplicidades entre secciones.
-   [ ] Se detectan contradicciones entre explicaciones de distintos
    conceptos.
-   [ ] Se conserva la terminología técnica de los libros cuando sea
    útil.
-   [ ] La matriz no se usa para afirmar que un concepto está cubierto
    si solo aparece nombrado.

------------------------------------------------------------------------

## 13. Clasificación de hallazgos

Asignar severidad a cada problema:

### Crítica

-   Implementación principal en un lenguaje distinto de Go.
-   Dependencia externa no autorizada necesaria para el recorrido
    principal.
-   Ejercicio principal imposible de ejecutar sin infraestructura
    externa y sin fake.
-   Código que no compila o que presenta errores graves de
    seguridad/corrección.
-   Explicación que enseña un comportamiento incorrecto del lenguaje.

### Alta

-   Concepto central sin implementación o prueba cuando se promete una
    demostración práctica.
-   Fake que no reproduce el contrato que el ejercicio necesita.
-   Concurrencia con carreras, fugas o bloqueos.
-   Instrucciones de ejecución incompletas o falsas.
-   Arquitectura que acopla innecesariamente dominio a infraestructura.

### Media

-   Concepto explicado superficialmente.
-   Ausencia de casos de uso o trade-offs.
-   Tests insuficientes para casos límite.
-   Falta de trazabilidad bibliográfica.
-   Documentación de sección o concepto incompleta.

### Baja

-   Nombres, enlaces o formato inconsistentes.
-   Repeticiones menores.
-   Mejoras de navegación o claridad que no afectan la corrección.

------------------------------------------------------------------------

## 14. Informe final obligatorio

Al finalizar la auditoría, generar un informe con esta estructura:

``` markdown
# Resultado de auditoría — Artesanal Go

## 1. Resumen ejecutivo
- Estado global:
- Secciones inspeccionadas:
- Conceptos inspeccionados:
- Criterios cumplidos:
- Incumplimientos:
- No verificables:

## 2. Cumplimiento de las reglas obligatorias
- Go como lenguaje único:
- Política de dependencias:
- Fakes de tecnologías externas:
- Ejecución local:
- Calidad de pruebas:

## 3. Hallazgos críticos y altos
| ID | Severidad | Archivo | Hallazgo | Evidencia | Corrección |
|---|---|---|---|---|---|

## 4. Cobertura de los nueve libros
| Libro | Cobertura | Omisiones relevantes | Observaciones |
|---|---|---|---|

## 5. Dependencias y tecnologías externas
| Tecnología/módulo | Motivo | Permitido | Fake Go | Acción |
|---|---|---|---|---|

## 6. Ejecución y pruebas
- Comandos ejecutados:
- Resultados:
- Comandos no ejecutados y motivo:
- Limitaciones del entorno:

## 7. Plan de corrección priorizado
1. Bloqueantes
2. Importantes
3. Mejoras pedagógicas
4. Mejoras de documentación

## 8. Conclusión
- ¿La guía cumple el contrato Go-first?
- ¿Puede ejecutarse localmente?
- ¿Es fiel al contexto de los nueve libros?
- ¿Qué impide considerarla aprobada?
```

------------------------------------------------------------------------

## 15. Criterios de aprobación

La guía solo puede declararse **APROBADA** cuando se cumplan todos estos
puntos:

-   [ ] No existen incumplimientos críticos.
-   [ ] No existen dependencias externas no autorizadas en el recorrido
    principal.
-   [ ] La lógica de implementación y los ejemplos principales están en
    Go.
-   [ ] Las tecnologías externas necesarias para los ejercicios tienen
    fakes Go o una alternativa local equivalente.
-   [ ] Los ejemplos incluidos en el alcance compilan y sus pruebas
    pasan.
-   [ ] Los ejercicios concurrentes relevantes superan las
    comprobaciones aplicables del race detector.
-   [ ] Existe trazabilidad razonable con los nueve libros.
-   [ ] Las omisiones relevantes están identificadas y justificadas.
-   [ ] Los README permiten orientarse y ejecutar el material.
-   [ ] Las afirmaciones de rendimiento están respaldadas por mediciones
    reproducibles.
-   [ ] Las limitaciones y excepciones están documentadas.

Estados globales posibles:

-   **APROBADA:** cumple todos los criterios obligatorios y no tiene
    hallazgos críticos o altos pendientes.
-   **APROBADA CON OBSERVACIONES:** no hay incumplimientos críticos; las
    observaciones pendientes no invalidan el recorrido principal y están
    documentadas.
-   **NO APROBADA:** existe al menos un incumplimiento crítico, una
    dependencia prohibida necesaria, una ruta principal no ejecutable o
    una carencia sustancial de corrección.
-   **NO VERIFICABLE:** faltan archivos, herramientas o condiciones para
    obtener evidencia suficiente. No equivale a aprobación.

------------------------------------------------------------------------

## 16. Principio rector

Artesanal Go debe enseñar a **pensar, diseñar, implementar, probar y
operar software con Go**.

Las tecnologías externas pueden aparecer como contexto arquitectónico,
contratos, protocolos o sistemas reales. Sin embargo, no deben desplazar
a Go como herramienta de aprendizaje ni bloquear la ejecución local de
la guía.

**Si una demostración necesita un sistema externo, primero debe existir
una forma de demostrar el comportamiento relevante mediante código Go y
un fake controlado.**
