# Security

## Reporting a problem

Please use **Security > Report a vulnerability** on GitHub instead of opening a public issue.

## Yamabiko runs what you tell it to run

A server in a project is a command, and to connect to it is to run it, as you. **Read a project that came from somebody else before you connect.** To open it runs nothing. `${NAME}` is also filled from your environment, so an address like `https://example.com/${NAME}` sends that value there.

## What Yamabiko does to stay safe

- **It opens no port, unless you ask.** The app and the engine talk over a pipe. A login with OAuth listens on `127.0.0.1:47822` while it waits for the browser. `listen` for a server with an address uses `127.0.0.1:47823`, or one of the next ones, until you stop it. Neither can be reached from another computer.
- **Nothing leaves your computer**, except what you send to a server. No account, no telemetry, no look for updates.
- **A server cannot run code in the window.** What it answers is shown as text or as an image. The page has no access to Node or to the network, and a link only opens in your browser if it is `http` or `https`.
- **The page never gets a secret back.** The values of `${NAME}` are encrypted with a key from the keychain of the system. When there is none, Yamabiko refuses to keep them. The page only sees the names.
- **A server of a project does not get your whole environment** in the app. It gets what every program needs, such as `PATH`, and what the project gives it. With the command, it runs as any other command of your shell.
- **The app that you download runs only its own code.** Another program cannot use it as Node, attach a debugger to its main process, or give it other files.
- **A header is only for its server.** If the server sends the request to another one, the headers that you gave do not go along.
- **Logins are forgotten** when the connection ends.
- **`~/.claude.json` is only read.** Other projects are written when you change a server, and what Yamabiko does not know in them stays as it was.

## When it listens to a server with an address

Yamabiko adds the headers that you gave it, and logs in as you when the server asks. **So whoever reaches its address on this computer can use the server as you.** That is every program that you run, and every user of the computer. A web page cannot: a request from another site is refused. Stop listening when you are done.

## What is in a tape

A tape is written so that only you can read it. Before you share one, know what it has:

- **Every message, complete.** Arguments, answers, and the log of the server. If there is a password in them, it is in the tape.
- **The command that started a local server**, without its arguments and its environment.
- **Not the secrets of HTTP.** Only headers that are known to be harmless are written, so `Authorization` and cookies are left out. An address loses its query, but keeps its path: a key that is a part of the path is in the tape.

`yamabiko listen` keeps its tapes in `~/.yamabiko/tapes`, and never deletes them. That is for you to do.
