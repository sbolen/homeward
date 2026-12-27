import type { StateResponse } from "./types";

export type ToastTone = "success" | "error" | "info";

export type RunAction = (key: string, fn: () => Promise<StateResponse>) => Promise<boolean>;

export interface PageProps {
  state: StateResponse;
  busy: string | null;
  run: RunAction;
  openConnect: () => void;
  notify: (message: string, tone?: ToastTone) => void;
}
