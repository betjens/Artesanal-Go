# Artesanal Go — Implementation Plan

> Learn it. Implement it. Understand it. Run it. Reuse it.

## 1. Project Vision

Artesanal Go is a practical technical knowledge repository focused on Go, backend engineering, concurrency, performance, distributed systems, and data-intensive applications.

The repository transforms knowledge extracted from technical books into:

- Concepts and technical explanations.
- Independent executable implementations.
- Practical use cases.
- Architectural analysis and design decisions.
- Experiments, tests, and benchmarks.
- Integrated projects.

The repository is organized by technical domain, not by book.

Books are used as knowledge sources and references, not as the repository structure.

### Core principles

1. One canonical explanation per concept.
2. Avoid duplicated implementations.
3. Prefer small, independent, executable examples.
4. Explain the internal mechanisms, not only the API.
5. Connect theory with real-world engineering problems.
6. Include architectural thinking and trade-offs.
7. Document incorrect and correct approaches when useful.
8. Test implementations whenever possible.
9. Benchmark only when performance is relevant.
10. Preserve bibliographic traceability.

---

# 2. Repository Architecture

The repository is organized into three main levels.

| Level | Purpose |
|---|---|
| Concepts | Explain mechanisms, principles, patterns, and design decisions. |
| Implementations | Demonstrate concepts through executable Go code. |
| Projects | Combine multiple concepts into complete applications. |

### Proposed structure

```text
artesanal-go/
│
├── README.md
├── IMPLEMENTATION.md
├── CONTRIBUTING.md
├── LICENSE
├── Makefile
├── go.mod
├── go.sum
│
├── 00-foundations/
├── 01-go-language/
├── 02-data-structures-memory/
├── 03-types-functions-errors/
├── 04-concurrency/
├── 05-testing-quality/
├── 06-performance/
├── 07-data-models-storage/
├── 08-data-systems/
├── 09-distributed-systems/
├── 10-networking-communication/
├── 11-web-development/
├── 12-security/
├── 13-resilience-scalability/
├── 14-observability/
├── 15-configuration-deployment/
│
├── projects/
│
└── references/
    └── books.md
```

The section names are initially proposed and can be adjusted during Milestone 0.

---

# 3. Documentation Standards

Documentation is a fundamental part of every implementation.

Each section must have a `README.md` describing its scope, concepts, organization, execution instructions, and references.

Each concept must have its own `README.md`.

Each implementation must document how it works, how to execute it, and how to verify its behavior.

## 3.1. Section README

Example:

```text
04-concurrency/
│
├── README.md
│
├── goroutines/
│   ├── README.md
│   ├── basic/
│   ├── practical/
│   └── advanced/
│
├── channels/
│   ├── README.md
│   ├── basic/
│   └── practical/
│
└── fan-in/
    ├── README.md
    └── main.go
```

A section README should contain:

1. Overview.
2. Learning objectives.
3. Scope.
4. Concepts included.
5. Prerequisites.
6. Directory structure.
7. Execution instructions.
8. Related sections.
9. Bibliographic references.
10. Learning progression.

## 3.2. Concept README — Mandatory Structure

Every concept README must follow this structure.

```markdown
# Concept Name

## 1. Overview

What is this concept?

Provide a concise explanation and its purpose.

## 2. Why Does It Exist?

What problem does it solve?

What limitations or problems existed before this mechanism?

## 3. How It Works

Explain the mechanism step by step.

Include internal behavior and relevant Go runtime details.

## 4. Core Components

Identify the main components, operations, APIs, or mechanisms.

## 5. Use Cases

Explain where this concept is useful in real applications.

Include practical scenarios such as:

- Backend applications.
- Distributed services.
- Data processing.
- Infrastructure.
- Concurrent workloads.

Explain why the concept is appropriate in each scenario.

## 6. Architectural Thinking

Analyze the architectural implications of using this concept.

Consider:

- What responsibility does it solve?
- Where should it live in an application?
- Which components should depend on it?
- What alternatives exist?
- What are the trade-offs?
- How does it affect scalability?
- How does it affect reliability?
- How does it affect maintainability?
- What happens when it fails?
- When should it not be used?

Include architectural diagrams when they materially improve understanding.

## 7. Implementation

Describe the implementation levels.

### Basic

Minimal implementation demonstrating the core mechanism.

### Practical

A realistic implementation solving a practical problem.

### Advanced

Advanced variations, optimization, edge cases, and production considerations.

## 8. Bad vs Good Implementation

Demonstrate common incorrect approaches and their alternatives.

For each relevant example explain:

- What is wrong?
- Why does it happen?
- How can it be reproduced?
- What are the consequences?
- How should it be corrected?

## 9. Execution

Provide exact commands to run the examples.

## 10. Expected Output

Show representative output and explain the important observations.

## 11. Testing

Explain how correctness is verified.

Include relevant unit, integration, or concurrency tests.

## 12. Performance Analysis

Include benchmarks or profiling when relevant.

Explain what is being measured and how to interpret the results.

## 13. Common Mistakes

List frequent errors, misconceptions, and implementation pitfalls.

## 14. When to Use It / When Not to Use It

Summarize the decision criteria.

## 15. Related Concepts

Link to related concepts in Artesanal Go.

## 16. References

List the books, chapters, and sections that support this concept.
```

