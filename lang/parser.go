package lang

import "strconv"

// ---------- AST ----------

type Node interface{ LineNo() int }

type (
	Program struct{ Stmts []Node }
	Block   struct {
		Stmts []Node
		Line  int
	}
	LetStmt struct {
		Name  string
		Value Node
		Line  int
	}
	AssignStmt struct {
		Target Node // *Ident or *IndexExpr
		Value  Node
		Line   int
	}
	ExprStmt struct {
		X    Node
		Line int
	}
	IfStmt struct {
		Cond Node
		Then *Block
		Else Node // *Block, *IfStmt or nil
		Line int
	}
	WhileStmt struct {
		Cond Node
		Body *Block
		Line int
	}
	ForEachStmt struct {
		Var  string
		Iter Node
		Body *Block
		Line int
	}
	BreakStmt    struct{ Line int }
	ContinueStmt struct{ Line int }
	ReturnStmt   struct {
		Value Node
		Line  int
	}

	Ident struct {
		Name string
		Line int
	}
	NumLit struct {
		Val  float64
		Line int
	}
	StrLit struct {
		Val  string
		Line int
	}
	BoolLit struct {
		Val  bool
		Line int
	}
	NullLit struct{ Line int }
	ListLit struct {
		Items []Node
		Line  int
	}
	MapLit struct {
		Keys []Node
		Vals []Node
		Line int
	}
	PrefixExpr struct {
		Op   string
		X    Node
		Line int
	}
	InfixExpr struct {
		Op   string
		L, R Node
		Line int
	}
	CallExpr struct {
		Fn   Node
		Args []Node
		Line int
	}
	IndexExpr struct {
		X, Index Node
		Line     int
	}
	FuncLit struct {
		Name   string
		Params []string
		Body   *Block
		Line   int
	}
)

func (n *Program) LineNo() int      { return 1 }
func (n *Block) LineNo() int        { return n.Line }
func (n *LetStmt) LineNo() int      { return n.Line }
func (n *AssignStmt) LineNo() int   { return n.Line }
func (n *ExprStmt) LineNo() int     { return n.Line }
func (n *IfStmt) LineNo() int       { return n.Line }
func (n *WhileStmt) LineNo() int    { return n.Line }
func (n *ForEachStmt) LineNo() int  { return n.Line }
func (n *BreakStmt) LineNo() int    { return n.Line }
func (n *ContinueStmt) LineNo() int { return n.Line }
func (n *ReturnStmt) LineNo() int   { return n.Line }
func (n *Ident) LineNo() int        { return n.Line }
func (n *NumLit) LineNo() int       { return n.Line }
func (n *StrLit) LineNo() int       { return n.Line }
func (n *BoolLit) LineNo() int      { return n.Line }
func (n *NullLit) LineNo() int      { return n.Line }
func (n *ListLit) LineNo() int      { return n.Line }
func (n *MapLit) LineNo() int       { return n.Line }
func (n *PrefixExpr) LineNo() int   { return n.Line }
func (n *InfixExpr) LineNo() int    { return n.Line }
func (n *CallExpr) LineNo() int     { return n.Line }
func (n *IndexExpr) LineNo() int    { return n.Line }
func (n *FuncLit) LineNo() int      { return n.Line }

// ---------- Parser ----------

type parser struct {
	toks  []Token
	pos   int
	loops int // loops around the current statement, inside the current recipe
	funcs int // recipes around the current statement
}

// Parse turns Buriyani source into a program tree.
func Parse(src string) (prog *Program, err error) {
	toks, err := Lex(src)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	defer func() {
		if r := recover(); r != nil {
			if be, ok := r.(*BError); ok {
				err = be
				return
			}
			panic(r)
		}
	}()
	return p.program(), nil
}

