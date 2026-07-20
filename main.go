package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/TuranAbdulkadir/Hyperion-Distributed-SQL-Engine/src/parser"
	"github.com/TuranAbdulkadir/Hyperion-Distributed-SQL-Engine/src/optimizer"
	"github.com/TuranAbdulkadir/Hyperion-Distributed-SQL-Engine/src/executor"
)

func main() {
	fmt.Println("====================================================")
	fmt.Println("  HYPERION DISTRIBUTED SQL ENGINE (Go)")
	fmt.Println("  Custom SQL Parser, Optimizer & Distributed Executor")
	fmt.Println("====================================================\n")

	query := "SELECT name, salary FROM employees WHERE salary > 500000;"

	fmt.Printf("[Client] SQL Query: %s\n\n", query)

	start := time.Now()

	// Phase 1: Lexical Analysis
	fmt.Println("[Phase 1] Lexical Analysis...")
	lexer := parser.NewLexer(query)
	tokens := lexer.Tokenize()
	fmt.Printf("  Produced %d tokens\n\n", len(tokens))

	// Phase 2: Parsing (AST Generation)
	fmt.Println("[Phase 2] Parsing (Recursive Descent)...")
	p := parser.NewParser(tokens)
	stmt := p.ParseSelect()
	fmt.Printf("  AST: %s\n\n", stmt.String())

	// Phase 3: Query Optimization
	fmt.Println("[Phase 3] Query Optimization (Logical Plan)...")
	plan := optimizer.BuildLogicalPlan(stmt)
	fmt.Println(plan.Explain(1))
	fmt.Println()

	// Phase 4: Distributed Execution
	fmt.Println("[Phase 4] Distributed Execution (Map-Reduce)...")
	result := executor.Execute(plan)

	elapsed := time.Since(start)

	// Print Results
	fmt.Println("\n========== QUERY RESULTS ==========")
	fmt.Println(strings.Join(result.Columns, "\t| "))
	fmt.Println(strings.Repeat("-", 40))
	for _, row := range result.Rows {
		fmt.Println(strings.Join(row, "\t| "))
	}
	fmt.Println("===================================")
	fmt.Printf("\n[Benchmark] Query executed in %s\n", elapsed)
}
