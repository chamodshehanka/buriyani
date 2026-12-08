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

func TestAhannaReadsInteractiveInput(t *testing.T) {
	src := `buriyani_start
  bath name = ahanna("Nama mokakda? ")
  bath age = ganan(ahanna("Wayasa keeyada? "))
  kanna("Ayubowan", name + "!")
  kanna("Next year:", age + 1)
buriyani_finish`

	var out strings.Builder
	err := RunWithIO(src, strings.NewReader("Bdy\n24\n"), &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := "Nama mokakda? Wayasa keeyada? Ayubowan Bdy!\nNext year: 25\n"
	if got := out.String(); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestAhannaPreservesSpacesAndAcceptsFinalLine(t *testing.T) {
	var out strings.Builder
	err := RunWithIO(`buriyani_start kanna("[" + ahanna() + "]") buriyani_finish`, strings.NewReader("  kottu  "), &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := out.String(), "[  kottu  ]\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestAhannaErrors(t *testing.T) {
	cases := []struct {
		name  string
		src   string
		input *strings.Reader
		kind  string
	}{
		{"without input stream", `buriyani_start ahanna("Name? ") buriyani_finish`, nil, "AhannaError"},
		{"end of input", `buriyani_start ahanna() buriyani_finish`, strings.NewReader(""), "AhannaError"},
		{"too many arguments", `buriyani_start ahanna("Name?", "Age?") buriyani_finish`, strings.NewReader("Bdy\n"), "RecipeError"},
		{"non-string prompt", `buriyani_start ahanna(123) buriyani_finish`, strings.NewReader("Bdy\n"), "KukulBathMixError"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			var err error
			if tc.input == nil {
				err = Run(tc.src, &out)
			} else {
				err = RunWithIO(tc.src, tc.input, &out)
			}
			if err == nil || !strings.HasPrefix(err.Error(), tc.kind) {
				t.Fatalf("expected %s, got %v", tc.kind, err)
			}
		})
	}
}
