package parser

import (
	"fmt"
	"os"

	"arkana/pkg/ast"
	"arkana/pkg/scanner"
)

type parseAbort struct{}

type Parser struct {
	tokens        []scanner.Token
	current       int
	depth         int
	IsError       bool
	exprs         []ast.Expr
	functionDepth int // how many function bodies we are inside; 0 means top-level code
}

// Constructor
func NewParser(tokens []scanner.Token) *Parser {
	return &Parser{
		tokens: tokens,
	}
}

// Parse returns a Tree whose children are the file's expressions, one AST per valid statement, in source order
// statements with syntax errors are skipped and p.IsError is set
func (p *Parser) Parse() ast.Tree {

	for !p.isAtEnd() {
		p.parseExpression()
	}

	return ast.Tree{ASTs: p.exprs}
}

// ParseProgram returns 1 statement per valid ;-terminated statement, in source order
func (p *Parser) ParseProgram() []ast.Stmt {
	var stmts []ast.Stmt

	for !p.isAtEnd() {
		if stmt := p.parseDeclaration(); stmt != nil {
			stmts = append(stmts, stmt)
		}
	}

	return stmts
}

// parses one statement; on a syntax error it recovers and returns nil
func (p *Parser) parseStatement() (stmt ast.Stmt) {
	defer p.recoverStatement(&stmt)

	if p.match(scanner.WHEN) {
		return p.ifStatement()
	}

	if p.match(scanner.RITUAL) {
		return p.ritualStatement()
	}

	if p.match(scanner.LEFT_BRACE) {
		return p.blockStatement()
	}

	if p.match(scanner.REVEAL) {
		value := p.expression()
		p.consume(scanner.SEMICOLON, "Expect ';' after value.")
		return ast.RevealStmt{Expression: value}
	}

	if p.match(scanner.SPELL) {
		return p.function()
	}

	if p.match(scanner.YIELD) {
		return p.yieldStatement()
	}

	expr := p.expression()
	p.consume(scanner.SEMICOLON, "Expect ';' after expression.")
	return ast.ExprStmt{Expression: expr}
}

// parses a variable declaration statement, e.g. grain x -> 5; or seal y;
func (p *Parser) parseDeclaration() (stmt ast.Stmt) {
	defer p.recoverStatement(&stmt)

	if p.match(scanner.GRAIN, scanner.DRAM, scanner.SCROLL, scanner.RUNE, scanner.OMEN) {
		return p.varDeclaration(p.previous(), false)
	}

	if p.match(scanner.SEAL) {
		return p.varDeclaration(scanner.Token{}, true)
	}

	return p.parseStatement()
}

func (p *Parser) varDeclaration(typeToken scanner.Token, isSeal bool) ast.Stmt {
	varName := p.consume(scanner.IDENTIFIER, "Expect variable name.")

	var initializer ast.Expr
	if p.match(scanner.ARROW) {
		initializer = p.expression()
	} else if isSeal {
		p.ParseError(p.peek(), "Expect initializer for constant declaration.")
	}

	if !p.match(scanner.SEMICOLON) {
		p.ParseError(p.peek(), "Expect ';' after variable declaration.")
		panic(parseAbort{})
	}

	return ast.VarStmt{Name: varName, Type: typeToken, Initializer: initializer, IsSeal: isSeal}
}

func (p *Parser) function() ast.Stmt {
	name := p.consume(scanner.IDENTIFIER, "Expect function name.")
	p.consume(scanner.LEFT_PAREN, "Expect '(' after function name.")

	var params []ast.Param
	if !p.check(scanner.RIGHT_PAREN) {
		for {
			if !p.match(scanner.GRAIN, scanner.DRAM, scanner.SCROLL, scanner.OMEN, scanner.SPELL) {
				p.ParseError(p.peek(), "Expect parameter type.")
				panic(parseAbort{})
			}
			typ := p.previous()
			pname := p.consume(scanner.IDENTIFIER, "Expect parameter name.")
			params = append(params, ast.Param{Name: pname, Type: typ})

			if !p.match(scanner.COMMA) {
				break
			}
		}
	}
	p.consume(scanner.RIGHT_PAREN, "Expect ')' after parameters.")
	p.consume(scanner.LEFT_BRACE, "Expect '{' before function body.")

	p.functionDepth++
	defer func() { p.functionDepth-- }()

	return ast.SpellStmt{Name: name, Params: params, Body: p.block()}
}

