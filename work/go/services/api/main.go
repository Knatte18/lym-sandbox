// main.go starts the program with the process's arguments, output streams and exit code.

package main

import "os"

// main runs the program and exits with its exit code.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
