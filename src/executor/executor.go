package executor

import (
	"fmt"
	"github.com/TuranAbdulkadir/Hyperion-Distributed-SQL-Engine/src/optimizer"
)

// The Distributed Executor takes a Logical Plan and physically executes it
// across multiple worker nodes using a Map-Reduce-like strategy.

type ExecutionResult struct {
	Columns []string
	Rows    [][]string
}

func Execute(plan optimizer.PlanNode) *ExecutionResult {
	fmt.Println("[Executor] Received logical plan. Distributing across worker nodes...")

	// Simulate distributed execution
	switch p := plan.(type) {
	case *optimizer.ProjectionNode:
		fmt.Printf("[Executor] Worker-1: Executing Projection on columns %v\n", p.Columns)
		childResult := Execute(p.Child)
		return childResult

	case *optimizer.FilterNode:
		fmt.Printf("[Executor] Worker-2: Applying Filter: %s %s %s\n",
			p.Predicate.Column, p.Predicate.Operator, p.Predicate.Value)
		childResult := Execute(p.Child)
		return childResult

	case *optimizer.TableScanNode:
		fmt.Printf("[Executor] Worker-3: Performing full scan of table '%s'\n", p.TableName)
		// Return mock data
		return &ExecutionResult{
			Columns: p.Columns,
			Rows: [][]string{
				{"1", "Alice", "1000000"},
				{"2", "Bob", "2500000"},
				{"3", "Charlie", "750000"},
			},
		}
	}

	return &ExecutionResult{}
}