func (p *Parser) call() ast.Expr {
	expr := p.primary()
	for p.match(scanner.LEFT_PAREN) {
		var args []ast.Expr
		if !p.check(scanner.RIGHT_PAREN) {
			for {
				args = append(args, p.expression())
				if !p.match(scanner.COMMA) {
					break
				}
			}
		}
		paren := p.consume(scanner.RIGHT_PAREN, "Expect ')' after arguments.")
		expr = ast.CallExpr{Callee: expr, Paren: paren, Args: args}
	}
	return expr
}

func (p *Parser) yieldStatement() ast.Stmt {
	keyword := p.previous()

	if p.functionDepth == 0 {
		// reported but not aborted: the parser isn't confused, only the placement is illegal
		p.ParseError(keyword, "Can't return from top-level code.")
	}

	var value ast.Expr
	if !p.check(scanner.SEMICOLON) {
		value = p.expression()
	}

	p.consume(scanner.SEMICOLON, "Expect ';' after return value.")
	return ast.YieldStmt{Keyword: keyword, Value: value}
}

// block parses statements up to the closing brace; the opening brace is already consumed
// statements that fail to parse recover inside parseStatement and come back nil, so they are skipped
// loop always terminates since every iteration consumes at least one token (or stops at EOF)
func (p *Parser) block() []ast.Stmt {
	var stmts []ast.Stmt

	for !p.check(scanner.RIGHT_BRACE) && !p.isAtEnd() {
		if stmt := p.parseDeclaration(); stmt != nil {
			stmts = append(stmts, stmt)
		}
	}

	p.consume(scanner.RIGHT_BRACE, "Expect '}' after block.")
	return stmts
}

func (p *Parser) expression() ast.Expr {
	return p.assignment()
}

// assignment is right-associative: a -> b -> 3 parses as a -> (b -> 3)
// the left side is parsed as an ordinary expression first and validated afterwards, since the parser can't tell it is a target until it sees '->'
func (p *Parser) assignment() ast.Expr {
	expr := p.or()

	if p.match(scanner.ARROW) {
		arrow := p.previous()
		value := p.assignment()

		if variable, ok := expr.(ast.Variable); ok {
			return ast.Assign{Name: variable.Name, Value: value}
		}

		// reported but not aborted; the parser isn't confused, only the target is invalid, so no synchronize is needed
		p.ParseError(arrow, "Invalid assignment target.")
	}

	return expr
}

func (p *Parser) ifStatement() ast.Stmt {
	p.consume(scanner.LEFT_PAREN, "Expect '(' after 'when'.")
	condition := p.expression()
	p.consume(scanner.RIGHT_PAREN, "Expect ')' after condition.")

	thenBranch := p.parseStatement()
	var elseBranch ast.Stmt
	if p.match(scanner.LEST) {
		elseBranch = p.parseStatement()
	}

	return ast.IfStmt{Condition: condition, Then: thenBranch, Else: elseBranch}
}

