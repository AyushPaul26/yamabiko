# How Yamabiko is built

There is one idea: write down what a client and a server say, exactly, and in order. That is a tape. The console shows one. `echo` answers from one. `check` compares with one. None of them knows where it came from.

```
  app/renderer ──▶ app/main ──▶ engine ──┐
     (React)      (Electron)     (Go)    ├──▶ client ──▶ wire ──▶ a server
                                  cli ───┤                 │
                                         │                 ▼
                                         └──▶ echo, check ◀── tape ◀── listen
```

The linter checks the part in Go, in [`.golangci.yml`](../.golangci.yml).

## A tape

A text file. The first line says what it is, and then there is one object per line:

```json
{"yamabiko":1,"name":"weather","at":"2026-12-26T12:00:00Z"}
{"n":1,"at":"…","from":"client","msg":{"jsonrpc":"2.0","id":1,"method":"tools/list"}}
{"n":2,"at":"…","from":"server","msg":{"jsonrpc":"2.0","id":1,"result":{"tools":[]}},"answers":1,"ms":3.2}
{"n":3,"at":"…","from":"stderr","text":"weather: ready"}
```

| Field     | What it is                                                                       |
| --------- | -------------------------------------------------------------------------------- |
| `from`    | `client`, `server`, `stderr` for a log, or `note` for Yamabiko itself            |
| `msg`     | The message, with every field that it had                                        |
| `text`    | What is not a message, as a line of a log, or a `print` where it should not be   |
| `http`    | The method, the address, the status and the harmless headers                     |
| `answers` | The `n` of the question                                                          |
| `ms`      | How long the answer took                                                         |

By hand, only `from` and `msg` are needed. The rest is found when it is read.

## What happens in a call

1. The page asks the main process, which checks that the method is one that it knows, and writes a line to the engine.
2. The engine finds the session, and gives the request to `client`, which gives it to the MCP library.
3. The library writes to the server. `wire` is below it, and records the bytes.
4. The server answers. `wire` records that too, before the library reads it.
5. The library says that there is an answer, or that it does not like it. `client` takes the answer from the tape, and adds the doubt of the library, if there is one.
6. Each entry of the tape goes to the page as it is written, so the console does not wait for the answer.

## Why it is like this

**Why Go, when MCP has more libraries for TypeScript.** The official library for Go speaks the same versions, both transports and OAuth, so nothing was lost. In exchange, the engine is one file with nothing to install. It goes before a server in the configuration of a client, and it runs in CI. The interface is where the web is better, so it is Electron.

**Why listen below the library.** A library reads what it understands and drops the rest. The rest is where the bug is.

**Why the engine speaks over a pipe.** A port on the computer is open to every program and every page in the browser. A pipe has two ends.

**Why `listen` logs in for the client.** With an address, the client talks to `127.0.0.1` and the server is somewhere else. A login belongs to one address, so a client refuses the login of the other. Yamabiko does it instead, and the client never knows that there was one. A client that brings its own login keeps it.

**Why `listen` changes three things around a message.** The name of the host, or the server would refuse it. The compression, which it does not ask for, so that the tape can be read. And a redirect to the same server, which would take the client away. The messages stay as they are.

**Why files, and not a database.** A tape in a file goes in a repository, in an issue, or through `grep`. A project is a file because other programs already have it. There was nothing left for a database to do.

**Why a test is a recording.** People do not write tests for a server that they are still changing. They call it and look. `check` keeps what they saw.

**Why `check` skips some questions.** When a person answered in the middle of a call, Yamabiko does not answer for them.

**Why the teahouse.** Every test needs a server, and a mock only does what its author thought of. The teahouse is real, small, and goes wrong on purpose. It is also the demo and the pictures of the README.

**Why no roots, sampling or logging.** The protocol is leaving them behind. A server that asks for them hears that Yamabiko does not have them.

## What is known to be hard

- **A login while a client waits.** A person needs more time than most clients give. The client gives up, the login goes on, and the next try works.
- **Many clients at one address** go to the same tape, one after the other. The answers find their questions, but nothing says which client asked.
- **Answers that change every time.** A time or an id makes `check` say "different". `--ignore` and `--shape` help, and somebody has to choose them.
- **Numbers in JavaScript.** Integers of any size stay exact in the app. A decimal with more than 17 digits is shown shorter, and `1.0` is shown as `1`. The tape has them as they were.
- **A tape is in memory while it is open.** One with hundreds of megabytes will be slow.
- **Servers that remember.** `check` asks in the same order, but the server may not start from the same place.
