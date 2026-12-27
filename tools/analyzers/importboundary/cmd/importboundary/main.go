package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/caioeverest/orpheus/tools/analyzers/importboundary"
)

func main() {
	singlechecker.Main(importboundary.Analyzer)
}