Not every concept requires all sections to have extensive content. For example, a simple language feature may not need architectural diagrams or benchmarks.

However, `Use Cases` and `Architectural Thinking` must always be considered and explicitly documented, even if the conclusion is that they are not applicable.

---

# 4. Implementation Directory Standards

A concept can contain one or more implementations.

Example:

```text
goroutines/
│
├── README.md
│
├── basic/
│   ├── main.go
│   └── README.md
│
├── practical/
│   ├── main.go
│   ├── worker.go
│   ├── worker_test.go
│   └── README.md
│
└── advanced/
    ├── main.go
    ├── worker.go
    ├── benchmark_test.go
    └── README.md
```

Guidelines:

- Basic implementations should minimize dependencies.
- Practical implementations should resemble real engineering scenarios.
- Advanced implementations should explore meaningful trade-offs.
- Tests should be close to the code they validate.
- Avoid unnecessary abstractions.
- Keep examples independently executable whenever practical.

Not every concept needs three implementation levels.

---

# 5. Architectural Thinking Guidelines

Architectural Thinking is not simply explaining how to write the code.

It is understanding the consequences of introducing a mechanism into a larger system.

For each relevant concept, answer these questions:

### Problem and responsibility

- What engineering problem are we solving?
- Which layer or component should own the responsibility?
- What should this component not be responsible for?

### Dependencies

- Which components does it depend on?
- Which components depend on it?
- Can dependencies be inverted?
- Can it be tested independently?

### Alternatives and trade-offs

- What other approaches exist?
- What are their advantages and disadvantages?
- What complexity does each approach introduce?
- What is the simplest reasonable solution?

### Operational considerations

- How does it behave under load?
- What happens when a dependency fails?
- How are errors propagated?
- How can the behavior be observed?
- How can the component be tested in production-like conditions?

### Evolution

- Can the implementation evolve without breaking its consumers?
- Does it introduce unnecessary coupling?
- What happens when requirements change?

The objective is to develop engineering judgment, not just familiarity with Go syntax.

---

# 6. Implementation Roadmap

The project will be developed through milestones.

## Milestone 0 — Architecture and Standards

**Goal:** Define the repository architecture and documentation conventions.

Tasks:

- Finalize section taxonomy.
- Define naming conventions.
- Establish documentation standards.
- Establish the concept README template.
- Establish implementation directory standards.
- Define bibliographic traceability.
- Define completion criteria.
- Establish rules for avoiding duplication.

Deliverables:

- Repository architecture.
- Concept documentation template.
- Implementation conventions.
- Bibliographic reference structure.

Exit criteria:

The repository has a clear and consistent organizational model.

## Milestone 1 — Repository Foundation

**Goal:** Create the repository and its initial documentation.

Tasks:

- Create repository structure.
- Create general README.
- Define Go version.
- Initialize Go modules.
- Create Makefile.
- Configure `.gitignore`.
- Configure formatting and static analysis.
- Create initial CI workflow.
- Create section READMEs.

Deliverables:

- README.md.
- IMPLEMENTATION.md.
- go.mod and go.sum.
- Makefile.
- Initial section structure.
- CI configuration.

Exit criteria:

A new contributor can clone the repository, understand its organization, and execute basic checks.

## Milestone 2 — Go Fundamentals

**Sections:**

- 00-foundations.
- 01-go-language.
- 02-data-structures-memory.
- 03-types-functions-errors.

Tasks:

- Document language fundamentals.
- Implement basic examples.
- Explain memory and type behavior.
- Demonstrate common mistakes.
- Add relevant tests.
- Add architectural discussions where appropriate.

Exit criteria:

Core Go concepts are documented and executable.

## Milestone 3 — Concurrency and Runtime

**Section:**

- 04-concurrency.

Tasks:

- Goroutines and channels.
- Synchronization primitives.
- Concurrency patterns.
- Context and cancellation.
- Race conditions.
- Deadlocks and goroutine leaks.
- Worker pools and pipelines.
- Runtime scheduling.

Exit criteria:

Major concurrency concepts have reproducible implementations and tests.

## Milestone 4 — Testing and Quality

**Section:**

- 05-testing-quality.

Tasks:

- Unit testing.
- Table-driven tests.
- Integration testing.
- HTTP testing.
- Fuzz testing.
- Benchmarks.
- Coverage.
- Race detection.
- Static analysis.

Exit criteria:

The repository has a consistent quality-validation workflow.

## Milestone 5 — Performance Engineering

**Section:**

- 06-performance.

Tasks:

- Complexity analysis.
- Benchmarking.
- CPU profiling.
- Memory profiling.
- Escape analysis.
- Allocation reduction.
- Cache locality.
- Garbage collection.
- Execution tracing.

Exit criteria:

Performance experiments are reproducible and their results are explained.

## Milestone 6 — Data and Storage Systems

**Sections:**

