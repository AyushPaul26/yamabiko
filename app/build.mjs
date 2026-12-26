// Builds the engine, the example and the app. They do not depend on each other, so they run together.
import { execFile } from "node:child_process";
import { readFile, rm } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import { promisify } from "node:util";
import tailwind from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { build as bundle } from "esbuild";
import { build } from "vite";

const root = fileURLToPath(new URL("..", import.meta.url));
const exe = process.platform === "win32" ? ".exe" : "";
const { version } = JSON.parse(await readFile(new URL("package.json", import.meta.url), "utf8"));
const flags = `-ldflags=-s -w -X github.com/Joaopedroaquino/yamabiko/internal/cli.released=${version}`;
const go = (name, from) => promisify(execFile)("go", ["build", "-trimpath", flags, "-o", `bin/${name}${exe}`, from], { cwd: root });
await rm(new URL("dist", import.meta.url), { recursive: true, force: true });

// Monaco carries an old copy of DOMPurify. The one from npm goes in its place.
const purify = {
  name: "purify", enforce: "pre",
  resolveId(source) { return source.endsWith("dompurify/dompurify.js") ? this.resolve("dompurify", fileURLToPath(new URL("package.json", import.meta.url))) : null; },
};

await Promise.all([
  go("yamabiko", "./cmd/yamabiko"),
  go("teahouse", "./examples/teahouse"),
  bundle({
    entryPoints: { main: "src/main/main.ts", preload: "src/main/preload.ts" },
    outdir: "dist", outExtension: { ".js": ".cjs" }, bundle: true, platform: "node", format: "cjs", external: ["electron"],
  }),
  build({
    root: "src/renderer", base: "./", logLevel: "warn", plugins: [purify, react(), tailwind()], worker: { format: "es" },
    build: { outDir: "../../dist/renderer", emptyOutDir: true, chunkSizeWarningLimit: 6000 },
  }),
]);
