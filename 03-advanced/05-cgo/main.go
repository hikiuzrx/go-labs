package main

// Run with: go run .   (a package, not a single file: it has .c/.h siblings)
//
// Inspect the machinery with:
//   go build -x -work .     # gcc invocations + temp dir with _cgo_* files
//   go tool cgo basics.go   # generated files land in ./_obj

func main() {
	demoBasics()
	demoExport()
	demoHandle()
	demoGateway()
}
