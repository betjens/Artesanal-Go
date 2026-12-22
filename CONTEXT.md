Learning Go — Concept Index
01. Go Environment & Tooling
- Go installation and environment setup
- Go modules
- Go build
- Go run
- Go fmt
- Go vet
- Go tooling
- Makefiles
- Go Playground
- Go compatibility and versioning
- Cross-compilation
- Build tags
- Go generate
- Code quality tools and linters
- Dependency vulnerability scanning
- Embedding files with embed
02. Types & Declarations
- Predeclared types
- Zero values
- Boolean types
- Numeric types
- Strings
- Runes and bytes
- Literals
- Type conversions
- Typed and untyped constants
- Variable declarations (var vs :=)
- Constant declarations
- Variable and constant naming
- Unused variables
03. Composite Types & Data Structures
- Arrays
- Slices
- Slice length and capacity
- Slice creation with make
- Slice manipulation with append
- Slice copying with copy
- Slice expressions
- Slice-to-array conversions
- Array-to-slice conversions
- Slice memory behavior
- Maps
- Map operations (read, write, delete)
- Map existence checks (comma ok)
- Maps as sets
- Structs
- Anonymous structs
- Struct comparison and conversion
- Strings, runes and bytes manipulation
04. Control Flow & Scope
- Blocks and lexical scope
- Variable shadowing
- Conditional statements (if)
- For loops
- For-range loops
- Infinite loops
- Break and continue
- Loop labels
- Switch statements
- Expressionless switch
- Choosing between if and switch
- Goto
05. Functions & Closures
- Function declaration and invocation
- Parameters and return values
- Multiple return values
- Named return values
- Variadic functions
- Simulating optional parameters
- Function values
- Function types
- Anonymous functions
- Closures
- Higher-order functions
- Functions as parameters
- Functions as return values
- Defer
- Call by value
06. Pointers & Memory Management
- Pointer fundamentals
- Pointer declaration and dereferencing
- Pointer parameters
- Pointer receivers
- Mutable parameters
- Zero value vs nil
- Maps vs slices memory behavior
- Slices as buffers
- Pointer performance considerations
- Garbage collector
- Garbage collection optimization
- Garbage collector tuning
07. Types, Methods & Interfaces
- Type declarations
- Custom types
- Methods
- Value receivers
- Pointer receivers
- Nil receivers
- Methods vs functions
- Composition
- Embedding
- Enumerations with iota
- Interfaces
- Implicit interfaces
- Interface embedding
- Interface composition
- Accept interfaces, return structs
- Interfaces and nil
- Empty interface (any)
- Type assertions
- Type switches
- Function types as interfaces
- Dependency injection
- Go and object-oriented programming
08. Generics
- Generic functions
- Generic types
- Type parameters
- Type constraints
- Generic interfaces
- Type inference
- Type sets
- Type terms
- Comparable constraint
- Generic data structures
- Generic algorithms
- Generics and standard library
- Idiomatic generics
09. Error Handling
- Error handling fundamentals
- Errors as values
- Simple errors
- Sentinel errors
- Custom errors
- Error wrapping
- Multiple error wrapping
- Error inspection (errors.Is)
- Error type inspection (errors.As)
- Error handling with defer
- Panic
- Recover
- Stack traces
10. Modules, Packages & Dependencies
- Repositories, modules and packages
- go.mod
- go.sum
- Package creation
- Package imports and exports
- Package naming
- Package documentation
- Internal packages
- Circular dependencies
- Module organization
- API organization and refactoring
- Initialization with init
- Third-party dependencies
- Dependency versioning
- Minimal Version Selection
- Dependency updates
- Vendoring
- Private repositories
- Go workspaces
- Module proxy servers
- Publishing Go modules
- Semantic versioning
- Retracting module versions
11. Go Tooling & Development Workflow
- Go command-line tools
- go run
- go install
- goimports
- Static analysis
- staticcheck
- revive
- golangci-lint
- govulncheck
- go generate
- Build information
- Cross-compilation
- Build tags
- Go version compatibility
12. Concurrency
- Concurrency fundamentals
- Goroutines
- Channels
- Buffered channels
- Unbuffered channels
- Channel communication
- Channel iteration
- Channel closing
- Channel behavior
- Select statements
- Concurrency patterns
- Goroutine lifecycle
- Goroutine cleanup
- Context-based cancellation
- Backpressure
- Timeouts
- WaitGroups
- Once (sync.Once)
- Mutexes
- Atomic operations
- Channels vs mutexes
- Concurrent loops and variable capture
- Combining concurrency primitives
13. Standard Library
- io
- Readers and writers
- time
- Monotonic time
- Timers
- Timeouts
- encoding/json
- Struct tags
- JSON marshaling
- JSON unmarshaling
- JSON streams
- Custom JSON parsing
- net/http
- HTTP clients
- HTTP servers
- Response controllers
- Structured logging
14. Context
- Context fundamentals
- Context values
- Context propagation
- Context cancellation
- Context deadlines
- Context timeouts
- Custom cancellation
- Context integration with goroutines
15. Testing
- Unit testing
- Test functions
- Test failures and assertions
- Setup and teardown
- Environment variables in tests
- Test fixtures and sample data
- Test caching
- Public API testing
- Comparing results with go-cmp
- Table-driven tests
- Parallel tests
- Code coverage
- Fuzz testing
- Benchmarks
- Stubs
- HTTP testing with httptest
- Integration testing
- Build tags in tests
- Race detector
16. Advanced Go: Reflection, Unsafe & Cgo
- Reflection fundamentals
- Types, kinds and values
- Creating values with reflection
- Reflection and interfaces
- Reflection-based serialization
- Dynamic function generation
- Dynamic struct generation
- Reflection limitations
- unsafe package
- Memory size and offsets
- Binary data conversion
- Accessing unexported fields
- Unsafe tools
- Cgo fundamentals
- Go and C interoperability