// parses both loop forms after 'ritual':
//
//	while form: ritual (condition) body
//	for form:   ritual (initializer; condition; increment) body, where any clause may be empty
//
// the for form is rewritten into the while form, so the interpreter never sees a separate for node
func (p *Parser) ritualStatement() ast.Stmt {
	p.consume(scanner.LEFT_PAREN, "Expect '(' after 'ritual'.")

	var initializer ast.Stmt
	switch {
	case p.match(scanner.SEMICOLON):
		// no initializer
	case p.match(scanner.GRAIN, scanner.DRAM, scanner.SCROLL, scanner.RUNE, scanner.OMEN):
		initializer = p.varDeclaration(p.previous(), false) // consumes its own ';'
	case p.match(scanner.SEAL):
		initializer = p.varDeclaration(scanner.Token{}, true)
	default:
		expr := p.expression()
		if p.match(scanner.RIGHT_PAREN) {
			// ')' right after the first expression means the while form
			return ast.RitualStmt{Condition: expr, Body: p.parseStatement()}
		}
		p.consume(scanner.SEMICOLON, "Expect ')' after condition.") // keeps the while-form error message
		initializer = ast.ExprStmt{Expression: expr}
	}

	var condition ast.Expr = ast.Literal{Value: true} // an empty condition loops forever
	if !p.check(scanner.SEMICOLON) {
		condition = p.expression()
	}
	p.consume(scanner.SEMICOLON, "Expect ';' after loop condition.")

	var increment ast.Expr
	if !p.check(scanner.RIGHT_PAREN) {
		increment = p.expression()
	}
	p.consume(scanner.RIGHT_PAREN, "Expect ')' after for clauses.")

	body := p.parseStatement()
	if increment != nil {
		body = ast.BlockStmt{Statements: []ast.Stmt{body, ast.ExprStmt{Expression: increment}}}
	}

	var loop ast.Stmt = ast.RitualStmt{Condition: condition, Body: body}
	if initializer != nil {
		// the wrapper block keeps the loop variable scoped to the loop
		loop = ast.BlockStmt{Statements: []ast.Stmt{initializer, loop}}
	}

	return loop
}

func (p *Parser) blockStatement() ast.Stmt {
	p.depth++
	defer func() { p.depth-- }()

	var stmts []ast.Stmt

	// Parse declarations and statements until we reach a right brace or the end of the file
	for !p.check(scanner.RIGHT_BRACE) && !p.isAtEnd() {
		if stmt := p.parseDeclaration(); stmt != nil {
			stmts = append(stmts, stmt)
		}
	}

	p.consume(scanner.RIGHT_BRACE, "Expect '}' after block.")
	return ast.BlockStmt{Statements: stmts}
}

func (p *Parser) or() ast.Expr {
	expr := p.and()

	for p.match(scanner.OR) {
		operator := p.previous()
		right := p.and()
		expr = ast.Binary{
			Left:     expr,
			Operator: operator,
			Right:    right,
		}
	}

	return expr
}

func (p *Parser) and() ast.Expr {
	expr := p.equality()

	for p.match(scanner.AND) {
		operator := p.previous()
		right := p.equality()
		expr = ast.Binary{
			Left:     expr,
			Operator: operator,
			Right:    right,
		}
	}

	return expr
}

func (p *Parser) equality() ast.Expr {
	expr := p.comparison()

	for p.match(scanner.EQUAL_EQUAL, scanner.NOT_EQUAL) {
		operator := p.previous()
		right := p.comparison()
		expr = ast.Binary{
			Left:     expr,
			Operator: operator,
			Right:    right,
		}
	}

	return expr
}
func (p *Parser) comparison() ast.Expr {
	expr := p.term()

	for p.match(scanner.LESS, scanner.LESS_EQUAL, scanner.GREATER, scanner.GREATER_EQUAL) {
		operator := p.previous()
		right := p.term()
		expr = ast.Binary{
			Left:     expr,
			Operator: operator,
			Right:    right,
		}
	}

	return expr
}

func (p *Parser) term() ast.Expr {
	expr := p.factor()

	for p.match(scanner.PLUS, scanner.MINUS) {
		operator := p.previous()
		right := p.factor()
		expr = ast.Binary{
			Left:     expr,
			Operator: operator,
			Right:    right,
		}
	}

	return expr
}

func (p *Parser) factor() ast.Expr {
	expr := p.unary() // left operand

	for p.match(scanner.STAR, scanner.SLASH, scanner.SLASH_SLASH, scanner.PERCENT) {
		operator := p.previous()
		right := p.unary()
		expr = ast.Binary{
			Left:     expr, //the old tree becomes the left child
			Operator: operator,
			Right:    right,
		}
	}

	return expr
}

func (p *Parser) unary() ast.Expr {
	if p.match(scanner.NOT, scanner.MINUS) {
		operator := p.previous()
		right := p.unary()
		return ast.Unary{
			Operator: operator,
			Right:    right,
		}
	}

	return p.call()
}

