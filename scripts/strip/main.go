package main

import (
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
)

func main() {
	paths, err := filepath.Glob("api/*.go")
	if err != nil {
		panic(err)
	}
	for _, p := range paths {
		set := token.NewFileSet()
		tree, err := parser.ParseFile(set, p, nil, 0)
		if err != nil {
			panic(err)
		}
		file, err := os.Create(p)
		if err != nil {
			panic(err)
		}
		if err := format.Node(file, set, tree); err != nil {
			panic(err)
		}
		if err := file.Close(); err != nil {
			panic(err)
		}
	}
}