Libro 02 — Concurrency in Go
01. Concurrency Fundamentals
- Concurrency vs Parallelism
- Why concurrency is difficult
- Race conditions
- Atomicity
- Memory synchronization
- Deadlocks
- Livelocks
- Starvation
- Concurrency safety
- Simplicity in concurrent systems
02. Concurrency Models
- Communicating Sequential Processes (CSP)
- CSP fundamentals
- Go concurrency philosophy
- Communication vs shared memory
- Modeling concurrent systems
03. Goroutines & Synchronization
- Goroutines
- Goroutine lifecycle
- Goroutine synchronization
- WaitGroup
- Mutex
- RWMutex
- Cond
- Once
- Pool
- Atomic operations
- GOMAXPROCS
04. Channels & Communication
- Channel fundamentals
- Unbuffered channels
- Buffered channels
- Channel direction
- Channel operations
- Channel closing
- Select statements
- Channel synchronization
- Channel communication patterns
05. Concurrency Patterns
Esta es una de las partes más interesantes del libro.
- Confinement
- For-select loops
- Goroutine leak prevention
- Or-channel
- Or-done-channel
- Pipelines
- Pipeline construction best practices
- Generators
- Fan-out
- Fan-in
- Tee-channel
- Bridge-channel
- Queuing
- Concurrent error handling
06. Context & Lifecycle Management
- Context fundamentals
- Context propagation
- Cancellation
- Timeouts
- Goroutine termination
- Goroutine cleanup
- Context-based cancellation
- Resource lifecycle management
07. Concurrency at Scale
- Error propagation
- Timeout strategies
- Cancellation strategies
- Heartbeats
- Replicated requests
- Rate limiting
- Goroutine health monitoring
- Goroutine recovery
- Fault tolerance
- Resilient concurrent systems
08. Go Runtime & Scheduling
- Go scheduler
- Work stealing
- Task scheduling
- Continuation stealing
- Goroutine scheduling
- Runtime concurrency model
- Runtime and developer abstractions

