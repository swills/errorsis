// Command errorsis checks errors.Is calls for pointer-only error targets.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/swills/errorsis"
)

func main() {
	singlechecker.Main(errorsis.NoErrorIsStruct)
}
