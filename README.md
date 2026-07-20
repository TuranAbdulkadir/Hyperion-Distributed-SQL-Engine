# Hyperion-Distributed-SQL-Engine 🗄️⚡

![Architecture](https://img.shields.io/badge/Architecture-Distributed%20Query%20Engine-blue)
![Language](https://img.shields.io/badge/Core-Go%201.21-cyan)
![License](https://img.shields.io/badge/License-MIT-green)

A **Distributed SQL Query Engine** built from scratch in Go, modeled after Google Spanner, Apache Presto, and CockroachDB.

Hyperion takes raw SQL text, compiles it through a multi-phase pipeline (Lexer → Parser → Optimizer → Executor), and distributes the physical execution across multiple worker nodes using a Map-Reduce strategy.

## 🚀 System Architecture

```mermaid
graph TD
    Client[SQL Client] -->|Raw SQL Text| Lexer

    subgraph Query Compilation Pipeline
        Lexer[SQL Lexer - Tokenizer]
        Parser[Recursive Descent Parser]
        AST[Abstract Syntax Tree]
        Optimizer[Cost-Based Query Optimizer]
        LogicalPlan[Logical Plan Tree]
    end
    
    subgraph Distributed Execution Engine
        Coordinator[Query Coordinator]
        W1[Worker Node 1 - Projection]
        W2[Worker Node 2 - Filter]
        W3[Worker Node 3 - TableScan]
    end

    Lexer -->|Token Stream| Parser
    Parser -->|Builds| AST
    AST --> Optimizer
    Optimizer -->|Predicate Pushdown| LogicalPlan
    LogicalPlan --> Coordinator
    Coordinator --> W1
    Coordinator --> W2
    Coordinator --> W3
```

### Core Components
1. **SQL Lexer (`src/parser`):** Tokenizes raw SQL into keywords (`SELECT`, `WHERE`), identifiers, operators, and literals.
2. **Recursive Descent Parser (`src/parser`):** Converts the token stream into an Abstract Syntax Tree (AST) — the structured, in-memory representation of the query.
3. **Query Optimizer (`src/optimizer`):** Transforms the AST into a Logical Plan tree. Applies optimizations like predicate pushdown and projection pruning.
4. **Distributed Executor (`src/executor`):** Takes the optimized plan and physically runs it. Distributes scan, filter, and aggregation work across simulated worker nodes.

## 🛠️ Build & Run

```bash
go run main.go
```

## 👨‍💻 Author
**Abdulkadir Turan** - Database Internals & Distributed Systems

## 📜 License
MIT License.
