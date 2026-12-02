package textstats

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"unicode"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"empty", "", nil},
		{"only whitespace", "  \t\n  ", nil},
		{"simple", "Hello world", []string{"hello", "world"}},
		{"punctuation", "Hello, world! Hello...", []string{"hello", "world", "hello"}},
		{"digits split on dot", "go1.25 rocks", []string{"go1", "25", "rocks"}},
		{"unicode letters", "Héllo ÜBER straße", []string{"héllo", "über", "straße"}},
		{"apostrophe splits", "don't", []string{"don", "t"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Tokenize(tc.in)
			if !slices.Equal(got, tc.want) {
				t.Errorf("Tokenize(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestAnalyze_Basic(t *testing.T) {
	in := "the quick brown fox\nthe lazy dog\n\nThe end"
	got, err := Analyze(strings.NewReader(in), 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := Stats{
		Lines:  4,
		Words:  9,
		Chars:  38,
		Unique: 7,
		Top:    []WordCount{{"the", 3}, {"brown", 1}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Analyze() =\n %+v\nwant\n %+v", got, want)
	}
}

func TestAnalyze_TopN(t *testing.T) {
	in := "b a c b a b"
	tests := []struct {
		topN int
		want []WordCount
	}{
		{0, nil},
		{1, []WordCount{{"b", 3}}},
		{100, []WordCount{{"b", 3}, {"a", 2}, {"c", 1}}},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprint("top", tc.topN), func(t *testing.T) {
			got, err := Analyze(strings.NewReader(in), tc.topN)
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Top) != len(tc.want) || (len(tc.want) > 0 && !slices.Equal(got.Top, tc.want)) {
				t.Errorf("Top = %v, want %v", got.Top, tc.want)
			}
		})
	}
}

func TestAnalyze_NegativeTopN(t *testing.T) {
	_, err := Analyze(strings.NewReader("x"), -1)
	if !errors.Is(err, ErrInvalidTopN) {
		t.Fatalf("err = %v, want ErrInvalidTopN", err)
	}
}

func TestAnalyze_Empty(t *testing.T) {
	got, err := Analyze(strings.NewReader(""), 5)
	if err != nil {
		t.Fatal(err)
	}
	if got.Lines != 0 || got.Words != 0 || got.Chars != 0 || got.Unique != 0 || len(got.Top) != 0 {
		t.Errorf("Analyze(\"\") = %+v, want zero Stats", got)
	}
}

func TestAnalyze_CRLFAndRunes(t *testing.T) {
	got, err := Analyze(strings.NewReader("héllo wörld\r\nñ\r\n"), 0)
	if err != nil {
		t.Fatal(err)
	}
	if got.Lines != 2 || got.Chars != 12 || got.Words != 3 {
		t.Errorf("got Lines=%d Chars=%d Words=%d, want 2, 12, 3", got.Lines, got.Chars, got.Words)
	}
}

// A single line far longer than bufio.Scanner's default 64KB token limit.
func TestAnalyze_VeryLongLine(t *testing.T) {
	in := strings.Repeat("go ", 100_000)
	got, err := Analyze(strings.NewReader(in), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Lines != 1 || got.Words != 100_000 {
		t.Errorf("got Lines=%d Words=%d, want 1 and 100000", got.Lines, got.Words)
	}
}

func TestAnalyze_ReaderError(t *testing.T) {
	boom := errors.New("disk on fire")
	r := io.MultiReader(strings.NewReader("a b\n"), iotest.ErrReader(boom))
	_, err := Analyze(r, 1)
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want it to wrap %v", err, boom)
	}
}

func FuzzTokenize(f *testing.F) {
	for _, seed := range []string{"", "hello world", "Héllo, wörld!!", "a1b2 c3", "\x00\xff", "İstanbul"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for _, tok := range Tokenize(s) {
			if tok == "" {
				t.Fatalf("Tokenize(%q) produced an empty token", s)
			}
			for _, r := range tok {
				if unicode.IsSpace(r) || unicode.IsPunct(r) {
					t.Fatalf("Tokenize(%q): token %q contains separator %q", s, tok, r)
				}
			}
		}
	})
}

func BenchmarkAnalyze(b *testing.B) {
	text := strings.Repeat("the quick brown fox jumps over the lazy dog\n", 10_000)
	b.SetBytes(int64(len(text)))
	for b.Loop() {
		if _, err := Analyze(strings.NewReader(text), 10); err != nil {
			b.Fatal(err)
		}
	}
}

func ExampleAnalyze() {
	s, _ := Analyze(strings.NewReader("to be or not to be"), 2)
	fmt.Println(s.Words, s.Unique, s.Top)
	// Output: 6 4 [{be 2} {to 2}]
}
