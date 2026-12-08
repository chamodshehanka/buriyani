package lang

import (
	"strings"
	"testing"
)

func run(t *testing.T, src string) (string, error) {
	t.Helper()
	var b strings.Builder
	err := Run(src, &b)
	return b.String(), err
}

func TestPrograms(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"arith", `buriyani_start kanna(1 + 2 * 3, 10 / 4, 7 % 3) buriyani_finish`, "7 2.5 1\n"},
		{"while_break_continue", `buriyani_start
  bath i = 0
  badagini_nam (ow) {
    i = i + 1
    nam (i == 2) { thawa_ekak }
    nam (i > 4) { bada_piruna }
    kanna(i)
  }
buriyani_finish`, "1\n3\n4\n"},
		{"closure", `buriyani_start
  recipe counter() { bath n = 0; serve recipe() { n = n + 1; serve n } }
  bath c = counter()
  c(); c()
  kanna(c())
buriyani_finish`, "3\n"},
		{"else_if", `buriyani_start
  bath x = 5
  nam (x > 10) { kanna("big") } nathnam nam (x > 3) { kanna("mid") } nathnam { kanna("small") }
buriyani_finish`, "mid\n"},
		{"types", `buriyani_start kanna(wargaya(1), wargaya("a"), wargaya([]), wargaya({}), wargaya(his_pingana), wargaya(kanna)) buriyani_finish`, "ganan wachana pingana menu his_pingana recipe\n"},
		{"index_assign", `buriyani_start bath l = [1,2,3]; l[0] = 9; bath m = {}; m["a"] = l[-1]; kanna(l, m, dhiga(l)) buriyani_finish`, "[9, 2, 3] {\"a\": 3} 3\n"},
		{"easter_eggs", `buriyani_start kanna(bill(1000)); wattalappan() buriyani_finish`, "1100\nWattalappan served. Program eka sweet widihata iwarai.\n"},
		{"foreach_map_return", `buriyani_start
  recipe find(m) { hama (k : m) { nam (m[k] > 1) { serve k } } serve "none" }
  kanna(find({"a": 1, "b": 2}))
buriyani_finish`, "b\n"},
	}
	for _, c := range cases {
		got, err := run(t, c.src)
		if err != nil {
			t.Fatalf("%s: unexpected error %v", c.name, err)
		}
		if got != c.want {
			t.Fatalf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

func TestErrors(t *testing.T) {
	cases := []struct{ src, kind string }{
		{`kanna(1)`, "BathPichchilaError"},
		{`buriyani_start kanna(1)`, "BathPichchilaError"},
		{`buriyani_start kanna("x) buriyani_finish`, "BathPichchilaError"},
		{`buriyani_start nam (ow) { kanna(1) buriyani_finish`, "BathPichchilaError"},
		{`buriyani_start kanna(x) buriyani_finish`, "IngredientMissingError"},
		{`buriyani_start y = 1 buriyani_finish`, "IngredientMissingError"},
		{`buriyani_start kanna(1 / 0) buriyani_finish`, "HisPinganaError"},
		{`buriyani_start kanna([1][5]) buriyani_finish`, "HisPinganaError"},
		{`buriyani_start kanna([1] - 2) buriyani_finish`, "KukulBathMixError"},
		{`buriyani_start badagini_nam (ow) { } buriyani_finish`, "PotOverflowError"},
		{`buriyani_start recipe f(n) { serve f(n) } f(1) buriyani_finish`, "PotOverflowError"},
		{`buriyani_start recipe f(a) { serve a } f() buriyani_finish`, "RecipeError"},
		{`buriyani_start bath bath = 1 buriyani_finish`, "BathPichchilaError"},
		{`buriyani_start kanna(1 @ 2) buriyani_finish`, "BathPichchilaError"},
	}
	for _, c := range cases {
		_, err := run(t, c.src)
		if err == nil || !strings.HasPrefix(err.Error(), c.kind) {
			t.Fatalf("%q: want %s, got %v", c.src, c.kind, err)
		}
	}
}

func TestKottu(t *testing.T) {
	pantry := &List{Items: []Value{"rice", "chicken"}}
	extras := &List{Items: []Value{"egg", "lunu", "miris"}}

	got, err := builtins["kottu"].Fn(&Interp{}, 1, []Value{pantry, extras, "pol sambol"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	plate, ok := got.(*List)
	if !ok {
		t.Fatalf("expected a list, got %T", got)
	}
	if len(plate.Items) != 6 {
		t.Fatalf("expected 6 ingredients, got %d", len(plate.Items))
	}

	want := map[string]int{
		"rice": 1, "chicken": 1, "egg": 1,
		"lunu": 1, "miris": 1, "pol sambol": 1,
	}
	for _, item := range plate.Items {
		name, ok := item.(string)
		if !ok {
			t.Fatalf("expected string ingredient, got %T", item)
		}
		want[name]--
	}
	for name, count := range want {
		if count != 0 {
			t.Errorf("ingredient %q appeared %d times; want exactly once", name, 1-count)
		}
	}

	if len(pantry.Items) != 2 || pantry.Items[0] != "rice" || pantry.Items[1] != "chicken" {
		t.Errorf("kottu changed the original pantry: %v", pantry.Items)
	}
	if len(extras.Items) != 3 || extras.Items[0] != "egg" || extras.Items[1] != "lunu" || extras.Items[2] != "miris" {
		t.Errorf("kottu changed the original extras: %v", extras.Items)
	}
}

func TestKottuNeedsIngredients(t *testing.T) {
	_, err := builtins["kottu"].Fn(&Interp{}, 7, nil)
	if err == nil || !strings.HasPrefix(err.Error(), "RecipeError") {
		t.Fatalf("expected RecipeError for empty kottu, got %v", err)
	}
}
