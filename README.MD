<p align="center">
  <a href="https://go-labs-site.vercel.app">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="./.github/assets/banner-dark.svg">
      <img src="./.github/assets/banner-light.svg" alt="go-labs — Read how Go works. Then run it." width="100%">
    </picture>
  </a>
</p>

<p align="center">
  <a href="https://go-labs-site.vercel.app"><img src="https://img.shields.io/badge/▶_open_the_course-go--labs--site.vercel.app-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Open the course"></a>
</p>

<p align="center">
  <a href="https://github.com/hikiuzrx/go-labs/actions/workflows/lessons.yml"><img src="https://github.com/hikiuzrx/go-labs/actions/workflows/lessons.yml/badge.svg" alt="every lesson compiles and runs"></a>
  <img src="https://img.shields.io/badge/lessons-31-5DC9E2" alt="31 lessons">
  <img src="https://img.shields.io/badge/flashcards-209-CE3262" alt="209 flashcards">
  <img src="https://img.shields.io/badge/break--it_challenges-90-F59E0B" alt="90 break-it challenges">
  <img src="https://img.shields.io/badge/go-1.24%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.24+">
  <a href="#-license"><img src="https://img.shields.io/badge/code-MIT-22c55e" alt="Code: MIT"></a>
  <a href="#-license"><img src="https://img.shields.io/badge/lessons-CC_BY--NC--SA_4.0-EF9421" alt="Lessons: CC BY-NC-SA 4.0"></a>
  <a href="#-use-go-labs-in-claude-code"><img src="https://img.shields.io/badge/Claude_Code-skill-D97757?logo=claude&logoColor=white" alt="Claude Code skill"></a>
</p>

<p align="center">
  <i>"Don't communicate by sharing memory; share memory by communicating."</i><br>
  <sub>Go Proverb</sub>
</p>

---

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./.github/assets/puzzle-dark.svg">
    <img src="./.github/assets/puzzle-light.svg" alt="What does this print? a := []int{1, 2, 3, 4}; b := a[:2]; b = append(b, 99); fmt.Println(a)" width="100%">
  </picture>
</p>

<details>
<summary><b>Reveal</b></summary>

<br>

**`[1 2 99 4]`**. `b` shares `a`'s backing array and still has spare capacity,
so `append` doesn't allocate. It writes straight over `a[2]`.

If that surprised you, this course is for you. It's
[lesson 06: arrays and slices](./01-basics/06-arrays-and-slices), where slice
headers, capacity growth and aliasing get taken apart properly.

</details>

---

**go-labs** is a hands-on course in **how Go actually works**: not just the
syntax, but the machinery underneath. How a slice header works, why maps panic on
concurrent writes, how the scheduler runs a million goroutines on a handful of
threads, what an interface value really is in memory.

It's a lab, not a tutorial. Every lesson is a program you run, then a deep-dive
you read, then something you **break on purpose**.

<!--
  Demo GIF: record the site (open a lesson → edit the code → Run → flip a
  flashcard), save it as .github/assets/demo.gif, then uncomment this block.

<p align="center">
  <a href="https://go-labs-site.vercel.app">
    <img src="./.github/assets/demo.gif" alt="Editing and running a lesson on go-labs-site" width="100%">
  </a>
</p>
-->

<p align="center">
  <a href="https://go-labs-site.vercel.app">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./.github/assets/features-dark.svg">
    <img src="./.github/assets/features-light.svg" alt="What's inside: deep-dives, run in the browser, break-it challenges, flashcards and streaks" width="100%">
  </picture>
  </a>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./.github/assets/path-dark.svg">
    <img src="./.github/assets/path-light.svg" alt="The path: Basics 11/11, Intermediate 14/14, Advanced 6/11, Projects coming next" width="100%">
  </picture>
</p>

<p align="center"><sub>Click a stage to see its lessons.</sub></p>

<details>
<summary><b>01 · Basics</b>: value vs. reference semantics, the root of most newcomer bugs</summary>

<br>

