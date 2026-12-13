# Modules and Dependency Management

## From GOPATH to modules

Before Go 1.11, every Go source tree had to live inside a single global
workspace (`GOPATH/src`), and there was no per-project record of which
dependency versions a build actually used. Two projects on the same machine
needing different versions of the same library was simply unsupported —
whatever was checked out in `GOPATH/src` was the only version anyone got.
The stop-gap fix (`vendor/` directories copying dependency source directly
into a project) solved the conflict problem but at the cost of bloated
repositories and entirely manual version bookkeeping.

Go modules (Go 1.11+) replace both mechanisms with two files that make
dependency state explicit and machine-checkable: **`go.mod`** (what this
project requires) and **`go.sum`** (proof that what got downloaded is what
was expected). Projects can live anywhere on disk — the module system no
longer cares where the directory sits, only what `go.mod` inside it says.

## Anatomy of `go.mod`

```
module example.com/myapp

go 1.22

require (
    example.com/greetings v1.2.0
    example.com/mathutil  v1.0.0
)

replace example.com/mathutil v1.0.0 => ../local-mathutil

exclude example.com/badlib v1.0.0
```

- **`module`** — the module's own identity: the import path prefix every
  package inside this tree is addressed by. This is a name, not a network
  call; it only becomes fetchable if it also happens to be a real repository
  path, which is the convention for anything meant to be published (see the
  `10-packages-and-imports` lesson for how import paths are derived from
  this line plus directory structure).
- **`go`** — the language version the module's syntax and semantics target.
  It does not pin a toolchain version to run the build with (that's a
  separate, newer `toolchain` directive) — it tells the compiler which
  language behavior to apply.
- **`require`** — one line per direct or transitive dependency, each an
  exact `module path` + `version` pair. There is never a version *range*
  here — every entry names one specific, immutable version.
- **`replace`** — redirects a module path (optionally at a specific version)
  to a different source: another version, a fork, or, most commonly during
  local development, a path on disk. It only affects builds of *this*
  module — a `replace` never propagates to anyone who imports your module.
- **`exclude`** — removes one specific version from consideration during
  resolution, forcing Go to pick a different (typically higher) version if
  anything in the graph asked for the excluded one. Rare in practice.

## Semantic Versioning (semver.org)

