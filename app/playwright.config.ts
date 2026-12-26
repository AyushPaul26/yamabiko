import { defineConfig } from "@playwright/test";

// LIVE is for a person to watch: one window at a time, slowly, with a line that says what happens.
const live = Boolean(process.env.LIVE);
export default defineConfig({
  testDir: "e2e", testMatch: process.env.SHOTS ? /(shots|film)\.ts$/ : "*.test.ts",
  timeout: live ? 90_000 : 30_000, expect: { timeout: live ? 12_000 : 6_000 }, use: { actionTimeout: 6_000 }, workers: live || process.env.SHOTS ? 1 : 4, fullyParallel: !live, reporter: "list",
});
