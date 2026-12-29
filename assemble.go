// Command assemble reproduces an offline signed distribution. It never signs
// or changes the reviewer's manifest, and fails on the first byte mismatch.
package main

import (
	"broka/internal/catalog"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func main() {
	root, e := filepath.Abs("../dist")
	must(e)
	src, e := os.ReadFile("../metadata/catalog.json")
	must(e)
	idx, e := catalog.Decode(src, catalog.DefaultKey)
	must(e)
	if fmt.Sprintf("v%d", idx.Version) != os.Getenv("TAG") {
		panic("tag mismatch")
	}
	mode := os.Getenv("CHANNEL")
	var data map[string][]byte
	switch mode {
	case "packages":
		_, data, e = catalog.Build("../packages")
		must(e)
		if len(data)+2 != len(idx.Items) {
			panic("unexpected package set")
		}
	case "programs":
	default:
		panic("unknown channel")
	}
	must(os.Mkdir(root, 0755))
	for _, i := range idx.Items {
		var b []byte
		if mode == "programs" {
			if i.Kind != "program" {
				panic(i.ID)
			}
			b, e = os.ReadFile(filepath.Join("bin", i.ID))
			must(e)
		} else if i.Kind == "runtime" {
			b, e = os.ReadFile(filepath.Join("bin", i.ID))
			must(e)
		} else {
			b = data[i.ID]
			_, e = i.Unpack(b)
			must(e)
		}
		must(os.WriteFile(filepath.Join(root, i.File), b, 0644))
		if _, err := i.Get(context.Background(), root); err != nil {
			panic(fmt.Sprintf("artifact does not match signed catalog for %s", i.File))
		}
	}
	must(os.WriteFile(filepath.Join(root, "catalog.json"), src, 0644))
	list, e := json.Marshal(len(idx.Items))
	must(e)
	fmt.Printf("Verified %s signed files\n", list)
}
