package lang

import (
	"bufio"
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
	In       *bufio.Reader
	Out      io.Writer
	MaxSteps int
	steps    int
	depth    int
	globals  *Env
}

const maxDepth = 400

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

// Run parses and executes a Buriyani program, writing output to out.
// Programs that need interactive input should use RunWithIO.
func Run(src string, out io.Writer) error {
	return RunWithIO(src, nil, out)
}

// RunWithIO parses and executes a Buriyani program using the supplied input
// and output streams. The input reader is shared across all ahanna() calls.
func RunWithIO(src string, input io.Reader, out io.Writer) error {
	prog, err := Parse(src)
	if err != nil {
		return err
	}
	in := &Interp{Out: out, MaxSteps: 5_000_000}
	if input != nil {
		in.In = bufio.NewReader(input)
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
			for i := 0; i < int(x); i++ {
				items = append(items, float64(i))
			}
		default:
			return ctrlNone, nil, rtErr("KukulBathMixError", s.Line, "'hama' walata pingana, menu, wachana hari ganan witharai. Labune %s.", TypeName(it))
		}
		for _, item := range items {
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
		return strings.Repeat(s, int(math.Max(0, rf))), nil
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

func init() {
	argN := func(name string, n int, line int, args []Value) error {
		if len(args) != n {
			return rtErr("RecipeError", line, "'%s' ekata ingredients %d ona, eth dunne %d.", name, n, len(args))
		}
		return nil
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
		// ahanna: asks the user a question and reads one line from input.
		"ahanna": {"ahanna", func(in *Interp, line int, args []Value) (Value, error) {
			if len(args) > 1 {
				return nil, rtErr("RecipeError", line, "'ahanna' ekata prompt ekak witharai denna puluwan.")
			}
			if len(args) == 1 {
				prompt, ok := args[0].(string)
				if !ok {
					return nil, rtErr("KukulBathMixError", line, "'ahanna' prompt eka wachanayak wenna ona.")
				}
				fmt.Fprint(in.Out, prompt)
			}
			if in.In == nil {
				return nil, rtErr("AhannaError", line, "Input stream ekak naha. 'ahanna' CLI eken run karanna.")
			}
			answer, err := in.In.ReadString('\n')
			if err != nil && err != io.EOF {
				return nil, rtErr("AhannaError", line, "Input eka kiyawanna ba: %v", err)
			}
			if err == io.EOF && answer == "" {
				return nil, rtErr("AhannaError", line, "Uththarayak labune naha. Program ekata input ekak denna.")
			}
			return strings.TrimRight(answer, "\r\n"), nil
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
				if err != nil {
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
