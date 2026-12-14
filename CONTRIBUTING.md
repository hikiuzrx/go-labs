# Contributing to go-labs

Thanks for wanting to make go-labs better! Typo fixes, clearer explanations,
new Break it challenges, flashcards and whole new lessons are all welcome.

## Before you start

- **Small fixes** (typos, wrong output, broken links): just open a pull request.
- **Anything bigger** (a new lesson, rewriting a section, a new challenge set):
  please [open an issue](https://github.com/hikiuzrx/go-labs/issues/new/choose)
  first, so we can agree on the scope before you spend time on it.
- **Ideas for the website** (go-labs-site.vercel.app): use the **Feedback**
  button on the site or start a thread in
  [Discussions](https://github.com/hikiuzrx/go-labs/discussions). The website's
  source isn't public.

## How lessons are organized

```
NN-stage/NN-lesson-name/
├── main.go      # runnable, heavily commented
├── theory.md    # the deep-dive, ending in a "🧨 Break it" section
└── cards.md     # flashcards: every "## " heading is a question, the text under it the answer
```

What a good lesson change looks like:

- **Every claim is checked.** If theory.md shows compiler output, an error
  message or a benchmark, it came from actually running it. Say which Go version
  and, for assembly, which `GOARCH`.
- **main.go demonstrates the theory.** Each theory section should have code
  you can run.
- **Break it challenges** follow the existing format: predict, change one line,
  run, with the answer inside a `<details>` block.

## Check your change

```bash
gofmt -l .                       # must print nothing
./scripts/check-lessons.sh       # vets, tests and runs every lesson
./scripts/check-lessons.sh 01-*  # or just one stage
```

CI runs the same checks on every pull request.

## The CLA

The first time you open a pull request, a bot will ask you to sign the
[Contributor License Agreement](./CLA.md) by posting a comment. You keep the
copyright to your work. The CLA gives the maintainer the right to keep using,
licensing and building on it. You only sign once.

## Licensing of your contribution

- Code (`*.go`, `*.c`, `*.h`, scripts) is released under the [MIT License](./LICENSE).
- Written content (lessons, flashcards, docs) is released under
  [CC BY-NC-SA 4.0](./LICENSE-CONTENT).

## Review

Pull requests are reviewed and merged by the maintainer, @hikiuzrx. Expect
questions and suggestions. It's part of keeping the lessons accurate.
