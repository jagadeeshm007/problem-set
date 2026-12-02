package miniredis

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func parse(s string) (Value, error) { return ReadValue(bufio.NewReader(strings.NewReader(s))) }

func TestReadValue(t *testing.T) {
	tests := []struct {
		in   string
		want Value
	}{
		{"+OK\r\n", Value{Kind: SimpleString, Str: "OK"}},
		{"-ERR boom\r\n", Value{Kind: Error, Str: "ERR boom"}},
		{":-42\r\n", Value{Kind: Integer, Int: -42}},
		{"$5\r\nhello\r\n", Value{Kind: BulkString, Str: "hello"}},
		{"$0\r\n\r\n", Value{Kind: BulkString, Str: ""}},
		{"$-1\r\n", Value{Kind: BulkString, Null: true}},
		{"$7\r\na\r\nb\x00cd\r\n", Value{Kind: BulkString, Str: "a\r\nb\x00cd"}}, // binary safe
		{"*-1\r\n", Value{Kind: Array, Null: true}},
		{"*2\r\n$3\r\nGET\r\n$3\r\nkey\r\n", Value{Kind: Array, Elems: []Value{
			{Kind: BulkString, Str: "GET"}, {Kind: BulkString, Str: "key"}}}},
		{"*2\r\n:1\r\n*1\r\n+x\r\n", Value{Kind: Array, Elems: []Value{
			{Kind: Integer, Int: 1}, {Kind: Array, Elems: []Value{{Kind: SimpleString, Str: "x"}}}}}},
	}
	for _, tc := range tests {
		got, err := parse(tc.in)
		if err != nil {
			t.Errorf("ReadValue(%q) error: %v", tc.in, err)
			continue
		}
		if len(got.Elems) == 0 {
			got.Elems = nil
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("ReadValue(%q) =\n %+v\nwant\n %+v", tc.in, got, tc.want)
		}
	}
}

func TestReadValue_Errors(t *testing.T) {
	if _, err := parse(""); err != io.EOF {
		t.Errorf("empty input: err = %v, want io.EOF", err)
	}
	for _, in := range []string{"$5\r\nhel", "*2\r\n:1\r\n", "+OK", ":12"} {
		if _, err := parse(in); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("truncated %q: err = %v, want io.ErrUnexpectedEOF", in, err)
		}
	}
	for _, in := range []string{
		"?what\r\n",        // unknown type
		":abc\r\n",         // bad integer
		"$abc\r\nx\r\n",    // bad length
		"$-5\r\n",          // negative length other than -1
		"$3\r\nhelloo\r\n", // missing \r\n after payload
		"$99999999999\r\n", // too large: must not try to allocate it
		"*-2\r\n",          // bad array length
		"+OK\n",            // bare \n
	} {
		if _, err := parse(in); !errors.Is(err, ErrProtocol) {
			t.Errorf("malformed %q: err = %v, want ErrProtocol", in, err)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	vals := []Value{
		{Kind: SimpleString, Str: "PONG"},
		{Kind: Error, Str: "ERR nope"},
		{Kind: Integer, Int: 1234567890123},
		{Kind: BulkString, Str: "binary\r\nsafe"},
		{Kind: BulkString, Null: true},
		{Kind: Array, Null: true},
		{Kind: Array, Elems: []Value{{Kind: Integer, Int: 1}, {Kind: BulkString, Str: "two"}}},
	}
	var buf bytes.Buffer
	w := bufio.NewWriter(&buf)
	for _, v := range vals {
		if err := WriteValue(w, v); err != nil {
			t.Fatal(err)
		}
	}
	w.Flush()
	if !strings.HasPrefix(buf.String(), "+PONG\r\n-ERR nope\r\n:1234567890123\r\n$12\r\nbinary\r\nsafe\r\n$-1\r\n*-1\r\n") {
		t.Errorf("wire format wrong: %q", buf.String())
	}
	r := bufio.NewReader(&buf)
	for _, want := range vals {
		got, err := ReadValue(r)
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Elems) == 0 {
			got.Elems = nil
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("round trip: got %+v want %+v", got, want)
		}
	}
}

func FuzzReadValue(f *testing.F) {
	for _, s := range []string{"+OK\r\n", "$3\r\nabc\r\n", "*1\r\n:1\r\n", "*3\r\n$-1\r\n", "$999999999\r\n"} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = ReadValue(bufio.NewReader(bytes.NewReader(data))) // must never panic or hang
	})
}
