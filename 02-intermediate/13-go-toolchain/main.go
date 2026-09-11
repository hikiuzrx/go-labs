// Package main is the runnable companion to theory.md for this chapter.
//
// Most of the "go toolchain" is commands you run against this directory,
// not code you write -- so read the comments here as a guided tour, then
// actually run each command listed below from this directory:
//
//	go run .                                    # build to a temp dir, run, discard
//	go build .                                  # compile to ./toolchaindemo (unwritten until this)
//	go build -o bin/demo . && ./bin/demo        # explicit output path
//	go install .                                # build + copy binary to $GOBIN (or $(go env GOPATH)/bin)
//
//	GOOS=linux GOARCH=arm64 go build -o /tmp/demo-linux-arm64 .   # cross-compile, no C toolchain needed
//	file /tmp/demo-linux-arm64                                    # (on macOS/Linux) confirms it's an ELF binary, not Mach-O
//
//	go vet ./...                                # static analysis -- see theory.md section 5 for what it catches
//	gofmt -l .                                  # list files that are NOT canonically formatted (none, here)
//	gofmt -d .                                  # show what gofmt -w would change (nothing, here)
//	go doc .                                    # package-level doc, extracted straight from these comments
//	go doc .Greet                               # doc for one exported identifier
//
//	go generate ./...                           # re-runs gen/main.go, rewrites version_generated.go
//	cat version_generated.go                    # see the regenerated timestamp
//
//	go env GOOS GOARCH GOCACHE GOMODCACHE       # inspect toolchain configuration
//	go list ./...                               # list packages in this module (main, gen)
//	go list -f '{{.Deps}}' .                    # this package's full dependency list
//	go tool dist list | head -5                 # every GOOS/GOARCH pair the installed toolchain can target
//
//go:generate go run ./gen
package main

import (
	"fmt"
	"os/exec"
	"runtime"
	"runtime/debug"
	"strings"
)

// Greet returns a short, deterministic greeting. It exists purely so
// `go doc .Greet` (see the command list above) has something to print --
// go doc pulls this exact comment block straight from the source, with no
// separate documentation file or build step involved.
func Greet(name string) string {
	return "hello, " + name
}

func main() {
	fmt.Println("--- go-generate output (regenerate with `go generate ./...`) ---")
	fmt.Println("generated with Go version:", generatedWithGoVersion)
	fmt.Println("generated at (UTC):       ", generatedAt)

	fmt.Println()
	fmt.Println("--- runtime/debug.ReadBuildInfo: what `go build`/`go install` embed ---")
	printBuildInfo()

	fmt.Println()
	fmt.Println("--- runtime.GOOS / runtime.GOARCH: the platform THIS binary targets ---")
	fmt.Println("GOOS   =", runtime.GOOS)
	fmt.Println("GOARCH =", runtime.GOARCH)
	fmt.Println("(cross-compile a different pair with GOOS=... GOARCH=... go build -- see the")
	fmt.Println(" command list at the top of this file. These two never change at runtime; they")
	fmt.Println(" describe the platform the binary was BUILT for, baked in at compile time.)")

	fmt.Println()
	fmt.Println("--- shelling out to `go env`: reading toolchain configuration ---")
	printGoEnv("GOOS", "GOARCH", "GOCACHE", "GOMODCACHE")

	fmt.Println()
	fmt.Println(Greet("reader"))
}

// printBuildInfo reads the build metadata the Go toolchain embeds directly
// into every binary built in module mode -- the same data `go version -m
// <binary>` prints from outside the process, available from inside it too.
// Under `go run`, VCS settings are typically empty because `go run` builds
// to a throwaway temp binary; build/install a real binary to see them
// populated (assuming this directory is inside a git checkout).
func printBuildInfo() {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Println("(no build info -- not built in module mode)")
		return
	}

	fmt.Println("go version used to build:", info.GoVersion)
	fmt.Println("main module path:        ", info.Main.Path)

	for _, s := range info.Settings {
		switch s.Key {
		case "vcs", "vcs.revision", "vcs.time", "vcs.modified", "-trimpath", "CGO_ENABLED", "GOOS", "GOARCH":
			fmt.Printf("  %-14s = %s\n", s.Key, s.Value)
		}
	}
}

// printGoEnv shells out to `go env <vars...>` the same way a script or CI
// pipeline would, rather than re-implementing the toolchain's own config
// resolution (env vars, then the config file `go env -w` persists to,
// then compiled-in defaults). Shelling out to the real command is the
// supported way to read this from outside the go tool itself.
func printGoEnv(vars ...string) {
	out, err := exec.Command("go", append([]string{"env"}, vars...)...).Output()
	if err != nil {
		fmt.Println("go env failed:", err)
		return
	}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		fmt.Println(" ", line)
	}
}