Libro 03 — Distributed Services with Go
01. Distributed Systems Fundamentals
- Distributed systems fundamentals
- JSON over HTTP services
- Service architecture
- Service-to-service communication
- Distributed commit logs
- Log-based data storage
- Data replication
- Distributed service design
02. Data Serialization & Protocol Buffers
- Data serialization
- JSON serialization
- Protocol Buffers
- Domain modeling with Protobuf
- Protobuf schemas
- Protobuf compiler (protoc)
- Generated Go code
- Working with generated types
- Schema-based communication
03. Logs & Storage
- Log fundamentals
- Commit logs
- Append-only logs
- Log structure
- Log records
- Log segments
- Log indexing
- Log persistence
- Log reading and writing
- Log storage package
04. Networking & Communication
- HTTP servers
- HTTP clients
- JSON over HTTP APIs
- REST API testing
- gRPC fundamentals
- gRPC service definitions
- gRPC servers
- gRPC clients
- Service registration
- RPC communication
- Multiplexing multiple services on one port
05. Security & Access Control
- Transport Layer Security (TLS)
- Server authentication
- Client authentication
- Mutual TLS (mTLS)
- Authentication
- Authorization
- Access Control Lists (ACL)
- Securing service-to-service communication
06. Observability & Telemetry
- Observability fundamentals
- Telemetry data
- Telemetry types
- Service instrumentation
- System observability
- Monitoring distributed services
07. Service Discovery & Replication
- Service discovery fundamentals
- Server-to-server discovery
- Embedded service discovery
- Serf
- Service registration
- Service lookup
- Discovered service communication
- Log replication
- End-to-end service discovery testing
08. Distributed Coordination & Consensus
- Distributed coordination
- Consensus algorithms
- Raft consensus
- Raft fundamentals
- Raft implementation
- Leader-based coordination
- Distributed log replication
- Multiple services on a single port
09. Load Balancing
- Load balancing fundamentals
- Load-balancing strategies
- Client-side load balancing
- gRPC load balancing
- Server discovery
- Service resolution
- Request routing
- Load-balancing pickers
- End-to-end load-balancing tests
10. Containers & Deployment
- Kubernetes fundamentals
- Local Kubernetes development
- kubectl
- Kind
- Docker images
- Containerization
- CLI agents
- Helm charts
- Kubernetes configuration
- Service deployment
- Fully Qualified Domain Names (FQDN)
- Raft service advertisement
11. Cloud & Distributed Infrastructure
- Cloud Kubernetes clusters
- Google Kubernetes Engine (GKE)
- Custom Kubernetes controllers
- Metacontroller
- Internet-facing service deployment
- Distributed application deployment

Libro 04 — Efficient Go
01. Performance Fundamentals
- Software efficiency
- Performance fundamentals
- Efficiency misconceptions
- Readability vs performance
- Premature optimization
- Horizontal scaling vs optimization
- Performance requirements
- Resource-aware efficiency requirements
- Optimization strategies
- Efficiency-aware development workflow
- Functionality phase vs efficiency phase
02. Go Language & Runtime Internals
- Go runtime fundamentals
- Go compiler
- Compilation process
- Assembly fundamentals
- Go language performance characteristics
- Object-oriented programming in Go
- Generics and performance
- Runtime architecture
- Go portability and compatibility
03. CPU Architecture & Execution
- Modern CPU architecture
- CPU instruction execution
- Assembly
- CPU and memory wall
- Cache hierarchy
- CPU caching
- Instruction pipelining
- Out-of-order execution
- Hyper-threading
- Operating system scheduler
- Go runtime scheduler
- CPU resource utilization
- Concurrency and CPU utilization
- GOMAXPROCS
04. Memory Management
- Physical memory
- Virtual memory
- Operating system memory management
- Memory mapping
- mmap syscall
- Go memory management
- Values and pointers
- Memory blocks
- Go memory allocator
- Memory allocations
- Garbage collection
- Garbage collector behavior
- Memory usage optimization
05. Performance Observability
- Performance observability
- Instrumentation
- Latency measurement
- Structured logging
- Distributed tracing
- Metrics
- Metric semantics
- Latency metrics
- CPU metrics
- Memory metrics
- Performance monitoring
06. Complexity Analysis & Performance Assessment
- Algorithmic complexity
- Estimated efficiency complexity
- Big O notation
- Practical complexity analysis
- Efficiency requirements
- Performance assessment
- Functional testing vs performance testing
- Benchmark reliability
- Benchmark reproducibility
- Performance nondeterminism
- Production-like testing environments
07. Benchmarking
- Benchmark fundamentals
- Go benchmarks
- Microbenchmarks
- Macrobenchmarks
- End-to-end benchmarks
- Benchmark inputs
- Benchmark result interpretation
- Benchmark variance
- Benchmark correctness
- Compiler optimizations and benchmarks
- Memory management and benchmarks
- Benchmarking in production
- Benchmarking workflows
08. Profiling & Bottleneck Analysis
- Root cause analysis
- Go profiling
- pprof
- Profile formats
- go tool pprof
- Profile capture
- Profile instrumentation
- Heap profiling
- Goroutine profiling
- CPU profiling
- Off-CPU profiling
- Profile comparison
- Profile aggregation
- Continuous profiling
- Profile sharing
09. Performance Optimization Techniques
- Latency optimization
- Memory optimization
- Streaming algorithms
- String processing optimization
- Byte manipulation optimization
- Parsing optimization
- Scanner optimization
- Allocation reduction
- Algorithm optimization
- Concurrency-based optimization
- Worker distribution
- Sharding
- Streamed sharding
- Coordination-free worker approaches
10. Memory & Resource Optimization Patterns
- Do less work
- Space-time tradeoffs
- Functionality-performance tradeoffs
- Three Rs optimization method
- Reduce allocations
- Reuse memory
- Recycle resources
- Resource lifecycle management
- Goroutine lifecycle management
- Resource cleanup
- Preallocation
- Memory pooling
- sync.Pool
- Array memory considerations
- Resource leak prevention