| # | Lesson | Highlights |
|---|---|---|
| 01 | [hello-world](./01-basics/01-hello-world) | packages, `main`, compiled not interpreted |
| 02 | [variables-and-types](./01-basics/02-variables-and-types) | zero values, sized ints, no implicit conversions |
| 03 | [control-flow](./01-basics/03-control-flow) | type switches, `goto` rules, what a `switch` compiles to (lookup/jump tables, binary search) |
| 04 | [loops](./01-basics/04-loops) | range semantics, Go 1.22 loop variables, **iterators** (`iter.Seq`), bounds-check elimination |
| 05 | [functions](./01-basics/05-functions) | register ABI, growable stacks, inlining budget, open-coded `defer` |
| 06 | [arrays-and-slices](./01-basics/06-arrays-and-slices) | headers, capacity growth, aliasing |
| 07 | [maps](./01-basics/07-maps) | + [HOW_MAPS_WORK.md](./01-basics/07-maps/HOW_MAPS_WORK.md): buckets, tophash, evacuation |
| 08 | [structs](./01-basics/08-structs) | value semantics, embedding, comparability |
| 09 | [pointers](./01-basics/09-pointers) | escape analysis, no pointer arithmetic |
| 10 | [packages-and-imports](./01-basics/10-packages-and-imports) | its own module: export rules, `init()` order |
| 11 | [methods](./01-basics/11-methods) | value vs. pointer receivers, method sets |

</details>

<details>
<summary><b>02 · Intermediate</b>: where Go starts looking like Go</summary>

<br>

| # | Lesson | Highlights |
|---|---|---|
| 01 | [interfaces](./02-intermediate/01-interfaces) | implicit satisfaction, `(type, data)` pairs, typed nil |
| 02 | [error-handling](./02-intermediate/02-error-handling) | errors as values, `%w`, `errors.Is` / `As` / `Join` |
| 03 | [goroutines](./02-intermediate/03-goroutines) | + [diagrams](./02-intermediate/03-goroutines/diagrams.md): the G-M-P scheduler |
| 04 | [channels](./02-intermediate/04-channels) | unbuffered rendezvous vs. bounded queue |
| 05 | [select-statement](./02-intermediate/05-select-statement) | timeouts, nil-channel trick, fan-in |
| 06 | [defer-panic-recover](./02-intermediate/06-defer-panic-recover) | LIFO, unwinding, recover at boundaries |
| 07 | [closures](./02-intermediate/07-closures) | closure memory layout, by-value vs. by-ref capture, when closures allocate |
| 08 | [generics](./02-intermediate/08-generics) | type parameters, constraints, `~` |
| 09 | [testing](./02-intermediate/09-testing) | table-driven tests, benchmarks, examples |
| 10 | [file-io](./02-intermediate/10-file-io) | `io.Reader` / `io.Writer` and everything built on them |
| 11 | [json-and-encoding](./02-intermediate/11-json-and-encoding) | struct tags, streaming, custom marshalers |
| 12 | [modules-and-dependency-management](./02-intermediate/12-modules-and-dependency-management) | `go.mod`, `go.sum`, MVS (theory only) |
| 13 | [go-toolchain](./02-intermediate/13-go-toolchain) | build, vet, generate, cross-compile |
| 14 | [net-http-basics](./02-intermediate/14-net-http-basics) | handlers, middleware, timeouts, graceful shutdown |

</details>

<details>
<summary><b>03 · Advanced</b>: the deepest under-the-hood write-ups 🛠️</summary>

<br>

| # | Lesson | Highlights |
|---|---|---|
| 01 | [context-package](./03-advanced/01-context-package) | cancellation trees, deadlines, values |
| 02 | [sync-primitives](./03-advanced/02-sync-primitives) | `Mutex`, `WaitGroup`, `Cond`, `Once`, `sync.Map` |
| 03 | [concurrency-patterns](./03-advanced/03-concurrency-patterns) | worker pools, pipelines, pub/sub, semaphores |
| 04 | [reflection](./03-advanced/04-reflection) | Pike's three laws, settability |
| 05 | [cgo](./03-advanced/05-cgo) | calling C from Go and back, `cgo.Handle` |
| 06 | [profiling-and-benchmarks](./03-advanced/06-profiling-and-benchmarks) | benchmarks vs. profiles, `pprof`, why measurements lie (theory only) |
| 07 | build-tags | 🔜 |
| 08 | embedding | 🔜 |
| 09 | custom-http-server | 🔜 |
| 10 | go-memory-model | 🔜 |
| 11 | escape-analysis-and-gc | 🔜 |

</details>

<details>
<summary><b>04 · Projects</b>: capstones 🔜</summary>

<br>

| # | Project | What it'll cover |
|---|---|---|
| 01 | cli-tool | `flag` parsing, JSON persistence, tests over the whole command surface |
| 02 | rest-api | routing, request-scoped `context`, structured errors, integration tests |
| 03 | concurrent-web-scraper | bounded job queue, graceful shutdown, `-race`-clean under load |
| 04 | generic-data-structures | type-parameterized stack, queue and tree |

