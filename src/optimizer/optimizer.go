package optimizer

import (
	"fmt"
	"github.com/TuranAbdulkadir/Hyperion-Distributed-SQL-Engine/src/parser"
)

// The Query Optimizer takes an AST from the Parser and transforms it into
// an optimized Logical Plan. In production databases (PostgreSQL, Presto),
// this uses cost-based optimization (CBO) with table statistics.

type PlanNode interface {
	Explain(indent int) string
}

type TableScanNode struct {
	TableName string
	Columns   []string
}

func (t *TableScanNode) Explain(indent int) string {
	prefix := ""
	for i := 0; i < indent; i++ {
		prefix += "  "
	}
	return fmt.Sprintf("%s-> TableScan: %s (columns: %v)", prefix, t.TableName, t.Columns)
}

type FilterNode struct {
	Predicate *parser.WhereClause
	Child     PlanNode
}

func (f *FilterNode) Explain(indent int) string {
	prefix := ""
	for i := 0; i < indent; i++ {
		prefix += "  "
	}
	childExplain := f.Child.Explain(indent + 1)
	return fmt.Sprintf("%s-> Filter: %s %s %s\n%s", prefix, f.Predicate.Column, f.Predicate.Operator, f.Predicate.Value, childExplain)
}

type ProjectionNode struct {
	Columns []string
	Child   PlanNode
}

func (p *ProjectionNode) Explain(indent int) string {
	prefix := ""
	for i := 0; i < indent; i++ {
		prefix += "  "
	}
	childExplain := p.Child.Explain(indent + 1)
	return fmt.Sprintf("%s-> Projection: %v\n%s", prefix, p.Columns, childExplain)
}

// BuildLogicalPlan converts a parsed SELECT AST into a tree of plan nodes
func BuildLogicalPlan(stmt *parser.SelectStatement) PlanNode {
	// 1. Start with a full table scan
	var plan PlanNode = &TableScanNode{
		TableName: stmt.Table,
		Columns:   stmt.Columns,
	}

	// 2. If there's a WHERE clause, push a filter above the scan
	// Optimization: In a real engine, we'd push the filter DOWN into the scan
	// (predicate pushdown) to avoid reading unnecessary rows from disk.
	if stmt.Where != nil {
		plan = &FilterNode{
			Predicate: stmt.Where,
			Child:     plan,
		}
	}

	// 3. Add a projection to select only the needed columns
	if len(stmt.Columns) > 0 && stmt.Columns[0] != "*" {
		plan = &ProjectionNode{
			Columns: stmt.Columns,
			Child:   plan,
		}
	}

	return plan
}
