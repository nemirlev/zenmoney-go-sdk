// Print the SDK's exported declarations from Go compiler data, one per line.
// Compare two revisions built by the same toolchain, never persisted snapshots.
package main

import (
	"encoding/json"
	"fmt"
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"log"
	"os"
	"strings"
)

func main() {
	// Input comes from go list -deps -export, including dependencies needed
	// by go/importer even when they aren't part of the SDK's public API.
	files := map[string]string{}
	var paths []string
	dec := json.NewDecoder(os.Stdin)
	for {
		var p struct {
			ImportPath, Name, Export string
			DepOnly                  bool
		}
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			log.Fatal(err)
		}
		files[p.ImportPath] = p.Export
		if !p.DepOnly && p.Name != "main" && !strings.Contains("/"+p.ImportPath+"/", "/internal/") {
			paths = append(paths, p.ImportPath)
		}
	}
	if len(paths) == 0 {
		log.Fatal("no public packages found")
	}
	imp := importer.ForCompiler(token.NewFileSet(), "gc", func(path string) (io.ReadCloser, error) {
		return os.Open(files[path])
	})
	for _, path := range paths {
		pkg, err := imp.Import(path)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("package", path, pkg.Name())
		for _, name := range pkg.Scope().Names() {
			if token.IsExported(name) {
				printObject(path+"."+name, pkg.Scope().Lookup(name))
			}
		}
	}
}

func printObject(name string, obj types.Object) {
	switch t := obj.(type) {
	case *types.Const:
		fmt.Println("const", name, t.Type(), t.Val().ExactString())
	case *types.Var:
		fmt.Println("var", name, t.Type())
	case *types.Func:
		fmt.Println("func", name, signature(t.Signature()))
	case *types.TypeName:
		if t.IsAlias() {
			fmt.Println("alias", name, types.Unalias(t.Type()))
			return
		}
		n := t.Type().(*types.Named)
		switch u := n.Underlying().(type) {
		case *types.Struct:
			fmt.Println("struct", name)
			for f := range u.Fields() {
				if f.Exported() {
					fmt.Println("field", name+"."+f.Name(), f.Type(), "embedded", f.Embedded())
				}
			}
		case *types.Signature:
			fmt.Println("type", name, signature(u))
		default:
			fmt.Println("type", name, u)
		}
		for m := range n.Methods() {
			if m.Exported() {
				s := m.Signature()
				fmt.Println("method", s.Recv().Type(), m.Name(), signature(s))
			}
		}
	}
}

// Renaming a parameter or result doesn't change the public signature.
func signature(s *types.Signature) *types.Signature {
	unnamed := func(tuple *types.Tuple) *types.Tuple {
		var vars []*types.Var
		for v := range tuple.Variables() {
			vars = append(vars, types.NewVar(token.NoPos, nil, "", v.Type()))
		}
		return types.NewTuple(vars...)
	}
	if s.TypeParams().Len() != 0 {
		return s
	}
	return types.NewSignatureType(nil, nil, nil, unnamed(s.Params()), unnamed(s.Results()), s.Variadic())
}
