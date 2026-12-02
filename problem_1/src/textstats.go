// Package textstats computes word statistics over a text stream.
package textstats

import (
	"errors"
	"io"
)

// ErrInvalidTopN is returned by Analyze when topN is negative.
var ErrInvalidTopN = errors.New("textstats: topN must be >= 0")

// WordCount pairs a word with how often it appeared.
type WordCount struct {
	Word  string
	Count int
}

// Stats is the result of Analyze.
type Stats struct {
	Lines  int         // number of lines ("a\nb" and "a\nb\n" are both 2)
	Words  int         // total tokens, see Tokenize
	Chars  int         // runes (not bytes), excluding line terminators
	Unique int         // distinct tokens
	Top    []WordCount // most frequent first; ties broken alphabetically
}

// Tokenize splits s into lowercase words.
// A word is a maximal run of letters or digits (unicode.IsLetter / unicode.IsDigit).
// Everything else is a separator.
func Tokenize(s string) []string {
	// TODO: implement
	return nil
}

// Analyze reads all of r and returns its statistics.
// Top holds at most topN entries. A read error from r must be returned wrapped (use %w).
func Analyze(r io.Reader, topN int) (Stats, error) {
	// TODO: implement
	return Stats{}, nil
}
