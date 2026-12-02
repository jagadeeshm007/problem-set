// Command logstat summarizes access logs.
//
//	make run P=8 ARGS="problem_8/testdata/sample.log"
//	make run P=8 ARGS="-json -top 2 problem_8/testdata/sample.log"
//	cat problem_8/testdata/sample.log | go run ./problem_8/src/cmd/logstat
package main

import (
	"os"

	logstat "goprep/problem_8/src"
)

func main() {
	os.Exit(logstat.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
