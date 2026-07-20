package parser

import (
	"fmt"
	"strings"
)

// Token types for the SQL Lexer
type TokenType int

const (
	TOKEN_SELECT TokenType = iota
	TOKEN_FROM
	TOKEN_WHERE
	TOKEN_INSERT
	TOKEN_INTO
	TOKEN_VALUES
	TOKEN_CREATE
	TOKEN_TABLE
	TOKEN_JOIN
	TOKEN_ON
	TOKEN_AND
	TOKEN_OR
	TOKEN_ORDER
	TOKEN_BY
	TOKEN_GROUP
	TOKEN_HAVING
	TOKEN_LIMIT
	TOKEN_AS
	TOKEN_STAR
	TOKEN_COMMA
	TOKEN_LPAREN
	TOKEN_RPAREN
	TOKEN_EQUALS
	TOKEN_GT
	TOKEN_LT
	TOKEN_SEMICOLON
	TOKEN_IDENTIFIER
	TOKEN_NUMBER
	TOKEN_STRING
	TOKEN_EOF
)

type Token struct {
	Type    TokenType
	Literal string
	Line    int
}

// SQL Lexer: Converts raw SQL text into a stream of tokens
type Lexer struct {
	input   string
	pos     int
	line    int
	tokens  []Token
}

func NewLexer(input string) *Lexer {
	return &Lexer{input: input, pos: 0, line: 1}
}

func (l *Lexer) Tokenize() []Token {
	for l.pos < len(l.input) {
		ch := l.input[l.pos]

		if ch == ' ' || ch == '\t' || ch == '\r' {
			l.pos++
			continue
		}
		if ch == '\n' {
			l.line++
			l.pos++
			continue
		}

		switch ch {
		case '*':
			l.tokens = append(l.tokens, Token{TOKEN_STAR, "*", l.line})
			l.pos++
		case ',':
			l.tokens = append(l.tokens, Token{TOKEN_COMMA, ",", l.line})
			l.pos++
		case '(':
			l.tokens = append(l.tokens, Token{TOKEN_LPAREN, "(", l.line})
			l.pos++
		case ')':
			l.tokens = append(l.tokens, Token{TOKEN_RPAREN, ")", l.line})
			l.pos++
		case '=':
			l.tokens = append(l.tokens, Token{TOKEN_EQUALS, "=", l.line})
			l.pos++
		case '>':
			l.tokens = append(l.tokens, Token{TOKEN_GT, ">", l.line})
			l.pos++
		case '<':
			l.tokens = append(l.tokens, Token{TOKEN_LT, "<", l.line})
			l.pos++
		case ';':
			l.tokens = append(l.tokens, Token{TOKEN_SEMICOLON, ";", l.line})
			l.pos++
		case '\'':
			l.pos++
			start := l.pos
			for l.pos < len(l.input) && l.input[l.pos] != '\'' {
				l.pos++
			}
			l.tokens = append(l.tokens, Token{TOKEN_STRING, l.input[start:l.pos], l.line})
			l.pos++ // skip closing quote
		default:
			if isDigit(ch) {
				start := l.pos
				for l.pos < len(l.input) && isDigit(l.input[l.pos]) {
					l.pos++
				}
				l.tokens = append(l.tokens, Token{TOKEN_NUMBER, l.input[start:l.pos], l.line})
			} else if isAlpha(ch) {
				start := l.pos
				for l.pos < len(l.input) && (isAlpha(l.input[l.pos]) || l.input[l.pos] == '_') {
					l.pos++
				}
				word := l.input[start:l.pos]
				tokType := lookupKeyword(strings.ToUpper(word))
				l.tokens = append(l.tokens, Token{tokType, word, l.line})
			} else {
				l.pos++
			}
		}
	}

	l.tokens = append(l.tokens, Token{TOKEN_EOF, "", l.line})
	return l.tokens
}

func lookupKeyword(word string) TokenType {
	keywords := map[string]TokenType{
		"SELECT": TOKEN_SELECT, "FROM": TOKEN_FROM, "WHERE": TOKEN_WHERE,
		"INSERT": TOKEN_INSERT, "INTO": TOKEN_INTO, "VALUES": TOKEN_VALUES,
		"CREATE": TOKEN_CREATE, "TABLE": TOKEN_TABLE, "JOIN": TOKEN_JOIN,
		"ON": TOKEN_ON, "AND": TOKEN_AND, "OR": TOKEN_OR,
		"ORDER": TOKEN_ORDER, "BY": TOKEN_BY, "GROUP": TOKEN_GROUP,
		"HAVING": TOKEN_HAVING, "LIMIT": TOKEN_LIMIT, "AS": TOKEN_AS,
	}
	if tt, ok := keywords[word]; ok {
		return tt
	}
	return TOKEN_IDENTIFIER
}

func isDigit(ch byte) bool  { return ch >= '0' && ch <= '9' }
func isAlpha(ch byte) bool  { return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') }

// ======================================================================
// AST Nodes: The Parser converts tokens into an Abstract Syntax Tree
// ======================================================================

type ASTNode interface {
	String() string
}

type SelectStatement struct {
	Columns    []string
	Table      string
	Where      *WhereClause
	OrderBy    string
	Limit      int
}

func (s *SelectStatement) String() string {
	return fmt.Sprintf("SELECT %s FROM %s", strings.Join(s.Columns, ", "), s.Table)
}

type WhereClause struct {
	Column   string
	Operator string
	Value    string
}

// SQL Parser: Recursive Descent Parser
type Parser struct {
	tokens  []Token
	pos     int
}

func NewParser(tokens []Token) *Parser {
	return &Parser{tokens: tokens, pos: 0}
}

func (p *Parser) current() Token {
	if p.pos < len(p.tokens) {
		return p.tokens[p.pos]
	}
	return Token{TOKEN_EOF, "", 0}
}

func (p *Parser) advance() Token {
	tok := p.current()
	p.pos++
	return tok
}

func (p *Parser) expect(t TokenType) Token {
	tok := p.advance()
	if tok.Type != t {
		panic(fmt.Sprintf("[Parser] Expected token %d but got '%s' at line %d", t, tok.Literal, tok.Line))
	}
	return tok
}

func (p *Parser) ParseSelect() *SelectStatement {
	p.expect(TOKEN_SELECT)

	stmt := &SelectStatement{}

	// Parse column list
	if p.current().Type == TOKEN_STAR {
		stmt.Columns = []string{"*"}
		p.advance()
	} else {
		for {
			col := p.expect(TOKEN_IDENTIFIER)
			stmt.Columns = append(stmt.Columns, col.Literal)
			if p.current().Type != TOKEN_COMMA {
				break
			}
			p.advance() // consume comma
		}
	}

	// Parse FROM clause
	p.expect(TOKEN_FROM)
	tbl := p.expect(TOKEN_IDENTIFIER)
	stmt.Table = tbl.Literal

	// Parse optional WHERE clause
	if p.current().Type == TOKEN_WHERE {
		p.advance()
		col := p.expect(TOKEN_IDENTIFIER)
		op := p.advance() // operator
		val := p.advance() // value
		stmt.Where = &WhereClause{
			Column:   col.Literal,
			Operator: op.Literal,
			Value:    val.Literal,
		}
	}

	return stmt
}
