# Contributing to Yamabiko

You don't need permission. Pick something small. Finish it. Small things that are finished add up.

People and agents work here in the same way. [AGENTS.md](AGENTS.md) has the short version, with a recipe for each kind of change.

## Setup

You need Go 1.26, Node 24 and [golangci-lint](https://golangci-lint.run) 2.

```bash
make demo    # opens the app with the teahouse
make quick   # the tests of the engine, in some seconds
make check   # everything: lint, the engine, and the real app in real windows
make live    # the tests of the app, slowly, so that you can watch
```

[docs/architecture.md](docs/architecture.md) explains how the pieces fit, and [docs/brand.md](docs/brand.md) how Yamabiko looks and sounds.

## Where to start

- **A server that Yamabiko does not understand.** This is the most useful thing to find. Add what it does to [`examples/teahouse`](examples/teahouse/main.go), see a test fail, and fix it.
- **A schema that makes a bad form.** [`schema.ts`](app/src/renderer/schema.ts) only calculates, and [its test](app/src/renderer/schema.test.ts) is a list of schemas. No window is needed.
- **A client that does not work through `listen`.** Say which one, and attach the tape. The one who stands in the middle is in [`internal/listen`](internal/listen), and it is small.
- **A tape of a well known server**, so that people can write a client without an account.

For something large, open an issue first. It is cheaper to change a paragraph.

## Tests talk to something real

There are no mocks here. The tests of the engine start a server and talk to it. The tests of the app open the app. If a test needs a server that does something odd, teach it to the teahouse.

A test of the app calls `step("...")` with what comes next. In `make live`, that is the line on the screen.

## Commits and pull requests

- Write commits in English, in the [Conventional Commits](https://www.conventionalcommits.org) style: `fix(echo): answer a ping`.
- Keep each commit small and each pull request about one thing.
- Name branches after what they do: `feat/search-tapes`, `fix/empty-arguments`.
- If an agent wrote it, you still answer for it. Read it before you send it.
- Issues in Portuguese are welcome.
- **Read a tape before you attach it.** It has everything that was said.

By contributing, you agree that your work is licensed under [Apache 2.0](LICENSE).
