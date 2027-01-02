// Package main runs the services/api greeting executable.
// It greets the people named on its command line, one line for each.
// The flag -style picks the style, and the flag -together greets all of them in one line.
// Flags stand before the names, and "--" ends them, so that a name may start with a hyphen.
// Without arguments it greets the world.
// A command line it refuses is explained on standard error, with exit code 2.
package main