func (p *parser) cur() Token  { return p.toks[p.pos] }
func (p *parser) peek() Token { return p.toks[min(p.pos+1, len(p.toks)-1)] }
func (p *parser) next() Token {
	t := p.toks[p.pos]
	if p.pos < len(p.toks)-1 {
		p.pos++
	}
	return t
}
func (p *parser) is(lit string) bool {
	t := p.cur()
	return (t.Type == OP || t.Type == KEYWORD) && t.Lit == lit
}
func (p *parser) fail(format string, a ...any) { panic(syntaxErr(p.cur().Line, format, a...)) }
func (p *parser) expect(lit string) Token {
	if !p.is(lit) {
		got := p.cur().Lit
		if p.cur().Type == EOF {
			got = "file eke anthima"
		}
		p.fail("'%s' ona, eth hambune '%s'.", lit, got)
	}
	return p.next()
}
func (p *parser) ident() string {
	t := p.cur()
	if t.Type != IDENT {
		if t.Type == KEYWORD {
			p.fail("'%s' kiyanne keyword ekak. Ekata nama widihata danna ba.", t.Lit)
		}
		p.fail("nama (identifier) ekak ona, eth hambune '%s'.", t.Lit)
	}
	p.next()
	return t.Lit
}
func (p *parser) semi() {
	for p.is(";") {
		p.next()
	}
}

func (p *parser) program() *Program {
	if !p.is("buriyani_start") {
		p.fail("Pot eka open karala naha. Program eka 'buriyani_start' walin patan ganna ona.")
	}
	p.next()
	prog := &Program{}
	for !p.is("buriyani_finish") {
		if p.cur().Type == EOF {
			p.fail("Pot eka wahala naha. Anthimata 'buriyani_finish' amathaka wela.")
		}
		prog.Stmts = append(prog.Stmts, p.statement())
	}
	p.next()
	p.semi()
	if p.cur().Type != EOF {
		p.fail("'buriyani_finish' passe kisi deyak liyanna ba. Pot eka wahala iwarai.")
	}
	return prog
}

func (p *parser) block() *Block {
	line := p.expect("{").Line
	b := &Block{Line: line}
	for !p.is("}") {
		if p.cur().Type == EOF {
			panic(syntaxErr(line, "'{' eka arapu block eka '}' walin wahala naha."))
		}
		if p.is("buriyani_finish") {
			p.fail("Block eka wahanna kalin pot eka wahanna hadanawa. '}' ekak missing.")
		}
		b.Stmts = append(b.Stmts, p.statement())
	}
	p.next()
	return b
}

func (p *parser) statement() Node {
	t := p.cur()
	var s Node
	switch {
	case p.is("bath"):
		p.next()
		name := p.ident()
		p.expect("=")
		s = &LetStmt{Name: name, Value: p.expr(0), Line: t.Line}
	case p.is("recipe") && p.peek().Type == IDENT:
		p.next()
		name := p.ident()
		fn := p.funcRest(name, t.Line)
		s = &LetStmt{Name: name, Value: fn, Line: t.Line}
	case p.is("nam"):
		s = p.ifStmt()
	case p.is("badagini_nam"):
		p.next()
		p.expect("(")
		cond := p.expr(0)
		p.expect(")")
		s = &WhileStmt{Cond: cond, Body: p.loopBody(), Line: t.Line}
	case p.is("hama"):
		p.next()
		p.expect("(")
		v := p.ident()
		p.expect(":")
		it := p.expr(0)
		p.expect(")")
		s = &ForEachStmt{Var: v, Iter: it, Body: p.loopBody(), Line: t.Line}
	case p.is("bada_piruna"):
		if p.loops == 0 {
			p.fail("'bada_piruna' (break) loop ekak athule witharai liyanna puluwan.")
		}
		p.next()
		s = &BreakStmt{Line: t.Line}
	case p.is("thawa_ekak"):
		if p.loops == 0 {
			p.fail("'thawa_ekak' (continue) loop ekak athule witharai liyanna puluwan.")
		}
		p.next()
		s = &ContinueStmt{Line: t.Line}
	case p.is("serve"):
		if p.funcs == 0 {
			p.fail("'serve' (return) recipe ekak athule witharai liyanna puluwan.")
		}
		p.next()
		var v Node
		if !p.is(";") && !p.is("}") && p.cur().Line == t.Line {
			v = p.expr(0)
		}
		s = &ReturnStmt{Value: v, Line: t.Line}
	case p.is("nathnam"):
		p.fail("'nathnam' ekak thiyenne 'nam' ekak nathuwa.")
	case p.is("buriyani_start"):
		p.fail("Pot eka dennam open karanna ba. 'buriyani_start' eka paarak witharai.")
	default:
		x := p.expr(0)
		if p.is("=") {
			p.next()
			switch x.(type) {
			case *Ident, *IndexExpr:
			default:
				panic(syntaxErr(t.Line, "Meekata value ekak assign karanna ba."))
			}
			s = &AssignStmt{Target: x, Value: p.expr(0), Line: t.Line}
		} else {
			s = &ExprStmt{X: x, Line: t.Line}
		}
	}
	p.semi()
	return s
}

