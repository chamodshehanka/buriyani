package lang

import (
	"bufio"
	"errors"
	"io"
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

	cases := []struct{ name, input string }{
		{"LF", "Bdy\n24\n"},
		{"CRLF", "Bdy\r\n24\r\n"},
		{"byte order mark", "\uFEFFBdy\n24\n"},
		{"no final newline", "Bdy\n24"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			if err := RunWithIO(src, strings.NewReader(tc.input), &out); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := "Nama mokakda? Wayasa keeyada? Ayubowan Bdy!\nNext year: 25\n"
			if got := out.String(); got != want {
				t.Fatalf("got %q want %q", got, want)
			}
		})
	}
}

func TestAhannaPreservesSpaces(t *testing.T) {
	var out strings.Builder
	err := RunWithIO(`buriyani_start kanna("[" + ahanna() + "]") buriyani_finish`, strings.NewReader("  kottu  \n"), &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := out.String(), "[  kottu  ]\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestAhannaReadsUntilInputRunsOut(t *testing.T) {
	src := `buriyani_start
  bath total = 0
  badagini_nam (ow) {
    bath line = ahanna()
    nam (line == his_pingana) { bada_piruna }
    total = total + ganan(line)
  }
  kanna(total)
buriyani_finish`
	for _, input := range []string{"1\n2\n3\n", "1\n2\n3", ""} {
		var out strings.Builder
		if err := RunWithIO(src, strings.NewReader(input), &out); err != nil {
			t.Fatalf("%q: unexpected error: %v", input, err)
		}
		want := "6\n"
		if input == "" {
			want = "0\n"
		}
		if got := out.String(); got != want {
			t.Fatalf("%q: got %q want %q", input, got, want)
		}
	}
}

func TestAhannaLeavesUnusedInput(t *testing.T) {
	r := strings.NewReader("first\nsecond\nthird\n")
	for _, want := range []string{"got first\n", "got second\n", "got third\n"} {
		var out strings.Builder
		if err := RunWithIO(`buriyani_start kanna("got", ahanna()) buriyani_finish`, r, &out); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got := out.String(); got != want {
			t.Fatalf("got %q want %q", got, want)
		}
	}
}

// onlyReader hides every method except Read.
type onlyReader struct{ r io.Reader }

func (o onlyReader) Read(p []byte) (int, error) { return o.r.Read(p) }

func TestAhannaWithPlainReader(t *testing.T) {
	r := strings.NewReader("a\nb\n")
	var out strings.Builder
	if err := RunWithIO(`buriyani_start kanna(ahanna()) buriyani_finish`, onlyReader{r}, &out); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := out.String(); got != "a\n" || r.Len() != 2 {
		t.Fatalf("got %q with %d bytes left, want \"a\\n\" with 2 left", got, r.Len())
	}
}

func TestAhannaEcho(t *testing.T) {
	var out strings.Builder
	err := RunWith(`buriyani_start bath n = ahanna("Name? "); kanna("Hi", n); ahanna("More? ") buriyani_finish`,
		Options{In: strings.NewReader("Bdy\n"), Out: &out, Echo: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := out.String(), "Name? Bdy\nHi Bdy\nMore? \n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestAhannaFlushesBeforeReading(t *testing.T) {
	var screen strings.Builder
	w := bufio.NewWriter(&screen)
	seen := ""
	answers := strings.NewReader("x\n")
	in := readFunc(func(p []byte) (int, error) {
		if seen == "" {
			seen = screen.String()
		}
		return answers.Read(p)
	})
	if err := RunWithIO(`buriyani_start kanna("hi"); ahanna("Name? ") buriyani_finish`, in, w); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if seen != "hi\nName? " {
		t.Fatalf("screen showed %q while waiting for input", seen)
	}
}

type readFunc func([]byte) (int, error)

func (f readFunc) Read(p []byte) (int, error) { return f(p) }

func TestAhannaErrors(t *testing.T) {
	var nilReader *strings.Reader
	cases := []struct {
		name    string
		src     string
		input   io.Reader
		wantErr string
		wantOut string
	}{
		{"no input", `buriyani_start ahanna("Name? ") buriyani_finish`, nil,
			"AhannaError (line 1): Input ekak naha", ""},
		{"typed nil input", `buriyani_start ahanna() buriyani_finish`, nilReader,
			"AhannaError (line 1): Input ekak naha", ""},
		{"line too long", `buriyani_start ahanna("? ") buriyani_finish`, strings.NewReader(strings.Repeat("x", maxLineLen+1)),
			"AhannaError (line 1): Input eka kiyawanna ba", "? "},
		{"too many arguments", `buriyani_start ahanna("Name?", "Age?") buriyani_finish`, strings.NewReader("Bdy\n"),
			"RecipeError (line 1): 'ahanna' ekata ingredients 0-1 ona, eth dunne 2.", ""},
		{"non-string prompt", `buriyani_start ahanna(123) buriyani_finish`, strings.NewReader("Bdy\n"),
			"KukulBathMixError (line 1): 'ahanna' prompt eka wachanayak wenna ona, ganan newei.", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			err := RunWithIO(tc.src, tc.input, &out)
			if err == nil || !strings.HasPrefix(err.Error(), tc.wantErr) {
				t.Fatalf("want error starting %q, got %v", tc.wantErr, err)
			}
			if got := out.String(); got != tc.wantOut {
				t.Fatalf("output %q, want %q", got, tc.wantOut)
			}
		})
	}
}

func TestHugeNumbersAreErrors(t *testing.T) {
	cases := []struct{ input, kind string }{
		{"inf", "KukulBathMixError"},
		{"-Inf", "KukulBathMixError"},
		{"nan", "KukulBathMixError"},
		{"1e20", "PotOverflowError"},
		{"99999999999", "PotOverflowError"},
	}
	for _, tc := range cases {
		var out strings.Builder
		err := RunWithIO(`buriyani_start kanna("=" * ganan(ahanna())) buriyani_finish`, strings.NewReader(tc.input+"\n"), &out)
		if err == nil || !strings.HasPrefix(err.Error(), tc.kind) {
			t.Fatalf("%s: want %s, got %v", tc.input, tc.kind, err)
		}
	}
	if got, err := run(t, `buriyani_start kanna("ab" * 3, "x" * -2, "" * ganan("1e300")) buriyani_finish`); err != nil || got != "ababab  \n" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestHugeRangeStopsAtStepLimit(t *testing.T) {
	for _, n := range []string{`ganan("1e20")`, "99999999999"} {
		_, err := run(t, `buriyani_start hama (i : `+n+`) { } buriyani_finish`)
		if err == nil || !strings.HasPrefix(err.Error(), "PotOverflowError") {
			t.Fatalf("%s: want PotOverflowError, got %v", n, err)
		}
	}
}

func TestNoStepLimit(t *testing.T) {
	var out strings.Builder
	err := RunWith(`buriyani_start bath n = 0; hama (i : 3000000) { n = n + 1 } kanna(n) buriyani_finish`, Options{Out: &out})
	if err != nil || out.String() != "3000000\n" {
		t.Fatalf("got %q, %v", out.String(), err)
	}
}

func TestMisplacedControlFlow(t *testing.T) {
	cases := []string{
		`buriyani_start kanna(1) thawa_ekak kanna(2) buriyani_finish`,
		`buriyani_start nam (ow) { bada_piruna } buriyani_finish`,
		`buriyani_start serve 1 buriyani_finish`,
		`buriyani_start hama (i : 3) { recipe f() { bada_piruna } } buriyani_finish`,
	}
	for _, src := range cases {
		out, err := run(t, src)
		if err == nil || !strings.HasPrefix(err.Error(), "BathPichchilaError") || out != "" {
			t.Fatalf("%q: want BathPichchilaError and no output, got %q, %v", src, out, err)
		}
	}
	if got, err := run(t, `buriyani_start recipe f() { hama (i : 5) { nam (i == 2) { serve i } } } kanna(f()) buriyani_finish`); err != nil || got != "2\n" {
		t.Fatalf("serve inside a loop in a recipe: got %q, %v", got, err)
	}
}

// byteThenErr returns its data one byte at a time, with err alongside the last byte.
type byteThenErr struct {
	data string
	err  error
}

func (b *byteThenErr) Read(p []byte) (int, error) {
	if b.data == "" {
		return 0, io.EOF
	}
	p[0], b.data = b.data[0], b.data[1:]
	if b.data == "" {
		return 1, b.err
	}
	return 1, nil
}

func TestAhannaKeepsErrorReturnedWithByte(t *testing.T) {
	src := `buriyani_start kanna(ahanna()) buriyani_finish`
	var out strings.Builder
	err := RunWithIO(src, &byteThenErr{"x", errors.New("disk on fire")}, &out)
	if err == nil || !strings.Contains(err.Error(), "disk on fire") {
		t.Fatalf("want the read error, got %v (output %q)", err, out.String())
	}
	out.Reset()
	if err := RunWithIO(src, &byteThenErr{"xy", io.EOF}, &out); err != nil || out.String() != "xy\n" {
		t.Fatalf("final byte with EOF: got %q, %v", out.String(), err)
	}
}

func TestFractionalRangeTruncates(t *testing.T) {
	got, err := run(t, `buriyani_start bath n = 0; hama (i : 2.5) { n = n + 1 } hama (i : 0.5) { n = n + 10 } hama (i : -1) { n = n + 100 } kanna(n) buriyani_finish`)
	if err != nil || got != "2\n" {
		t.Fatalf("got %q, %v", got, err)
	}
}
