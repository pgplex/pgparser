package parsertest

import (
	"testing"

	"github.com/pgplex/pgparser/nodes"
	"github.com/pgplex/pgparser/parser"
)

// Regression test: parserLexer.Lex() had no case for the PARAM token in its
// switch that copies lexer token data into the yacc semantic value, so
// lval.ival was never set for a bind parameter even though the lexer itself
// (Lexer.lexParam) scans its number correctly. Every $N parsed with
// ParamRef.Number == 0 regardless of its actual position.
func TestParseParamRefNumber(t *testing.T) {
	input := "SELECT $1, $2 FROM t WHERE id = $1"

	result, err := parser.Parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	if result == nil || len(result.Items) != 1 {
		t.Fatal("expected 1 statement")
	}

	stmt, ok := result.Items[0].(*nodes.SelectStmt)
	if !ok {
		t.Fatalf("expected *nodes.SelectStmt, got %T", result.Items[0])
	}
	if stmt.TargetList == nil || len(stmt.TargetList.Items) != 2 {
		t.Fatal("expected 2 target list entries")
	}

	wantNumber := func(t *testing.T, n nodes.Node, want int) {
		t.Helper()
		rt, ok := n.(*nodes.ResTarget)
		if !ok {
			t.Fatalf("expected *nodes.ResTarget, got %T", n)
		}
		pr, ok := rt.Val.(*nodes.ParamRef)
		if !ok {
			t.Fatalf("expected *nodes.ParamRef, got %T", rt.Val)
		}
		if pr.Number != want {
			t.Errorf("ParamRef.Number = %d, want %d", pr.Number, want)
		}
	}

	wantNumber(t, stmt.TargetList.Items[0], 1)
	wantNumber(t, stmt.TargetList.Items[1], 2)

	where, ok := stmt.WhereClause.(*nodes.A_Expr)
	if !ok {
		t.Fatalf("expected *nodes.A_Expr, got %T", stmt.WhereClause)
	}
	pr, ok := where.Rexpr.(*nodes.ParamRef)
	if !ok {
		t.Fatalf("expected *nodes.ParamRef, got %T", where.Rexpr)
	}
	if pr.Number != 1 {
		t.Errorf("WHERE clause ParamRef.Number = %d, want 1", pr.Number)
	}
}
