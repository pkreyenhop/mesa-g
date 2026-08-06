package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func usage() {
	fmt.Fprintf(os.Stderr, `mesa - a small Xerox Mesa interpreter

usage:
  mesa <file.mesa>        parse and run a Mesa program
  mesa -tokens <file>     dump the token stream
  mesa -ast <file>        dump a summary of the parsed module

`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}

	mode := "run"
	var path string
	for _, a := range args {
		switch a {
		case "-tokens":
			mode = "tokens"
		case "-ast":
			mode = "ast"
		case "-h", "--help":
			usage()
			return
		default:
			path = a
		}
	}
	if path == "" {
		usage()
		os.Exit(2)
	}

	src, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot read %s: %v\n", path, err)
		os.Exit(1)
	}

	switch mode {
	case "tokens":
		toks, err := NewLexer(string(src)).Tokenize()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(summarizeTokens(toks))
		return
	case "ast":
		m, err := ParseSource(string(src))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("%s: %s  (%d top-level items)\n", m.Name, m.Kind, len(m.Body.Items))
		return
	}

	m, err := ParseSource(string(src))
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", filepath.Base(path), err)
		os.Exit(1)
	}
	if err := NewInterp(os.Stdout).Run(m); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", filepath.Base(path), err)
		os.Exit(1)
	}
}