Libro 05 — Designing Data-Intensive Applications
01. Data Systems Architecture
- Operational systems (OLTP)
- Analytical systems (OLAP)
- Transaction processing
- Data analytics
- Data warehouses
- Systems of record
- Derived data
- Cloud vs self-hosting
- Cloud-native architecture
- Distributed vs single-node systems
- Microservices
- Serverless architecture
- Distributed systems trade-offs
02. Nonfunctional Requirements
- Performance requirements
- Latency and response time
- Average, median and percentiles
- Response time metrics
- Reliability
- Fault tolerance
- Hardware and software failures
- Scalability
- Load characterization
- Shared-memory architecture
- Shared-disk architecture
- Shared-nothing architecture
- Maintainability
- Operability
- Simplicity
- Evolvability
03. Data Models & Query Languages
- Relational data models
- Document data models
- Object-relational mismatch
- Normalization
- Denormalization
- Joins
- One-to-many relationships
- Many-to-many relationships
- Star and snowflake schemas
- Graph data models
- Property graphs
- Cypher
- Graph queries in SQL
- Triple stores
- SPARQL
- Datalog
- GraphQL
- Event sourcing
- CQRS
- DataFrames
- Matrices and arrays
04. Storage & Retrieval
- OLTP storage
- Storage engines
- Indexing fundamentals
- Log-structured storage
- B-Trees
- LSM-Trees
- B-Tree vs LSM-Tree
- Multicolumn indexes
- Secondary indexes
- In-memory databases
- Analytical storage
- Column-oriented storage
- Data warehouses
- Query execution
- Query compilation
- Vectorization
- Materialized views
- Data cubes
- Multidimensional indexes
- Full-text search
- Vector embeddings
05. Data Encoding & Evolution
- Data serialization
- Language-specific formats
- JSON
- XML
- Binary formats
- Protocol Buffers
- Avro
- Schema evolution
- Schema compatibility
- Dataflow through databases
- Dataflow through services
- REST
- RPC
- Durable execution
- Workflow engines
- Event-driven architectures
06. Replication
- Replication fundamentals
- Single-leader replication
- Synchronous replication
- Asynchronous replication
- Follower initialization
- Node failure handling
- Replication logs
- Replication lag
- Replication consistency
- Multi-leader replication
- Geographically distributed replication
- Local-first software
- Conflict detection
- Conflict resolution
- Leaderless replication
- Multi-region databases
- Concurrent writes
07. Sharding & Partitioning
- Sharding fundamentals
- Sharding trade-offs
- Multitenancy
- Key-value partitioning
- Range-based sharding
- Hash-based sharding
- Workload skew
- Hot spots
- Rebalancing
- Automatic partition rebalancing
- Request routing
- Secondary indexes
- Local secondary indexes
- Global secondary indexes
08. Transactions & Consistency
- Transaction fundamentals
- ACID properties
- Single-object operations
- Multi-object transactions
- Isolation levels
- Read committed
- Snapshot isolation
- Repeatable read
- Lost updates
- Write skew
- Phantom reads
- Serializability
- Serial execution
- Two-phase locking
- Serializable snapshot isolation
- Distributed transactions
- Two-phase commit (2PC)
- Cross-system transactions
- Exactly-once message processing
09. Distributed Systems Fundamentals
- Partial failures
- Network reliability
- TCP limitations
- Network fault detection
- Timeouts
- Unbounded delays
- Synchronous vs asynchronous networks
- Distributed clocks
- Monotonic clocks
- Wall-clock time
- Clock synchronization
- Clock accuracy
- Process pauses
- Distributed knowledge
- Majority voting
- Distributed locks
- Leases
- Byzantine faults
- System models
- Formal methods
- Randomized testing
10. Consistency & Consensus
- Linearizability
- Linearizable operations
- Linearizability trade-offs
- Linearizable system implementation
- Logical clocks
- ID generation
- Linearizable ID generators
- Consensus fundamentals
- Consensus algorithms
- Consensus in practice
- Coordination services
11. Batch Processing
- Batch processing fundamentals
- Unix data processing tools
- Log analysis
- Command pipelines
- Sorting
- In-memory aggregation
- Distributed batch processing
- Distributed filesystems
- Object storage
- Job orchestration
- MapReduce
- Dataflow engines
- Data shuffling
- Distributed joins
- Grouping
- Query languages
- DataFrames
- ETL
- Analytics processing
- Machine learning pipelines
- Serving derived data
12. Stream Processing
- Event streams
- Messaging systems
- Log-based message brokers
- Databases and streams
- Data synchronization
- Change Data Capture (CDC)
- Immutable data
- Stream processing
- Event-driven processing
- Event time
- Processing time
- Stream joins
- Stream fault tolerance
13. Streaming Systems Architecture
- Data integration
- Data derivation
- Batch vs stream processing
- Unbundling databases
- Composing storage technologies
- Dataflow-oriented application design
- Derived state
- Data correctness
- End-to-end correctness
- Database constraints
- Data integrity
- Data timeliness
- Verification
14. Data Ethics & Governance
- Predictive analytics
- Bias and discrimination
- Responsibility and accountability
- Feedback loops
- Privacy
- Tracking
- Surveillance
- Consent
- Freedom of choice
- Data protection
- Data ownership
- Data governance
- Legislation and self-regulation