func (p *parser) ifStmt() Node {
	line := p.expect("nam").Line
	p.expect("(")
	cond := p.expr(0)
	p.expect(")")
	n := &IfStmt{Cond: cond, Then: p.block(), Line: line}
	if p.is("nathnam") {
		p.next()
		if p.is("nam") {
			n.Else = p.ifStmt()
		} else {
			n.Else = p.block()
		}
	}
	return n
}

func (p *parser) funcRest(name string, line int) *FuncLit {
	p.expect("(")
	var params []string
	for !p.is(")") {
		params = append(params, p.ident())
		if !p.is(")") {
			p.expect(",")
		}
	}
	p.next()
	loops := p.loops
	p.loops = 0
	p.funcs++
	body := p.block()
	p.funcs--
	p.loops = loops
	return &FuncLit{Name: name, Params: params, Body: body, Line: line}
}

func (p *parser) loopBody() *Block {
	p.loops++
	defer func() { p.loops-- }()
	return p.block()
}

var prec = map[string]int{
	"||": 1, "&&": 2,
	"==": 3, "!=": 3,
	"<": 4, ">": 4, "<=": 4, ">=": 4,
	"+": 5, "-": 5,
	"*": 6, "/": 6, "%": 6,
}

func (p *parser) expr(minPrec int) Node {
	left := p.unary()
	for {
		t := p.cur()
		pr, ok := prec[t.Lit]
		if t.Type != OP || !ok || pr <= minPrec {
			return left
		}
		p.next()
		right := p.expr(pr)
		left = &InfixExpr{Op: t.Lit, L: left, R: right, Line: t.Line}
	}
}

func (p *parser) unary() Node {
	t := p.cur()
	if t.Type == OP && (t.Lit == "-" || t.Lit == "!") {
		p.next()
		return &PrefixExpr{Op: t.Lit, X: p.unary(), Line: t.Line}
	}
	return p.postfix(p.primary())
}

func (p *parser) postfix(x Node) Node {
	for {
		t := p.cur()
		switch {
		case p.is("("):
			p.next()
			var args []Node
			for !p.is(")") {
				args = append(args, p.expr(0))
				if !p.is(")") {
					p.expect(",")
				}
			}
			p.next()
			x = &CallExpr{Fn: x, Args: args, Line: t.Line}
		case p.is("["):
			p.next()
			idx := p.expr(0)
			p.expect("]")
			x = &IndexExpr{X: x, Index: idx, Line: t.Line}
		default:
			return x
		}
	}
}

func (p *parser) primary() Node {
	t := p.cur()
	switch t.Type {
	case NUMBER:
		p.next()
		v, _ := strconv.ParseFloat(t.Lit, 64)
		return &NumLit{Val: v, Line: t.Line}
	case STRING:
		p.next()
		return &StrLit{Val: t.Lit, Line: t.Line}
	case IDENT:
		p.next()
		return &Ident{Name: t.Lit, Line: t.Line}
	case KEYWORD:
		switch t.Lit {
		case "ow", "naha":
			p.next()
			return &BoolLit{Val: t.Lit == "ow", Line: t.Line}
		case "his_pingana":
			p.next()
			return &NullLit{Line: t.Line}
		case "recipe":
			p.next()
			return p.funcRest("", t.Line)
		}
		p.fail("'%s' meka thiyenna ona thana meka newei.", t.Lit)
	case OP:
		switch t.Lit {
		case "(":
			p.next()
			x := p.expr(0)
			p.expect(")")
			return x
		case "[":
			p.next()
			l := &ListLit{Line: t.Line}
			for !p.is("]") {
				l.Items = append(l.Items, p.expr(0))
				if !p.is("]") {
					p.expect(",")
				}
			}
			p.next()
			return l
		case "{":
			p.next()
			m := &MapLit{Line: t.Line}
			for !p.is("}") {
				m.Keys = append(m.Keys, p.expr(0))
				p.expect(":")
				m.Vals = append(m.Vals, p.expr(0))
				if !p.is("}") {
					p.expect(",")
				}
			}
			p.next()
			return m
		}
	case EOF:
		p.fail("Recipe eka meda nawaththala. File eka iwarai.")
	}
	p.fail("'%s' kiyana eka methana therenne naha.", t.Lit)
	return nil
}
