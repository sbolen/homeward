import type { AuthInfo, ItemsResponse, StateResponse } from "./types";

export class ApiError extends Error {
  status: number;

  constructor(message: string, status: number) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let response: Response;
  try {
    response = await fetch(path, {
      ...init,
      headers: {
        Accept: "application/json",
        ...(init?.body ? { "Content-Type": "application/json" } : {}),
        ...(init?.headers ?? {}),
      },
    });
  } catch {
    throw new ApiError("Cannot reach the Homeward server. Check that it is still running.", 0);
  }
  let payload: unknown = null;
  try {
    payload = await response.json();
  } catch {
    // handled below
  }
  if (!response.ok) {
    const message =
      payload && typeof payload === "object" && "error" in payload && typeof (payload as { error: unknown }).error === "string"
        ? (payload as { error: string }).error
        : `Request failed with status ${response.status}.`;
    throw new ApiError(message, response.status);
  }
  return payload as T;
}

function post<T>(path: string, body: unknown = {}): Promise<T> {
  return request<T>(path, { method: "POST", body: JSON.stringify(body) });
}

export interface ItemsQuery {
  q?: string;
  kind?: string;
  status?: string;
  album?: string;
  limit?: number;
  offset?: number;
}

export const api = {
  state: () => request<StateResponse>("/api/state"),
  logout: () => post<AuthInfo>("/api/auth/logout"),
  connect: (site: string, cookies: string) => post<StateResponse>("/api/connection", { site, cookies }),
  disconnect: () => request<StateResponse>("/api/connection", { method: "DELETE" }),
  scan: () => post<StateResponse>("/api/scan"),
  cancelScan: () => post<StateResponse>("/api/scan/cancel"),
  startDownload: () => post<StateResponse>("/api/download/start"),
  pauseDownload: () => post<StateResponse>("/api/download/pause"),
  resumeDownload: () => post<StateResponse>("/api/download/resume"),
  stopDownload: () => post<StateResponse>("/api/download/stop"),
  startVerify: () => post<StateResponse>("/api/verify"),
  cancelVerify: () => post<StateResponse>("/api/verify/cancel"),
  repairArchive: () => post<StateResponse>("/api/verify/repair"),
  setConcurrency: (concurrency: number) => post<StateResponse>("/api/settings", { concurrency }),
  items: (query: ItemsQuery) => {
    const params = new URLSearchParams();
    if (query.q) params.set("q", query.q);
    if (query.kind && query.kind !== "all") params.set("kind", query.kind);
    if (query.status && query.status !== "all") params.set("status", query.status);
    if (query.album && query.album !== "all") params.set("album", query.album);
    if (query.limit != null) params.set("limit", String(query.limit));
    if (query.offset != null) params.set("offset", String(query.offset));
    const qs = params.toString();
    return request<ItemsResponse>(`/api/items${qs ? `?${qs}` : ""}`);
  },
};
