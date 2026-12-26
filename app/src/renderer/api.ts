import type { Bridge, Methods } from "../types";

declare global {
  interface Window { yamabiko: Bridge }
}

export const bridge = window.yamabiko;
export const ask = <M extends keyof Methods>(method: M, params: Methods[M][0]): Promise<Methods[M][1]> => bridge.call(method, params).answer;
export const say = (error: unknown) => (error instanceof Error ? error.message : String(error));
