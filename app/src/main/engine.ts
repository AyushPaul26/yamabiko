import { type ChildProcess, spawn } from "node:child_process";
import { createInterface } from "node:readline";
import { read, write } from "../json";

interface Pending { resolve(value: unknown): void; reject(error: Error): void }

/** Talks to the Go process, one JSON object per line. It starts again if it stops. */
export class Engine {
  #child: ChildProcess | null = null;
  #next = 0;
  #pending = new Map<number, Pending>();
  #leaving = false;

  constructor(
    private readonly binary: string,
    private readonly env: NodeJS.ProcessEnv,
    private readonly variables: () => object,
    private readonly onEvent: (name: string, data: unknown) => void,
  ) {}

  call(method: string, params: object): { request: number; answer: Promise<unknown> } {
    const child = this.#start();
    const request = ++this.#next;
    const answer = new Promise((resolve, reject) => this.#pending.set(request, { resolve, reject }));
    child.stdin?.write(`${write({ id: request, method, params })}\n`);
    return { request, answer };
  }

  /** The engine stops the servers that it started when its input ends. */
  stop(): Promise<void> {
    this.#leaving = true;
    const child = this.#child;
    if (!child) return Promise.resolve();
    return new Promise((done) => {
      const late = setTimeout(() => child.kill("SIGKILL"), 8000);
      child.once("exit", () => { clearTimeout(late); done(); });
      child.stdin?.end();
    });
  }

  #start(): ChildProcess {
    if (this.#child) return this.#child;
    const child = spawn(this.binary, ["serve"], { env: this.env, stdio: ["pipe", "pipe", "inherit"] });
    this.#child = child;
    const end = (why: string) => {
      if (this.#child !== child) return;
      this.#child = null;
      for (const p of this.#pending.values()) p.reject(new Error(why));
      this.#pending.clear();
      if (!this.#leaving) this.onEvent("stopped", why);
    };
    child.on("error", (e) => end(`The engine did not start: ${e.message}`));
    child.on("exit", () => end("The engine stopped, and every connection with it. Connect again."));
    child.stdin?.on("error", () => {});
    if (child.stdout) {
      createInterface({ input: child.stdout }).on("line", (line) => {
        const said = read(line) as { id?: number; result?: unknown; error?: string; event?: string; data?: unknown };
        if (said.event) return this.onEvent(said.event, said.data);
        const p = this.#pending.get(said.id ?? 0);
        this.#pending.delete(said.id ?? 0);
        if (said.error) p?.reject(new Error(said.error));
        else p?.resolve(said.result);
      });
    }
    child.stdin?.write(`${JSON.stringify({ id: 0, method: "variables", params: this.variables() })}\n`);
    return child;
  }
}