Go's whole resolution model is only coherent because it assumes every
dependency follows [Semantic Versioning](https://semver.org/): version
strings of the form `vMAJOR.MINOR.PATCH`, optionally extended with a
pre-release tag and build metadata, e.g. `v1.4.2`, `v2.0.0-beta.1`,
`v1.4.2+build.7`. The three numbers are a *contract*, not decoration:

- **MAJOR** bumps when a breaking, backward-incompatible change is made.
- **MINOR** bumps when functionality is added in a backward-compatible way.
- **PATCH** bumps for backward-compatible bug fixes only.

The load-bearing promise here is: bumping MINOR or PATCH must never break
code written against an earlier version with the same MAJOR. Every
automated tool in the Go dependency chain — MVS, `go get -u`, the checksum
database — is built assuming that promise holds. It's a social contract
enforced by convention and testing, not something the compiler verifies for
you; a library author who bumps PATCH while secretly breaking an API has
violated semver, and every tool downstream will mis-trust that version as a
result.

Go additionally *encodes* the MAJOR version into the import path itself for
anything v2 or higher — this is Go's own rule on top of semver, called the
**import compatibility rule**: v1 and v0 share one import path, but v2 must
be imported as `example.com/mathutil/v2`, v3 as `.../v3`, and so on. The
reasoning: since MAJOR bumps are allowed to break APIs, letting two
incompatible majors share one import path would make "which version does
this import statement mean" ambiguous inside a single build. Encoding the
major version into the path means v1 and v2 of the same library are, from
Go's point of view, simply two *different* packages that happen to be
related — both can be imported into the same program simultaneously without
conflict.

Pre-release versions (`v1.4.2-beta.1`) and versions with build metadata
(`v1.4.2+incompatible`) are recognized by Go's tooling but treated
specially: pre-release versions are never selected automatically by `go get
-u` or MVS unless explicitly requested, since they're not yet a stable
promise.

## Minimal Version Selection (MVS)

When your dependency graph asks for the same module at multiple different
versions — because you require it directly, and something you depend on
requires it too, at a different version — Go doesn't reach for the
*newest* version that satisfies everyone (the way npm or pip typically do).
It uses **Minimal Version Selection**: for each module, pick the *lowest*
version that is still `>=` every version requested anywhere in the graph.

Worked example:

```
myapp requires:              greetings v1.2.0
greetings v1.2.0 requires:   mathutil  v1.1.0
myapp also requires:         mathutil  v1.3.0   (directly)
```

Three requirements touch `mathutil`: `v1.1.0` (transitively, via
`greetings`) and `v1.3.0` (directly, from `myapp`). MVS takes the maximum of
those *lower bounds* — `v1.3.0` — because that's the smallest version that
is still `>=` both constraints simultaneously. Nothing higher is fetched
unless something in the graph explicitly asks for it. This is deliberately
conservative: the build stays on the lowest version anyone has actually
vouched for, rather than always chasing whatever the newest release happens
to be — which keeps builds reproducible without needing a lockfile-solving
step, since the "solve" is just "take the max of the requested minimums,"
a deterministic, order-independent computation over the whole graph.

Upgrading is then an explicit act, not something that happens silently on
every build: `go get -u` (or `go get module@version`) rewrites the `require`
line to a new floor, and the next build picks that new floor up through the
exact same MVS computation.

## `go.sum`: two independent hashes per module version

For every module version that ever enters the build graph, `go.sum` records
**two separate lines**, and it's easy to assume they check against each
other — they don't. Each line is an independent fingerprint of a different
object, verified only against a *future re-fetch of that same object*,
never against its sibling line.

Both lines are produced by the same algorithm (`dirhash.Hash1`, from
`golang.org/x/mod/sumdb/dirhash`): list the relevant files, hash each one
individually, build a sorted manifest of `hash  filename` lines, then hash
*that manifest* as one blob, and base64-encode the result with an `h1:`
prefix. The only difference between the two `go.sum` lines for a module is
**which set of files gets fed into that algorithm**.

Take two example dependencies of a module `example.com/myapp`:

```
example.com/greetings v1.2.0
example.com/mathutil  v1.0.0
```

Say `greetings v1.2.0`'s published source is exactly two files:

```
greetings/
├── go.mod          (module example.com/greetings \n\n go 1.18)
└── greetings.go     (package greetings; func Hello...)
```

**Line 1 — full module hash.** Feeds *every file in the module* (both
`go.mod` and `greetings.go` here) through `Hash1`: each file is hashed on
its own, the two per-file hashes go into a sorted manifest, and the
manifest itself is hashed once more. This is what's checked whenever the
*full source* is fetched — e.g. when `go build` needs to actually compile
`greetings`.

**Line 2 — `/go.mod`-only hash.** Feeds *only* `greetings`'s own `go.mod`
through the same `Hash1` algorithm, treated as a one-file manifest. This is
what's checked whenever Go only needs to *read a requirement list* without
pulling the whole module — which happens constantly during MVS graph
resolution, since Go often has to inspect a transitive dependency's `go.mod`
to see what *it* requires, long before deciding whether that dependency's
full source is even needed in the final build.

The resulting `go.sum` entries for both example modules:

```
example.com/greetings v1.2.0 h1:kL9xVv...=
example.com/greetings v1.2.0/go.mod h1:eBwQ7t...=
example.com/mathutil v1.0.0 h1:mN2vQz...=
example.com/mathutil v1.0.0/go.mod h1:pQ7zRs...=
```

Four lines, two per module, and no line is ever compared against another
line — each is compared only against a fresh recomputation of the exact
same file set, the next time that file set is fetched:

| Saved line | Recomputed from | Checked when |
|---|---|---|
| `greetings v1.2.0 h1:...` | full source tree, re-downloaded | `go build` needs to actually compile `greetings` |
| `greetings v1.2.0/go.mod h1:...` | just `go.mod`, re-fetched | MVS needs to see what `greetings` itself requires |

If a mirror or an attacker ever serves different bytes for a version number
that's supposed to be immutable, the freshly computed hash won't match the
one already committed to `go.sum`, and the build fails hard rather than
silently compiling tampered code.

## Where the hashes get their trust: `GOSUMDB` and `GONOSUMCHECK`

`go.sum` alone only proves *self-consistency* over time on one machine — it
stops a dependency from silently changing after the first time you fetched
it. To also protect the *very first* fetch (so a compromised proxy can't
hand you a poisoned version on day one and have it quietly become "trusted
forever"), Go additionally checks new entries against `sum.golang.org`, the
public checksum database (`GOSUMDB`), before writing them into `go.sum`.
This is what stops a supply-chain attack where a module's own upstream
history is rewritten — a version's recorded hash there is permanent and
publicly auditable, so a later attempt to serve different bytes under the
same version number is caught by everyone who fetches it after the tamper,
not just people who already had it cached.

## `GOPROXY` and the local module cache

By default, `go build`/`go get` don't talk to a module's source repository
directly — they go through a **module proxy** (`GOPROXY`, defaulting to
`https://proxy.golang.org,direct`), which caches published module versions
and serves them over a simple, cacheable HTTP API
(`.info` / `.mod` / `.zip` per version). This is both a speed optimization
and a reliability one: the proxy keeps serving a version even if the
original repository is deleted, renamed, or force-pushed over.

Whatever gets fetched — via proxy or direct — lands in a shared local cache
at `$GOPATH/pkg/mod` (or `$GOMODCACHE`), keyed by module path and version.
Every project on the machine reads from this same cache, so ten projects
that all depend on `mathutil v1.0.0` download it exactly once, not ten
times, and the cache is what a fresh `go build` re-verifies against
`go.sum` rather than re-fetching over the network.

## How `go install pkg@version` finds an *exact* version without "searching"

It's tempting to think resolving a dependency version means Go searches for
"the right one." For anything already pinned in `go.mod`, there's no search
at all — the version string is already sitting in the file, and Go issues a
direct, keyed lookup:

```
GET https://proxy.golang.org/example.com/greetings/@v/v1.2.0.info
GET https://proxy.golang.org/example.com/greetings/@v/v1.2.0.mod
GET https://proxy.golang.org/example.com/greetings/@v/v1.2.0.zip
```

This works because every published module version is **immutable by
design** — `v1.2.0` of a given module always resolves to the exact same
bytes, forever (enforced by the checksum database refusing to let a
version's recorded hash ever change). So "find v1.2.0" isn't a search
problem, it's a direct fetch by an exact key, the same way fetching a
specific git commit by its hash isn't a "search."

`go install pkg@latest` is the one place actual version *resolution*
happens: Go queries the proxy's version list for that module, picks the
highest version that qualifies (skipping pre-releases unless none exist),
and then immediately pins to that concrete version for the fetch — it's a
one-time resolution step, not an ongoing "always get whatever is newest"
behavior. Regular builds driven by `go.mod` never do a `@latest` lookup at
all.

## Common commands

- **`go mod init <module-path>`** — creates a new `go.mod` for the current
  directory tree.
- **`go mod tidy`** — adds `require` entries for every module actually
  imported by the code but missing from `go.mod`, and removes entries no
  longer imported anywhere; also brings `go.sum` in sync. The command you
  run before every commit to keep both files honest.
- **`go mod download`** — fetches everything `go.mod` currently requires
  into the local module cache without building anything.
- **`go mod vendor`** — writes a `vendor/` directory containing a full copy
  of all dependencies, for environments that need a fully offline,
  network-independent build.
- **`go mod why <module>`** — explains *why* a given module is in the
  dependency graph, by printing the shortest import path that pulls it in.
- **`go mod graph`** — prints the full requirement graph as edges, useful
  for spotting exactly where a version constraint originates.
- **`go get <module>@<version>`** — updates (or adds) a specific
  requirement to a specific version; `go get -u` upgrades everything to the
  latest version compatible with existing MAJOR constraints.

## Private modules

Modules under a private/internal domain won't be found on the public
checksum database or public proxy, and shouldn't be sent there in the first
place. Two environment variables opt specific path patterns out of the
public infrastructure:

```
export GOPRIVATE="git.example.com/*,example.com/internal/*"
export GOPROXY="https://proxy.example.com,direct"
```

`GOPRIVATE` tells the toolchain which module path patterns to skip both the
public proxy and the public checksum database for (falling back to
`direct`, i.e. fetching straight from the repository, typically
authenticated via existing Git credentials — SSH keys or tokens). `GOPROXY`
can additionally point at a private proxy first, with `,direct` as the
fallback for anything the private proxy doesn't have.

## `replace` for local development

While actively developing a dependency alongside the project that consumes
it, `replace` lets you swap the fetched version for a local, uncommitted
copy without touching any `require` line:

```
replace example.com/mathutil v1.0.0 => ../local-mathutil
```

Builds of this module now read `mathutil`'s source straight from
`../local-mathutil` on disk — no version fetch, no checksum check, since
there's no immutable published artifact involved. This is strictly local:
nobody who imports *your* module inherits this redirect, since `replace`
directives are ignored when your module is consumed as a dependency by
someone else's `go.mod`. It's meant for the "I'm debugging both repos at
once" workflow, not for shipping a permanent fork.

## Common mistakes

- **Assuming the two `go.sum` lines per module check against each other.**
  They don't — one is a full-source-tree hash, the other a `go.mod`-only
  hash, computed independently and each verified only against its own
  future re-fetch (see above).
- **Editing `go.mod` by hand and forgetting `go mod tidy`.** Hand-editing a
  version number doesn't update `go.sum`; the next build will fail its
  checksum check until `go mod tidy` (or `go mod download`) resyncs both
  files.
- **Expecting `go get -u` to cross a MAJOR version boundary.** It won't —
  MVS and `go get -u` only ever move within the same encoded major-version
  import path (`example.com/mathutil` vs `example.com/mathutil/v2` are, to
  the tool, unrelated modules); a v1-to-v2 upgrade requires manually
  changing the import path itself, not just the version number.
- **Committing a `replace ... => ../local-path` directive.** Since
  `replace` is ignored by downstream consumers but *not* ignored by your
  own CI, a local-path `replace` left in committed `go.mod` breaks anyone
  else's checkout (including CI) the moment that relative path doesn't
  exist on their machine.


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

Do these in a scratch directory (`mkdir /tmp/modlab && cd /tmp/modlab`).

### 1. Import without requiring

`go mod init modlab`, then write a `main.go` that imports
`github.com/google/uuid` and run `go run .`.

<details>
<summary>What happens</summary>

`no required module provides package github.com/google/uuid; to add it: go get
github.com/google/uuid`. Since Go 1.16, builds never edit `go.mod` on their own.
`go get` (or `go mod tidy`) is the explicit step that changes your dependencies.

</details>

### 2. Tamper with `go.sum`

After it builds, change one character of a hash in `go.sum`, clear the module
cache entry (`go clean -modcache`) and build again.

<details>
<summary>What happens</summary>

The build stops with **`checksum mismatch`** and a `SECURITY ERROR` banner.
`go.sum` pins the exact bytes of every dependency, so a changed upstream
tag or a compromised proxy can't slip different code in under the same version.

</details>

### 3. Point `replace` at nothing

Add `replace github.com/google/uuid => ../uuid` to `go.mod` without creating
that directory.

<details>
<summary>What happens</summary>

The build fails because the replacement directory doesn't exist. `replace` swaps
the source wholesale. It's great for local development, and it's why a
committed `replace` pointing at someone's laptop path breaks everyone else.

</details>