func (p *Parser) primary() ast.Expr {

	if p.match(scanner.NUMBER, scanner.STRING, scanner.BOON, scanner.BANE, scanner.NIL) {
		return ast.Literal{
			Value: p.previous().Literal,
		}
	}

	if p.match(scanner.IDENTIFIER) {
		return ast.Variable{Name: p.previous()}
	}

	if p.match(scanner.LEFT_PAREN) {
		expr := p.expression()
		p.consume(scanner.RIGHT_PAREN, "Expect ')' after expression.")
		return ast.Grouping{Expression: expr}
	}

	p.ParseError(p.peek(), "Expect expression.")
	panic(parseAbort{})
}

// Helper Methods

// returns current token and moves forward one position (consumes it) but never moves past EOF
func (p *Parser) advance() scanner.Token {
	token := p.tokens[p.current]

	if !p.isAtEnd() {
		p.current++
	}

	return token
}

// returns current token without consuming (lookahead only)
func (p *Parser) peek() scanner.Token {
	return p.tokens[p.current]
}

// reports whether current token is EOF
func (p *Parser) isAtEnd() bool {
	return p.peek().Type == scanner.EOF
}

// reports whether current token is of the expected type, w/o consuming (false at EOF)
func (p *Parser) check(expected scanner.TokenType) bool {
	if p.isAtEnd() {
		return false
	}

	return p.peek().Type == expected
}

// returns the most recently consumed token (the one just before current)
func (p *Parser) previous() scanner.Token {
	return p.tokens[p.current-1]
}

// consumes the current token if it matches any of the given types and returns true; otherwise, consumes nothing and returns false
func (p *Parser) match(expected ...scanner.TokenType) bool {
	for _, tokenType := range expected {
		if p.check(tokenType) {
			p.advance()
			return true
		}
	}
	return false
}

// requires current token to be the expected type: it consumes and returns if it so; otherwise, reports an error
func (p *Parser) consume(expected scanner.TokenType, message string) scanner.Token {
	if p.check(expected) {
		return p.advance()
	}

	p.ParseError(p.peek(), message)
	panic(parseAbort{})
}

// checks syntax of expressions and reports errors
func (p *Parser) parseExpression() {
	defer p.recoverExpression()

	expr := p.expression()
	p.consume(scanner.SEMICOLON, "Expect ';' after expression.")
	p.exprs = append(p.exprs, expr)
}

// catches syntax error panic and calls synchronize to skip to next expression
func (p *Parser) recoverExpression() {
	if r := recover(); r != nil {
		if _, ok := r.(parseAbort); !ok {
			panic(r)
		}
		p.synchronize()
	}
}

// same func but for statemenets, to be improved later on
func (p *Parser) recoverStatement(stmt *ast.Stmt) {
	if r := recover(); r != nil {
		if _, ok := r.(parseAbort); !ok {
			panic(r)
		}
		p.synchronize()
		*stmt = nil
	}
}

// prints error message and sets p.IsError
func (p *Parser) ParseError(token scanner.Token, message string) {
	where := " at '" + token.Lexeme + "'"
	if p.isAtEnd() {
		where = " at the end"
	}
	fmt.Fprintf(os.Stderr, "[Line %d] Error%s: %s\n", token.Line, where, message)
	p.IsError = true
}

// skips to after the terminator or eof
func (p *Parser) synchronize() {
	if p.depth > 0 && p.check(scanner.RIGHT_BRACE) {
		return
	}

	if !p.isAtEnd() {
		p.advance()
	}
	for !p.isAtEnd() {
		if p.previous().Type == scanner.SEMICOLON {
			return
		}

		switch p.peek().Type {
		case scanner.REVEAL, scanner.WHEN, scanner.RITUAL, scanner.LEFT_BRACE:
			return
		case scanner.LEST, scanner.RIGHT_BRACE:
			if p.depth > 0 {
				return
			}
		case scanner.GRAIN, scanner.DRAM, scanner.SCROLL, scanner.RUNE, scanner.OMEN, scanner.SEAL:
			return
		}

		p.advance()
	}
}