Libro 06 — 100 Go Mistakes and How to Avoid Them
01. Code & Project Organization
- Variable shadowing
- Unnecessary nested code
- init function usage
- Getters and setters
- Interface pollution
- Interface design
- Producer-side interfaces
- Returning interfaces
- Empty interfaces (any)
- Appropriate use of generics
- Type embedding pitfalls
- Functional options pattern
- Configuration structs
- Builder pattern
- Project organization
- Package organization
- Utility packages
- Package name collisions
- Code documentation
- Linters and static analysis
02. Data Types & Data Structures
- Octal literals
- Integer overflow
- Floating-point precision
- Slice length and capacity
- Efficient slice initialization
- Nil vs empty slices
- Slice emptiness checks
- Slice copying
- Slice append side effects
- Slice memory leaks
- Slice capacity retention
- Pointers inside slices
- Efficient map initialization
- Map memory leaks
- Value comparison
03. Control Structures
- Range loop value copying
- Range loop argument evaluation
- Pointer elements in range loops
- Map iteration ordering
- Map modification during iteration
- Break statement behavior
- Defer inside loops
04. Strings
- Runes and UTF-8
- String iteration
- String trimming
- Efficient string concatenation
- String conversions
- Substring memory leaks
05. Functions & Methods
- Pointer vs value receivers
- Named return parameters
- Named return side effects
- Nil receiver behavior
- Function parameter design
- Defer argument evaluation
- Defer receiver evaluation
06. Error Management
- Panic misuse
- Error wrapping
- Error type checking
- Error value checking
- Double error handling
- Ignored errors
- Deferred error handling
07. Concurrency Fundamentals
- Concurrency vs parallelism
- Concurrency and performance
- Go scheduler
- Parallel algorithms
- Channels vs mutexes
- Data races
- Race conditions
- Go memory model
- Workload characteristics
- Context fundamentals
- Context deadlines
- Cancellation signals
- Context values
- Context cancellation handling
08. Concurrency Patterns & Synchronization
- Context propagation
- Goroutine lifecycle
- Goroutine termination
- Goroutines and loop variables
- Select nondeterminism
- Notification channels
- Nil channels
- Channel capacity
- String formatting side effects
- Data races with append
- Mutexes with slices and maps
- WaitGroup misuse
- Cond synchronization
- Errgroup
- Copying synchronization primitives
09. Standard Library
- Time duration handling
- time.After and memory management
- JSON serialization pitfalls
- Struct embedding and JSON
- Monotonic clocks
- map[string]any
- SQL connection management
- SQL connection pools
- Prepared statements
- SQL NULL values
- SQL row iteration errors
- Resource cleanup
- HTTP response handling
- HTTP client configuration
- HTTP server configuration
10. Testing
- Test categorization
- Build tags
- Environment variables in tests
- Short test mode
- Race detector
- Parallel test execution
- Test shuffling
- Table-driven tests
- Avoiding sleeps in tests
- Time-dependent testing
- httptest
- iotest
- Benchmark correctness
- Benchmark timer management
- Microbenchmark limitations
- Compiler optimizations in benchmarks
- Observer effect
- Code coverage
- External package testing
- Test utility functions
- Setup and teardown
11. Performance & Optimization
- CPU architecture
- CPU caches
- Cache lines
- Array of structs vs struct of arrays
- Predictability
- Cache placement
- False sharing
- Instruction-level parallelism
- Data alignment
- Stack vs heap
- Escape analysis
- Allocation reduction
- API design for performance
- Compiler optimizations
- Memory pooling
- sync.Pool
- Function inlining
- Go diagnostics
- Profiling
- Execution tracer
- Garbage collector
- GC optimization
- Go in Docker
- Go in Kubernetes

