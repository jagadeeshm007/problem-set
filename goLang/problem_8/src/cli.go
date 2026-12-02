package logstat

import "io"

// Run is the whole CLI, written as a function so it can be tested without
// building a binary or touching os.Args/os.Exit. It returns the exit code.
//
//	logstat [-json] [-top N] [-since RFC3339] [file ...]
//
// With no files (or "-") it reads stdin. See question.md for the output formats.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	// TODO: implement
	return 0
}
