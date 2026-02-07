package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/jmhobbs/go-p3d"
)

func main() {
	flag.Usage = func() { fmt.Fprintln(os.Stderr, "usage: inspect-p3d <model.p3d>") }
	flag.Parse()

	path := flag.Arg(0)
	if path == "" {
		fmt.Fprintln(os.Stderr, "error: no input file specified")
		os.Exit(1)
	}

	p := p3d.P3D{}
	f, err := os.Open("model.p3d")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	err = p.Load(f)
	if err != nil {
		panic(err)
	}

	fmt.Printf("File           : %s\n", path)
	fmt.Printf("Version        : %d\n", p.Version)
	fmt.Printf("Number of LODs : %d\n", len(p.LODs))

	for i, lod := range p.LODs {
		fmt.Printf("--[LOD %d]------------------------\n", i)
		fmt.Printf("Points     : %d\n", len(lod.Points))
		fmt.Printf("Faces      : %d\n", len(lod.Faces))
		fmt.Printf("Selections : %d\n", len(lod.Selections))
		fmt.Printf("Resolution : %.02f\n", lod.Resolution)
	}
}