- 07-data-models-storage.
- 08-data-systems.

Tasks:

- Data models.
- Database storage mechanisms.
- SQL and transactions.
- Indexes.
- Replication.
- Partitioning.
- Consistency.
- Batch processing.
- Stream processing.

Exit criteria:

Core data-system mechanisms have explanatory implementations or simulations.

## Milestone 7 — Distributed Systems and Networking

**Sections:**

- 09-distributed-systems.
- 10-networking-communication.

Tasks:

- HTTP and REST.
- RPC and gRPC.
- Protobuf.
- Service discovery.
- Replication.
- Consensus.
- Load balancing.
- TLS and mTLS.

Exit criteria:

Communication and coordination mechanisms are demonstrated through practical examples.

## Milestone 8 — Backend Web and APIs

**Section:**

- 11-web-development.

Tasks:

- HTTP servers and routing.
- Middleware.
- JSON APIs.
- PostgreSQL.
- SQL migrations.
- CRUD.
- Filtering, sorting, and pagination.
- Validation.
- Sessions.
- Graceful shutdown.

Exit criteria:

A functional web application and REST API are available with tests and database persistence.

## Milestone 9 — Security and Resilience

**Sections:**

- 12-security.
- 13-resilience-scalability.

Tasks:

- Authentication.
- Authorization.
- Password hashing.
- Tokens and JWT.
- TLS.
- CORS and CSRF.
- Rate limiting.
- Retry and backoff.
- Circuit breakers.
- Idempotency.
- Health checks.
- Redundancy.

Exit criteria:

Integrated services demonstrate security and resilience mechanisms.

## Milestone 10 — Observability and Deployment

**Sections:**

- 14-observability.
- 15-configuration-deployment.

Tasks:

- Structured logging.
- Metrics.
- Distributed tracing.
- OpenTelemetry.
- Configuration management.
- Feature flags.
- Docker.
- Kubernetes.
- Reverse proxies.
- Build and versioning.
- Deployment.

Exit criteria:

At least one service can be configured, observed, and deployed through documented procedures.

## Milestone 11 — Integrated Projects

**Goal:** Combine concepts into complete systems.

Initial projects:

1. Cloud Native Key-Value Store.
2. Movies REST API.
3. Authentication Service.
4. Background Email Worker.
5. Resilient HTTP Client.
6. Observable Microservice.
7. Distributed Log.
8. Replicated Service.

Each project must include:

- Requirements.
- Architecture.
- Design decisions.
- Concepts used.
- Implementation.
- Tests.
- Execution instructions.
- Observability.
- Limitations.
- References.

Exit criteria:

The repository contains integrated projects demonstrating how concepts work together.

---

# 7. General README Requirements

The root `README.md` must be the main entry point.

It should include:

1. Project overview.
2. Philosophy.
3. Learning objectives.
4. Go version.
5. Prerequisites.
6. Installation.
7. Getting started.
8. How to execute examples.
9. Repository structure.
10. Description of each section.
11. Concepts and implementations.
12. Testing.
13. Benchmarking.
14. Integrated projects.
15. References.
16. Contribution guidelines.
17. License.

### Go version policy

The Go version will be selected at Milestone 1.

The version must be consistent across:

- `go.mod`.
- CI configuration.
- README.
- Local development instructions.

Version upgrades should be deliberate and documented.

### Standard Makefile commands

```bash
make help
make fmt
make vet
make test
make test-race
make coverage
make bench
make check
```

Only commands that are actually implemented should be advertised.

---

# 8. Definition of Done

A concept is complete when its relevant requirements are satisfied:

- [ ] Concept README exists.
- [ ] Overview is clear.
- [ ] Internal mechanism is explained.
- [ ] Use cases are documented.
- [ ] Architectural Thinking is documented.
- [ ] Alternatives and trade-offs are considered.
- [ ] Implementation is functional.
- [ ] Execution instructions are provided.
- [ ] Expected behavior is documented.
- [ ] Tests exist where appropriate.
- [ ] Bad vs Good examples exist where useful.
- [ ] Performance is measured when relevant.
- [ ] Related concepts are linked.
- [ ] Bibliographic references are included.
- [ ] Code is formatted and validated.

---

# 9. Development Workflow

Every concept follows this workflow:

1. Select the concept.
2. Identify bibliographic sources.
3. Define learning objectives.
4. Identify real-world use cases.
5. Analyze architectural implications.
6. Define implementation scope.
7. Implement the basic version.
8. Add tests.
9. Build the practical version if appropriate.
10. Analyze alternatives and trade-offs.
11. Add advanced experiments if justified.
12. Document execution and expected output.
13. Link related concepts.
14. Validate completion criteria.

The goal is not to maximize the number of examples.

The goal is to create a technically reliable and reusable reference.

---

# 10. Project Philosophy

Artesanal Go should evolve into a long-term engineering reference.

A developer should be able to enter the repository, select a concept, understand the problem, study its internal mechanisms, inspect a working implementation, run it locally, explore its architectural trade-offs, and reuse the knowledge in a real system.

**Learn it. Implement it. Understand it. Run it. Reuse it.**