Libro 07 — Cloud Native Go: Building Reliable Services in Unreliable Environments
1. Scalability — escalabilidad.
2. Loose Coupling — bajo acoplamiento.
3. Resilience — resiliencia.
4. Manageability — capacidad de gestión.
5. Observability — observabilidad.
1. Cloud Native Fundamentals
- Qué es una aplicación Cloud Native.
- Evolución y motivación de las aplicaciones cloud native.
- Escalabilidad.
- Bajo acoplamiento.
- Resiliencia.
- Capacidad de gestión.
- Observabilidad.
- Por qué Go encaja en el desarrollo cloud native:
  - Composition y structural typing.
  - Comprehensibility.
  - CSP-style concurrency.
  - Fast builds.
  - Linguistic stability.
  - Memory safety.
  - Performance.
  - Static linking.
  - Static typing.
2. Go Language Foundations
- Tipos básicos, variables y constantes.
- Zero values y blank identifier.
- Arrays, slices y maps.
- Pointers.
- Estructuras de control.
- Error handling.
- Functions, variadic functions y closures.
- Structs, methods e interfaces.
- Composition y type embedding.
- Goroutines, channels y select.
3. Cloud Native Patterns
- Context package.
- Context deadlines y timeouts.
- Request-scoped values.
- Stability patterns:
  - Circuit breaker.
  - Debounce.
  - Retry.
  - Throttle.
  - Timeout.
- Concurrency patterns:
  - Fan-in.
  - Fan-out.
  - Future.
  - Sharding.
4. Building a Cloud Native Service
- Conceptos de Key-Value Store.
- Requirements.
- Idempotence.
- Core functionality.
- API básica.
- Monolithic service.
- HTTP server con net/http.
- HTTP server con gorilla/mux.
- RESTful service.
- Concurrency-safe data structures.
- Persistencia del estado.
- Transaction logs.
- Persistencia mediante archivos.
- Persistencia en una base de datos externa.
- Transport Layer Security (TLS).
- Certificados y claves privadas.
- HTTPS.
- Docker.
- Containerización del servicio.
- Persistencia de datos externos al contenedor.
5. Dependability & Twelve-Factor App
- Dependability: qué significa y por qué importa.
- Fault prevention.
- Fault tolerance.
- Fault removal.
- Fault forecasting.
- Relación entre desarrollo y operaciones.
- Los doce factores de una aplicación:
  1. Codebase.
  2. Dependencies.
  3. Configuration.
  4. Backing Services.
  5. Build, Release, Run.
  6. Processes.
  7. Data Isolation.
  8. Scalability.
  9. Disposability.
  10. Development/Production Parity.
  11. Logs.
  12. Administrative Processes.
