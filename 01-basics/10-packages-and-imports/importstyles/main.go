package main

import (
	"fmt"

	geo "pkgdemo/importstyles/shapes"

	// blank import: we never reference sidefx by name, we only want its
	// init() to run for its side effect (see sidefx.go).
	_ "pkgdemo/importstyles/sidefx"
)

func main() {
	fmt.Println("CircleArea(2) =", geo.CircleArea(2))
}
