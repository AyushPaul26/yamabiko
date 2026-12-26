# For whoever works on Yamabiko with an agent

Yamabiko connects to MCP servers and shows every word that goes both ways. What was said is a **tape**, and everything else reads one. **What you see is what crossed the wire.**

The engine is a Go program. The app is Electron and React, and asks the engine for everything. Read this page, then only the part that you are going to change. Each package says what it is for in its first lines.

## Commands

```bash
make quick   # the tests of the engine. Run it all the time
make check   # lint, the engine, the types, and the app in real windows. Run it before you finish
make fmt     # formats the Go code
make demo    # opens the app with the teahouse
make live    # the tests of the app, slowly, for a person to watch
make images  # draws docs/assets again, from the real app

go test ./internal/cli -run TestLook                       # one test of the engine
cd app && npm run build && npx playwright test -g secret   # one test of the app. It needs the build
```

## Where things are

| Place                                | What it does                                                 |
| ------------------------------------ | ------------------------------------------------------------ |
| `internal/tape`                      | What was said. It only calculates                            |
| `internal/wire`                      | Pipes and HTTP, with somebody listening below the library    |
| `internal/client`                    | A conversation with one server, and the login                |
| `internal/project`                   | Reads and writes files with `mcpServers`                     |
| `internal/listen`, `echo`, `check`   | The three things to do with a tape                           |
| `internal/engine`                    | What the app can ask. One JSON object per line               |
| `internal/cli`                       | Arguments, what people read, exit codes                      |
| `examples/teahouse`                  | The server that all the tests talk to                        |
| `app/src/main`                       | The window, the engine, the secrets. The only one with Node  |
| `app/src/renderer/state.ts`          | All that the page knows, and all that it can do              |
| `app/src/renderer/schema.ts`         | From a JSON Schema to a form. It only calculates             |
| `app/src/json.ts`                    | Reads and writes JSON, and keeps long integers exact         |
| `app/src/types.ts`                   | What the app and the engine say to each other                |
| `tools/brand`                        | Draws the logo and the icons                                 |

Only `wire` and `client` know the MCP library, and `golangci-lint` refuses it anywhere else. [docs/architecture.md](docs/architecture.md) says why it is like this.

## What must stay true

These are worth more than any feature. If a change needs to break one, stop and ask in an issue.

1. **An answer comes from the tape, and not from the library.** A field that the library does not know is still shown.
2. **`listen` does not change a byte of a message**, also of one that is wrong. If the disk is full, the two still talk.
3. **A tape has no secret of the connection.** Headers go in only from a list of harmless ones, and an address loses its query.
4. **A project belongs to the person.** The order, and the fields that Yamabiko does not know, stay as they were. `~/.claude.json` is never written.
5. **The page never gets the value of a secret**, and only asks for what is in `METHODS`, in `app/src/main/main.ts`.
6. **Nothing listens on a port unless the person asked**, with a login or with `listen`. Then it is only for this computer, and a page of another site is refused. Nothing is sent to anybody but the server.
7. **A form helps, and does not forbid.** What does not fit the schema is said, and can be sent.
8. **An old tape can always be read.** If the format has to change, `tape.Format` goes up and the old one still works.

## Recipes

**A server that breaks something.** Teach the teahouse to do the same, see a test fail, and then fix it. Do not add a mock.

**A schema that makes a bad form.** Add it to `app/src/renderer/schema.test.ts`, and change `schema.ts`. `Form.tsx` only draws.

**Something new that the app can ask.** A method in `internal/engine`, its types in `app/src/types.ts`, its name in `METHODS`, and an action in `state.ts`.

**A new option of the command.** In `internal/cli/cli.go`: the field, the flag and the line of `usage`.

**A new version of MCP.** Update the library, and run `make quick`. Then look at `introduce` in `internal/echo`: it is the only place that speaks the protocol without the library.

**Something about the look.** Colours are only in `styles.css`, for light and dark. Run `make images` and look at both.

## How the code is

- Plain Go: small functions, errors with context, no frameworks. A new dependency needs a very good reason.
- Plain React: the state is in `state.ts`, and a component draws it.
- Comments say why, in short sentences. They do not repeat the code.
- A test says in its name what must be true, and talks to something real. A test of the app says each step with `step("...")`.
- What people read follows [docs/brand.md](docs/brand.md): short, true, no exclamation marks. An error says what the server said.

## When you finish

- `make check` passes, and you ran it. If you could not, say so.
- One thing per pull request, and small commits in English, as in `feat(check): ignore a path`.
- No co-author lines and no "generated by" lines for tools. The person who sends the change answers for it.
- Never put a real tape in the repository. It has everything that was said.