6. Scalability
- Qué es la escalabilidad.
- Diferentes formas de escalar.
- Cuatro cuellos de botella habituales.
- Estado y ausencia de estado (state vs statelessness).
- Application state vs resource state.
- Ventajas de los servicios stateless.
- Eficiencia antes de escalar.
- Caching con LRU Cache.
- Sincronización eficiente.
- Memory leaks y agotamiento de memoria.
- Arquitecturas:
  - Monolith.
  - Microservices.
  - Serverless.
7. Loose Coupling & Service Communication
- Tight coupling y sus diferentes formas.
- Comunicación entre servicios.
- Request-response messaging.
- HTTP con net/http.
- Remote Procedure Calls (RPC).
- gRPC.
- Plugins locales con plugin.
- Sistema de plugins de HashiCorp mediante RPC.
- Hexagonal Architecture.
- Implementación de un servicio con arquitectura hexagonal.
8. Resilience & Fault Tolerance
- Importancia de la resiliencia.
- Qué significa que un sistema falle.
- Diseño de sistemas resilientes.
- Cascading failures.
- Prevención de sobrecarga.
- Reintentos de peticiones.
- Backoff algorithms.
- Circuit breaking.
- Timeouts.
- Idempotence.
- Service redundancy.
- Diseño para redundancia.
- Autoscaling.
- Health checks.
- Tipos de health checks.
- Failing open.
9. Manageability & Configuration
- Qué es la capacidad de gestión.
- Configuración de aplicaciones.
- Buenas prácticas de configuración.
- Environment variables.
- Command-line arguments.
- Configuration files.
- Viper.
- Feature flags.
- Evolución de los feature flags:
  - Implementación inicial.
  - Flags hard-coded.
  - Flags configurables.
  - Dynamic feature flags.
10. Observability & Telemetry
- Qué es la observabilidad.
- Por qué necesitamos observabilidad.
- Observability vs traditional monitoring.
- Three pillars of observability.
- OpenTelemetry:
  - Componentes.
  - Tracing.
  - Instrumentación con OpenTelemetry.
  - Metrics.
  - Push vs pull metric collection.
  - Instrumentación de métricas.
  - Logging.
- Buenas prácticas de logging.
- Paquete estándar log.
- Zap.

Libro 08 — Let's Go, de Alex Edwards
1. Web Application Fundamentals
Capítulo 2 — Foundations
- Project setup y creación de módulos.
- Fundamentos de aplicaciones web.
- Routing de peticiones.
- HTTP headers.
- URL query strings.
- Estructura y organización del proyecto.
- HTML templating e inheritance.
- Static files.
- http.Handler interface.
2. Configuration, Logging & Dependency Injection
- Gestión de configuración.
- Leveled logging.
- Dependency injection.
- Centralized error handling.
- Aislamiento de las rutas de la aplicación.
3. Database Integration & SQL
- Configuración de MySQL.
- Instalación de database drivers.
- Modules y reproducible builds.
- Database connection pools.
- Diseño de database models.
- Ejecución de SQL statements.
- Single-record queries.
- Multiple-record queries.
- Transactions y otros detalles.
4. Dynamic HTML Templates
- Mostrar datos dinámicos.
- Template actions y functions.
- Caching de templates.
- Captura de runtime errors.
- Common dynamic data.
- Custom template functions.
5. HTTP Middleware
- Cómo funciona middleware.
- Security headers.
- Request logging.
- Panic recovery.
- Composable middleware chains.
6. Advanced HTTP Routing
- Elección de un router.
- Clean URLs.
- Routing basado en métodos HTTP.
7. HTML Forms & Validation
- Configuración de HTML forms.
- Parsing de form data.
- Validación de datos.
- Mostrar errores y recuperar los valores introducidos.
- Validation helpers.
- Automatic form parsing.
8. Sessions & Stateful HTTP
- Elección de un session manager.
- Configuración del session manager.
- Gestión de datos de sesión.
9. HTTP Security & TLS
- Generación de certificados TLS autofirmados.
- Servidor HTTPS.
- Configuración HTTPS.
- Connection timeouts.
10. Authentication & Authorization
- Configuración de rutas.
- Users model.
- Registro de usuarios.
- Password encryption.
- Login.
- Logout.
- Authorization.
- CSRF protection.
11. Request Context
- Funcionamiento del request context.
- Uso del contexto para authentication y authorization.
12. Optional Go Features
- Embedded files.
- Generics.
13. Testing Web Applications
- Unit testing y sub-tests.
- Testing HTTP handlers y middleware.
- End-to-end testing.
- Personalización de la ejecución de tests.
- Mocking dependencies.
- Testing HTML forms.
- Integration testing.
- Profiling test coverage.
14. Guided Exercises
- Añadir una página About.
- Añadir un debug mode.
- Testear el handler snippetCreate.
- Añadir una página Account.
- Redirigir al usuario adecuadamente después del login.
- Implementar el cambio de contraseña.