</details>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./.github/assets/breakit-dark.svg">
    <img src="./.github/assets/breakit-light.svg" alt="Break it on purpose: 90 challenges, predict, change one line, run" width="100%">
  </picture>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./.github/assets/terminal-dark.svg">
    <img src="./.github/assets/terminal-light.svg" alt="Run it locally: clone, go run a lesson, run the lesson checker" width="100%">
  </picture>
</p>

## ⚡ Run it locally

```bash
git clone https://github.com/hikiuzrx/go-labs && cd go-labs
cd 01-basics/06-arrays-and-slices && go run main.go
```

Every lesson folder looks the same:

```
NN-lesson-name/
├── main.go      # the lesson: runnable, heavily commented
├── theory.md    # the deep-dive, ending in 🧨 Break it challenges
└── cards.md     # flashcards: each "## " heading is a question
```

Lessons that grow beyond one file get their own `go.mod`; run those with
`go run .`. To check every lesson the way CI does, run `./scripts/check-lessons.sh`.

Requires **Go 1.24+** and no third-party dependencies: the point is to build
intuition against the standard library first.

## <img src="./.github/assets/claude.svg" width="24" height="24" alt=""> Use go-labs in Claude Code

<p align="center">
  <a href="https://go-labs-site.vercel.app/skill">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./.github/assets/skill-dark.svg">
    <img src="./.github/assets/skill-light.svg" alt="Teach your AI how Go works: the go-labs skill for Claude Code" width="100%">
  </picture>
  </a>
</p>

go-labs also ships as a **[Claude Code](https://docs.claude.com/en/docs/claude-code/overview) skill**.
Whenever you write, review or optimize Go, Claude gets this course's verified
mechanics: runtime internals (slices, Swiss-table maps, interfaces, closures,
defer, stacks, escape analysis, GC, scheduler), concurrency patterns, a
measure-first performance workflow, package guidance (net/http, chi, gRPC, pgx,
sqlc, slog, cobra, errgroup…) and all 90 verified gotchas.

```bash
curl -fsSL https://go-labs-site.vercel.app/go-labs-skill.zip -o /tmp/go-labs-skill.zip \
  && mkdir -p ~/.claude/skills \
  && unzip -o /tmp/go-labs-skill.zip -d ~/.claude/skills
```

Or, from a clone of this repo, link it so it stays up to date:

```bash
ln -s "$PWD/skills/go-labs" ~/.claude/skills/go-labs
```

Restart Claude Code and it uses the skill automatically on Go work. The
source is in [`skills/go-labs`](./skills/go-labs); more at
[go-labs-site.vercel.app/skill](https://go-labs-site.vercel.app/skill).

## 🚀 Beyond this course

[`nextsteps.md`](./nextsteps.md) is the reading list for once the fundamentals stop
being the bottleneck: web frameworks, databases, gRPC, observability,
cloud-native tooling, and the books worth reading alongside.

## 🤝 Contributing

Found a mistake, or have an idea for a lesson or a challenge? Read
[CONTRIBUTING.md](./CONTRIBUTING.md) and open an issue or a pull request.
For website features, use the **Feedback** button on
[the site](https://go-labs-site.vercel.app) or start a
[discussion](https://github.com/hikiuzrx/go-labs/discussions).

## 📜 License

go-labs is dual-licensed:

| What | License | In short |
|---|---|---|
| **Code**: `*.go`, `*.c`, `*.h`, scripts | [MIT](./LICENSE) | Use it anywhere, including commercially. Keep the copyright notice. |
| **Lessons**: `theory.md`, `cards.md`, docs, artwork | [CC BY-NC-SA 4.0](./LICENSE-CONTENT) | Share and adapt it with credit, non-commercially, under the same license. |

© 2026 Gueracha Ramzi Wassim. Contributions are accepted under the [CLA](./CLA.md).

## Credits

The go-labs gopher is adapted from the Go gopher, designed by
[Renée French](https://go.dev/blog/gopher) and licensed under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

<p align="center">
  <a href="https://go-labs-site.vercel.app">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./.github/assets/cta-dark.svg">
    <img src="./.github/assets/cta-light.svg" alt="Are you ready to become a gopher? Open the course" width="100%">
  </picture>
  </a>
</p>
