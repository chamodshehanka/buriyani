package lang

import (
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
)

// ---------- Values ----------

// Value is any Buriyani runtime value:
// float64, string, bool, Null, *List, *Map, *Func or *Builtin.
type Value any

type Null struct{}

var null = Null{}

type List struct{ Items []Value }

type Map struct {
	Keys []string
	Vals map[string]Value
}

type Func struct {
	Name   string
	Params []string
	Body   *Block
	Env    *Env
}

type Builtin struct {
	Name string
	Fn   func(in *Interp, line int, args []Value) (Value, error)
}

// TypeName returns the Buriyani name of a value's type.
func TypeName(v Value) string {
	switch v.(type) {
	case float64:
		return "ganan" // number
	case string:
		return "wachana" // string
	case bool:
		return "ow_naha" // boolean
	case Null:
		return "his_pingana" // null
	case *List:
		return "pingana" // list (a plate of things)
	case *Map:
		return "menu" // map
	case *Func, *Builtin:
		return "recipe" // function
	}
	return "nodanna"
}

// Show formats a value for printing.
func Show(v Value) string { return show(v, false) }

func show(v Value, nested bool) string {
	switch x := v.(type) {
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1e15 {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'g', -1, 64)
	case string:
		if nested {
			return strconv.Quote(x)
		}
		return x
	case bool:
		if x {
			return "ow"
		}
		return "naha"
	case Null:
		return "his_pingana"
	case *List:
		parts := make([]string, len(x.Items))
		for i, it := range x.Items {
			parts[i] = show(it, true)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *Map:
		parts := make([]string, len(x.Keys))
		for i, k := range x.Keys {
			parts[i] = strconv.Quote(k) + ": " + show(x.Vals[k], true)
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case *Func:
		if x.Name == "" {
			return "<recipe>"
		}
		return "<recipe " + x.Name + ">"
	case *Builtin:
		return "<recipe " + x.Name + ">"
	}
	return "?"
}

func truthy(v Value) bool {
	switch x := v.(type) {
	case bool:
		return x
	case Null:
		return false
	case float64:
		return x != 0
	case string:
		return x != ""
	}
	return true
}

// ---------- Environment ----------

type Env struct {
	vars   map[string]Value
	parent *Env
}

func NewEnv(parent *Env) *Env { return &Env{vars: map[string]Value{}, parent: parent} }

func (e *Env) get(name string) (Value, bool) {
	for s := e; s != nil; s = s.parent {
		if v, ok := s.vars[name]; ok {
			return v, true
		}
	}
	return nil, false
}

func (e *Env) set(name string, v Value) bool {
	for s := e; s != nil; s = s.parent {
		if _, ok := s.vars[name]; ok {
			s.vars[name] = v
			return true
		}
	}
	return false
}

// ---------- Interpreter ----------

// Interp runs Buriyani programs.
type Interp struct {
	Out      io.Writer
	MaxSteps int
	echo     bool
	in       *lineReader
	steps    int
	depth    int
	globals  *Env
}

const (
	maxDepth = 400
	// maxStringLen caps strings built with "text" * n.
	maxStringLen = 16 << 20
	// DefaultMaxSteps is the step budget used by Run and RunWithIO.
	DefaultMaxSteps = 5_000_000
)

type ctrl int

const (
	ctrlNone ctrl = iota
	ctrlBreak
	ctrlContinue
	ctrlReturn
)

func rtErr(kind string, line int, format string, a ...any) *BError {
	return &BError{Kind: kind, Msg: fmt.Sprintf(format, a...), Line: line}
}

// Options configures RunWith.
type Options struct {
	// In is where ahanna() reads its answers, one line per call. It is read
	// one byte at a time and never read past the last answer used, so the
	// same reader can be passed to several runs. Wrap slow sources such as
	// os.Stdin in a bufio.Reader. Nil means the program has no input.
	In io.Reader
	// Out receives kanna() output and ahanna() prompts. If it has a
	// Flush() error method, it is flushed before every ahanna() read.
	Out io.Writer
	// MaxSteps stops runaway programs with a PotOverflowError. 0 means no limit.
	MaxSteps int
	// Echo writes each answer to Out after reading it, so the output reads
	// like a terminal session even when the input is not typed live.
	Echo bool
}

// Run parses and executes a Buriyani program, writing output to out.
// ahanna() calls fail with an AhannaError; use RunWithIO or RunWith to give
// the program input.
func Run(src string, out io.Writer) error {
	return RunWith(src, Options{Out: out, MaxSteps: DefaultMaxSteps})
}

// RunWithIO is Run with input: ahanna() reads its answers from input.
func RunWithIO(src string, input io.Reader, out io.Writer) error {
	return RunWith(src, Options{In: input, Out: out, MaxSteps: DefaultMaxSteps})
}

// RunWith parses and executes a Buriyani program with the given options.
func RunWith(src string, o Options) error {
	prog, err := Parse(src)
	if err != nil {
		return err
	}
	in := &Interp{Out: o.Out, MaxSteps: o.MaxSteps, echo: o.Echo}
	if o.In != nil {
		in.in = newLineReader(o.In)
	}
	in.globals = NewEnv(nil)
	for name, b := range builtins {
		in.globals.vars[name] = b
	}
	_, _, err = in.execList(prog.Stmts, in.globals)
	return err
}

func (in *Interp) tick(line int) error {
	in.steps++
	if in.MaxSteps > 0 && in.steps > in.MaxSteps {
		return rtErr("PotOverflowError", line, "Buriyani eka godak welawa uyanawa (steps %d ikmawuna). Loop eka nawaththanna amathaka welada?", in.MaxSteps)
	}
	return nil
}

func (in *Interp) execList(stmts []Node, env *Env) (ctrl, Value, error) {
	for _, s := range stmts {
		c, v, err := in.exec(s, env)
		if err != nil || c != ctrlNone {
			return c, v, err
		}
	}
	return ctrlNone, nil, nil
}

func (in *Interp) exec(n Node, env *Env) (ctrl, Value, error) {
	if err := in.tick(n.LineNo()); err != nil {
		return ctrlNone, nil, err
	}
	switch s := n.(type) {
	case *LetStmt:
		v, err := in.eval(s.Value, env)
		if err != nil {
			return ctrlNone, nil, err
		}
		if _, exists := env.vars[s.Name]; exists && env != in.globals {
			return ctrlNone, nil, rtErr("DoubleBathError", s.Line, "'%s' kiyala bath ekak me pingane dan thiyenawa.", s.Name)
		}
		env.vars[s.Name] = v
	case *AssignStmt:
		v, err := in.eval(s.Value, env)
		if err != nil {
			return ctrlNone, nil, err
		}
		switch t := s.Target.(type) {
		case *Ident:
			if !env.set(t.Name, v) {
				return ctrlNone, nil, rtErr("IngredientMissingError", s.Line, "'%s' declare karala naha. Mulinma 'bath %s = ...' kiyala liyanna.", t.Name, t.Name)
			}
		case *IndexExpr:
			if err := in.setIndex(t, v, env); err != nil {
				return ctrlNone, nil, err
			}
		}
	case *ExprStmt:
		_, err := in.eval(s.X, env)
		return ctrlNone, nil, err
	case *IfStmt:
		c, err := in.eval(s.Cond, env)
		if err != nil {
			return ctrlNone, nil, err
		}
		if truthy(c) {
			return in.execList(s.Then.Stmts, NewEnv(env))
		}
		switch e := s.Else.(type) {
		case *Block:
			return in.execList(e.Stmts, NewEnv(env))
		case *IfStmt:
			return in.exec(e, env)
		}
	case *WhileStmt:
		for {
			c, err := in.eval(s.Cond, env)
			if err != nil {
				return ctrlNone, nil, err
			}
			if !truthy(c) {
				break
			}
			ct, v, err := in.execList(s.Body.Stmts, NewEnv(env))
			if err != nil {
				return ctrlNone, nil, err
			}
			if ct == ctrlBreak {
				break
			}
			if ct == ctrlReturn {
				return ct, v, nil
			}
			if err := in.tick(s.Line); err != nil {
				return ctrlNone, nil, err
			}
		}
	case *ForEachStmt:
		it, err := in.eval(s.Iter, env)
		if err != nil {
			return ctrlNone, nil, err
		}
		var items []Value
		count := -1.0
		switch x := it.(type) {
		case *List:
			items = append(items, x.Items...)
		case *Map:
			for _, k := range x.Keys {
				items = append(items, k)
			}
		case string:
			for _, r := range x {
				items = append(items, string(r))
			}
		case float64:
			// Counted lazily, so a huge number cannot allocate a huge slice first.
			// Fractional counts truncate, so 2.5 runs twice.
			count = math.Trunc(x)
		default:
			return ctrlNone, nil, rtErr("KukulBathMixError", s.Line, "'hama' walata pingana, menu, wachana hari ganan witharai. Labune %s.", TypeName(it))
		}
		for i := 0; ; i++ {
			var item Value
			if count >= 0 || math.IsNaN(count) {
				if !(float64(i) < count) {
					break
				}
				item = float64(i)
			} else {
				if i >= len(items) {
					break
				}
				item = items[i]
			}
			scope := NewEnv(env)
			scope.vars[s.Var] = item
			ct, v, err := in.execList(s.Body.Stmts, scope)
			if err != nil {
				return ctrlNone, nil, err
			}
			if ct == ctrlBreak {
				break
			}
			if ct == ctrlReturn {
				return ct, v, nil
			}
			if err := in.tick(s.Line); err != nil {
				return ctrlNone, nil, err
			}
		}
	case *BreakStmt:
		return ctrlBreak, nil, nil
	case *ContinueStmt:
		return ctrlContinue, nil, nil
	case *ReturnStmt:
		if s.Value == nil {
			return ctrlReturn, null, nil
		}
		v, err := in.eval(s.Value, env)
		return ctrlReturn, v, err
	}
	return ctrlNone, nil, nil
}

func (in *Interp) eval(n Node, env *Env) (Value, error) {
	switch e := n.(type) {
	case *NumLit:
		return e.Val, nil
	case *StrLit:
		return e.Val, nil
	case *BoolLit:
		return e.Val, nil
	case *NullLit:
		return null, nil
	case *Ident:
		v, ok := env.get(e.Name)
		if !ok {
			return nil, rtErr("IngredientMissingError", e.Line, "'%s' kiyana ingredient eka kitchen eke naha. Declare karanna amathaka welada?", e.Name)
		}
		return v, nil
	case *ListLit:
		l := &List{}
		for _, it := range e.Items {
			v, err := in.eval(it, env)
			if err != nil {
				return nil, err
			}
			l.Items = append(l.Items, v)
		}
		return l, nil
	case *MapLit:
		m := &Map{Vals: map[string]Value{}}
		for i := range e.Keys {
			k, err := in.eval(e.Keys[i], env)
			if err != nil {
				return nil, err
			}
			v, err := in.eval(e.Vals[i], env)
			if err != nil {
				return nil, err
			}
			ks := Show(k)
			if _, ok := m.Vals[ks]; !ok {
				m.Keys = append(m.Keys, ks)
			}
			m.Vals[ks] = v
		}
		return m, nil
	case *FuncLit:
		return &Func{Name: e.Name, Params: e.Params, Body: e.Body, Env: env}, nil
	case *PrefixExpr:
		v, err := in.eval(e.X, env)
		if err != nil {
			return nil, err
		}
		if e.Op == "!" {
			return !truthy(v), nil
		}
		f, ok := v.(float64)
		if !ok {
			return nil, rtErr("KukulBathMixError", e.Line, "%s ekak negative karanna ba.", TypeName(v))
		}
		return -f, nil
	case *InfixExpr:
		if e.Op == "&&" || e.Op == "||" {
			l, err := in.eval(e.L, env)
			if err != nil {
				return nil, err
			}
			if (e.Op == "&&" && !truthy(l)) || (e.Op == "||" && truthy(l)) {
				return l, nil
			}
			return in.eval(e.R, env)
		}
		l, err := in.eval(e.L, env)
		if err != nil {
			return nil, err
		}
		r, err := in.eval(e.R, env)
		if err != nil {
			return nil, err
		}
		return infix(e.Op, l, r, e.Line)
	case *IndexExpr:
		x, err := in.eval(e.X, env)
		if err != nil {
			return nil, err
		}
		idx, err := in.eval(e.Index, env)
		if err != nil {
			return nil, err
		}
		return index(x, idx, e.Line)
	case *CallExpr:
		fn, err := in.eval(e.Fn, env)
		if err != nil {
			return nil, err
		}
		args := make([]Value, len(e.Args))
		for i, a := range e.Args {
			if args[i], err = in.eval(a, env); err != nil {
				return nil, err
			}
		}
		return in.call(fn, args, e.Line)
	}
	return nil, rtErr("KitchenError", n.LineNo(), "meka uyanna danne naha")
}

func (in *Interp) call(fn Value, args []Value, line int) (Value, error) {
	switch f := fn.(type) {
	case *Builtin:
		return f.Fn(in, line, args)
	case *Func:
		if len(args) != len(f.Params) {
			return nil, rtErr("RecipeError", line, "'%s' recipe ekata ingredients %d ona, eth dunne %d.", nameOr(f.Name), len(f.Params), len(args))
		}
		in.depth++
		defer func() { in.depth-- }()
		if in.depth > maxDepth {
			return nil, rtErr("PotOverflowError", line, "'%s' recipe eka thamanta thamanma godak call karanawa (stack overflow). Base case eka thiyenawada?", nameOr(f.Name))
		}
		scope := NewEnv(f.Env)
		for i, p := range f.Params {
			scope.vars[p] = args[i]
		}
		c, v, err := in.execList(f.Body.Stmts, scope)
		if err != nil {
			return nil, err
		}
		if c == ctrlReturn {
			return v, nil
		}
		return null, nil
	}
	return nil, rtErr("RecipeError", line, "%s ekak uyanna (call karanna) ba. Eka recipe ekak newei.", TypeName(fn))
}

func nameOr(n string) string {
	if n == "" {
		return "nama nathi"
	}
	return n
}

func infix(op string, l, r Value, line int) (Value, error) {
	switch op {
	case "==":
		return equal(l, r), nil
	case "!=":
		return !equal(l, r), nil
	}
	lf, lok := l.(float64)
	rf, rok := r.(float64)
	if lok && rok {
		switch op {
		case "+":
			return lf + rf, nil
		case "-":
			return lf - rf, nil
		case "*":
			return lf * rf, nil
		case "/":
			if rf == 0 {
				return nil, rtErr("HisPinganaError", line, "0n beda karanna ba. Kawuruth kanna naha, pingana his.")
			}
			return lf / rf, nil
		case "%":
			if rf == 0 {
				return nil, rtErr("HisPinganaError", line, "0n ithuru ganna ba.")
			}
			return math.Mod(lf, rf), nil
		case "<":
			return lf < rf, nil
		case ">":
			return lf > rf, nil
		case "<=":
			return lf <= rf, nil
		case ">=":
			return lf >= rf, nil
		}
	}
	ls, lsok := l.(string)
	rs, rsok := r.(string)
	if op == "+" && (lsok || rsok) {
		return Show(l) + Show(r), nil
	}
	if lsok && rsok {
		switch op {
		case "<":
			return ls < rs, nil
		case ">":
			return ls > rs, nil
		case "<=":
			return ls <= rs, nil
		case ">=":
			return ls >= rs, nil
		}
	}
	if ll, ok := l.(*List); ok && op == "+" {
		if rl, ok := r.(*List); ok {
			items := append(append([]Value{}, ll.Items...), rl.Items...)
			return &List{Items: items}, nil
		}
	}
	if s, ok := l.(string); ok && op == "*" && rok {
		if math.IsNaN(rf) {
			return nil, rtErr("KukulBathMixError", line, "Wachanayak NaN parak wadi karanna ba.")
		}
		n := math.Max(0, math.Floor(rf))
		if s == "" || n == 0 {
			return "", nil
		}
		if n > float64(maxStringLen/len(s)) {
			return nil, rtErr("PotOverflowError", line, "Wachana eka godak loku wenawa (%s parak). Pot ekata ehema danna ba.", Show(rf))
		}
		return strings.Repeat(s, int(n)), nil
	}
	return nil, rtErr("KukulBathMixError", line, "%s %s %s karanna ba. Kukul saha bath wenama pinganwala.", TypeName(l), op, TypeName(r))
}

func equal(l, r Value) bool {
	switch a := l.(type) {
	case float64, string, bool, Null:
		return l == r
	case *List:
		b, ok := r.(*List)
		if !ok || len(a.Items) != len(b.Items) {
			return false
		}
		for i := range a.Items {
			if !equal(a.Items[i], b.Items[i]) {
				return false
			}
		}
		return true
	}
	return l == r
}

func index(x, idx Value, line int) (Value, error) {
	switch c := x.(type) {
	case *List:
		i, err := intIndex(idx, len(c.Items), line)
		if err != nil {
			return nil, err
		}
		return c.Items[i], nil
	case string:
		rs := []rune(c)
		i, err := intIndex(idx, len(rs), line)
		if err != nil {
			return nil, err
		}
		return string(rs[i]), nil
	case *Map:
		if v, ok := c.Vals[Show(idx)]; ok {
			return v, nil
		}
		return null, nil
	}
	return nil, rtErr("KukulBathMixError", line, "%s ekaka [index] ganna ba.", TypeName(x))
}

func intIndex(idx Value, n, line int) (int, error) {
	f, ok := idx.(float64)
	if !ok || f != math.Trunc(f) {
		return 0, rtErr("KukulBathMixError", line, "Index eka purna ganan (whole number) ekak wenna ona.")
	}
	i := int(f)
	if i < 0 {
		i += n
	}
	if i < 0 || i >= n {
		return 0, rtErr("HisPinganaError", line, "Pingane %d weni kalla naha. Thiyenne kalla %d yi.", int(f), n)
	}
	return i, nil
}

func (in *Interp) setIndex(t *IndexExpr, v Value, env *Env) error {
	x, err := in.eval(t.X, env)
	if err != nil {
		return err
	}
	idx, err := in.eval(t.Index, env)
	if err != nil {
		return err
	}
	switch c := x.(type) {
	case *List:
		i, err := intIndex(idx, len(c.Items), t.Line)
		if err != nil {
			return err
		}
		c.Items[i] = v
	case *Map:
		k := Show(idx)
		if _, ok := c.Vals[k]; !ok {
			c.Keys = append(c.Keys, k)
		}
		c.Vals[k] = v
	default:
		return rtErr("KukulBathMixError", t.Line, "%s ekaka item wenas karanna ba.", TypeName(x))
	}
	return nil
}

// ---------- Built-in recipes ----------

var builtins map[string]*Builtin

const noInputMsg = "Input ekak naha, eka nisa 'ahanna' ta uththarayak ganna ba."

func init() {
	argRange := func(name string, lo, hi int, line int, args []Value) error {
		if len(args) >= lo && len(args) <= hi {
			return nil
		}
		want := strconv.Itoa(lo)
		if hi != lo {
			want = fmt.Sprintf("%d-%d", lo, hi)
		}
		return rtErr("RecipeError", line, "'%s' ekata ingredients %s ona, eth dunne %d.", name, want, len(args))
	}
	argN := func(name string, n int, line int, args []Value) error {
		return argRange(name, n, n, line, args)
	}
	builtins = map[string]*Builtin{
		// kanna: print ("eat")
		"kanna": {"kanna", func(in *Interp, line int, args []Value) (Value, error) {
			parts := make([]string, len(args))
			for i, a := range args {
				parts[i] = Show(a)
			}
			fmt.Fprintln(in.Out, strings.Join(parts, " "))
			return null, nil
		}},
		// ahanna: asks a question and reads one line of input ("ask").
		// Returns his_pingana once the input runs out.
		"ahanna": {"ahanna", func(in *Interp, line int, args []Value) (Value, error) {
			if err := argRange("ahanna", 0, 1, line, args); err != nil {
				return nil, err
			}
			prompt := ""
			if len(args) == 1 {
				p, ok := args[0].(string)
				if !ok {
					return nil, rtErr("KukulBathMixError", line, "'ahanna' prompt eka wachanayak wenna ona, %s newei.", TypeName(args[0]))
				}
				prompt = p
			}
			if in.in == nil {
				return nil, rtErr("AhannaError", line, noInputMsg)
			}
			fmt.Fprint(in.Out, prompt)
			if f, ok := in.Out.(interface{ Flush() error }); ok {
				f.Flush()
			}
			answer, ok, err := in.in.readLine()
			if errors.Is(err, errNoInput) {
				return nil, rtErr("AhannaError", line, noInputMsg)
			}
			if err != nil {
				return nil, rtErr("AhannaError", line, "Input eka kiyawanna ba: %v", err)
			}
			if in.echo {
				fmt.Fprintln(in.Out, answer)
			}
			if !ok {
				return null, nil
			}
			return answer, nil
		}},
		// dhiga: length
		"dhiga": {"dhiga", func(in *Interp, line int, args []Value) (Value, error) {
			if err := argN("dhiga", 1, line, args); err != nil {
				return nil, err
			}
			switch x := args[0].(type) {
			case *List:
				return float64(len(x.Items)), nil
			case string:
				return float64(len([]rune(x))), nil
			case *Map:
				return float64(len(x.Keys)), nil
			}
			return nil, rtErr("KukulBathMixError", line, "%s ekaka dhiga (length) ganna ba.", TypeName(args[0]))
		}},
		// ekathu: append to a list
		"ekathu": {"ekathu", func(in *Interp, line int, args []Value) (Value, error) {
			if err := argN("ekathu", 2, line, args); err != nil {
				return nil, err
			}
			l, ok := args[0].(*List)
			if !ok {
				return nil, rtErr("KukulBathMixError", line, "'ekathu' karanna puluwan pinganakata (list) witharai.")
			}
			l.Items = append(l.Items, args[1])
			return l, nil
		}},
		// wargaya: type name
		"wargaya": {"wargaya", func(in *Interp, line int, args []Value) (Value, error) {
			if err := argN("wargaya", 1, line, args); err != nil {
				return nil, err
			}
			return TypeName(args[0]), nil
		}},
		// wachana: to string
		"wachana": {"wachana", func(in *Interp, line int, args []Value) (Value, error) {
			if err := argN("wachana", 1, line, args); err != nil {
				return nil, err
			}
			return Show(args[0]), nil
		}},
		// ganan: to number
		"ganan": {"ganan", func(in *Interp, line int, args []Value) (Value, error) {
			if err := argN("ganan", 1, line, args); err != nil {
				return nil, err
			}
			switch x := args[0].(type) {
			case float64:
				return x, nil
			case string:
				f, err := strconv.ParseFloat(strings.TrimSpace(x), 64)
				if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
					return nil, rtErr("KukulBathMixError", line, "\"%s\" ganan ekak newei.", x)
				}
				return f, nil
			case bool:
				if x {
					return 1.0, nil
				}
				return 0.0, nil
			}
			return nil, rtErr("KukulBathMixError", line, "%s ganan karanna ba.", TypeName(args[0]))
		}},
		// wattalappan: easter egg dessert
		"wattalappan": {"wattalappan", func(in *Interp, line int, args []Value) (Value, error) {
			fmt.Fprintln(in.Out, "Wattalappan served. Program eka sweet widihata iwarai.")
			return null, nil
		}},
		// bill: adds the famous 10% service charge
		"bill": {"bill", func(in *Interp, line int, args []Value) (Value, error) {
			if err := argN("bill", 1, line, args); err != nil {
				return nil, err
			}
			f, ok := args[0].(float64)
			if !ok {
				return nil, rtErr("KukulBathMixError", line, "Bill eka hadanna ganan ekak ona, %s newei.", TypeName(args[0]))
			}
			return math.Round(f * 1.1), nil
		}},
		// keys: keys of a menu (map), sorted
		"yathuru": {"yathuru", func(in *Interp, line int, args []Value) (Value, error) {
			if err := argN("yathuru", 1, line, args); err != nil {
				return nil, err
			}
			m, ok := args[0].(*Map)
			if !ok {
				return nil, rtErr("KukulBathMixError", line, "'yathuru' (keys) menu ekakata witharai.")
			}
			ks := append([]string{}, m.Keys...)
			sort.Strings(ks)
			l := &List{}
			for _, k := range ks {
				l.Items = append(l.Items, k)
			}
			return l, nil
		}},
	}
}