Libro 09 — Let's Go Further, de Alex Edwards
1. REST API Fundamentals
- Project setup y skeleton structure.
- Basic HTTP server.
- API endpoints.
- RESTful routing.
2. JSON API Design & Serialization
- Fixed-format JSON.
- JSON encoding.
- Encoding structs.
- Response formatting y envelopes.
- Advanced JSON customization.
- Error messages.
- JSON decoding.
- Bad request handling.
- Input restrictions.
- Custom JSON decoding.
- JSON input validation.
3. PostgreSQL & Database Configuration
- Configuración de PostgreSQL.
- Conexión desde Go.
- Database connection pool.
- Configuración del pool de conexiones.
4. SQL Migrations & Schema Management
- Concepto de SQL migrations.
- Gestión y ejecución de migraciones.
5. CRUD & Data Access
- Movie model.
- Create.
- Fetch.
- Update.
- Delete.
- Partial updates.
- Optimistic concurrency control.
- SQL query timeouts.
6. Filtering, Sorting & Pagination
- Parsing de query string parameters.
- Validación de parámetros.
- Listado de datos.
- Filtering.
- Full-text search.
- Sorting.
- Pagination.
- Pagination metadata.
7. Structured Logging & Error Handling
Capítulo 10 — Structured Logging and Error Handling
- Structured JSON log entries.
- Panic recovery.
8. Rate Limiting & API Protection
- Global rate limiting.
- IP-based rate limiting.
- Configuración de rate limiters.
9. Graceful Shutdown & Lifecycle Management
- Shutdown signals.
- Interceptar señales de apagado.
- Ejecutar el proceso de shutdown.
10. User Registration & Identity Management
- Tabla de usuarios.
- Users model.
- Registro de usuarios.
11. Email & Background Processing
- Configuración de SMTP.
- Email templates.
- Welcome emails.
- Envío de emails en background.
- Graceful shutdown de background tasks.
12. User Activation & Secure Tokens
- Tokens database table.
- Secure activation tokens.
- Envío de activation tokens.
- Activación de usuarios.
13. Authentication & Authorization
- Authentication options.
- Generación de authentication tokens.
- Autenticación de peticiones.
- Requerir activación del usuario.
- Permissions database table.
- Permissions model.
- Comprobación de permisos.
- Concesión de permisos.
- Authentication: quién es el usuario.
- Authorization: qué puede hacer ese usuario.
14. CORS & Cross-Origin Security
- Same-Origin Policy.
- CORS.
- Simple CORS requests.
- Preflight requests.
15. Metrics & API Observability
- Exponer métricas con expvar.
- Crear métricas personalizadas.
- Request-level metrics.
- Registrar HTTP status codes.
16. Build, Versioning & Quality Control
- Makefiles.
- Environment variables.
- Quality control del código.
- Module proxies.
- Vendoring.
- Building binaries.
- Gestión de versiones.
- Automatización de version numbers.
17. Deployment & Hosting
- Creación de un servidor en DigitalOcean.
- Configuración del servidor.
- Instalación de software.
- Deployment.
- Ejecución de migraciones.
- Ejecución de la API como background service.
- Caddy como reverse proxy.
18. Additional Backend Topics
- Password resets.
- Additional activation tokens.
- Authentication with JSON Web Tokens (JWT).
- JSON encoding nuances.
- JSON decoding nuances.
- Request context timeouts.