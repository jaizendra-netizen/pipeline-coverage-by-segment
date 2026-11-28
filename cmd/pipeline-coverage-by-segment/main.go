package main

import (
	"fmt"
	"os"
	"strconv"

	coverage "github.com/jaizendra-netizen/pipeline-coverage-by-segment"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprintln(os.Stderr, "usage: pipeline-coverage-by-segment segments.csv [--target 3]\nCSV columns: segment, open_pipeline, quota_remaining. More: https://www.onegtmlab.dev/glossary/pipeline-generation")
		os.Exit(2)
	}
	target := 3.0
	if len(args) >= 3 && args[1] == "--target" {
		v, err := strconv.ParseFloat(args[2], 64)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error: --target must be a number")
			os.Exit(1)
		}
		target = v
	}
	f, err := os.Open(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	defer f.Close()
	segs, err := coverage.FromCSV(f, target)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Print(coverage.Render(segs, target))
}
