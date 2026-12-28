export type JobStatus = "idle" | "downloading" | "paused" | "complete" | "error" | "auth_required";

export interface SiteOption {
  key: string;
  label: string;
  host: string;
}

export interface ConnectionInfo {
  connected: boolean;
  site?: string;
  siteLabel?: string;
  host?: string;
  connectedAt?: string;
}

export interface SettingsInfo {
  concurrency: number;
  destination: string;
  layout: string;
  layoutDescription: string;
}

export interface ScanInfo {
  active: boolean;
  found: number;
  note: string;
  startedAt?: string;
  finishedAt?: string;
  error?: string;
}

export interface YearSummary {
  year: string;
  items: number;
  bytes: number;
  done: number;
}

export interface AlbumSummary {
  id: string;
  name: string;
  description?: string;
  createdDate?: string;
  modifiedDate?: string;
  knownItems: number;
  totalItems: number;
}

export interface CatalogState {
  scanned: boolean;
  scannedAt?: string;
  total: number;
  photos: number;
  videos: number;
  other: number;
  totalBytes: number;
  doneItems: number;
  doneBytes: number;
  md5VerifiedItems: number;
  sizeOnlyItems: number;
  pendingItems: number;
  failedItems: number;
  folders: number;
  byYear: YearSummary[];
  albums: AlbumSummary[];
  amazonTotal: number;
  warnings?: string[];
  complete: boolean;
  scanning: boolean;
  scan: ScanInfo;
  availableBytes: number | null;
}

export interface ActiveDownload {
  id: string;
  name: string;
  path: string;
  bytesDone: number;
  size: number;
}

export interface JobSnapshot {
  status: JobStatus;
  startedAt?: string;
  finishedAt?: string;
  error?: string;
  totalItems: number;
  doneItems: number;
  md5VerifiedItems: number;
  sizeOnlyItems: number;
  failedItems: number;
  pendingItems: number;
  totalBytes: number;
  doneBytes: number;
  bytesThisRun: number;
  speedBps: number;
  etaSeconds: number | null;
  active: ActiveDownload[];
}

export interface ActivityEvent {
  id: number;
  ts: string;
  level: "info" | "warn" | "error" | "success" | string;
  message: string;
}

export interface RunRecord {
  id: number;
  startedAt: string;
  finishedAt?: string;
  status: string;
  totalItems: number;
  doneItems: number;
  md5VerifiedItems: number;
  sizeOnlyItems: number;
  failedItems: number;
  bytes: number;
  error?: string;
}

export interface VerifyIssue {
  id: string;
  name: string;
  localPath: string;
  kind: "missing" | "wrong_size" | "checksum_mismatch" | string;
  sizeBytes: number;
  expectedBytes: number;
}

export interface VerifyState {
  status: "idle" | "running" | "complete" | "canceled" | "error" | string;
  startedAt?: string;
  finishedAt?: string;
  total: number;
  checked: number;
  healthy: number;
  sizeOnly: number;
  missing: number;
  wrongSize: number;
  checksumMismatch: number;
  issues: VerifyIssue[];
  issuesTruncated: boolean;
  error?: string;
}

export interface AuthInfo {
  mode: "none" | "password" | "proxy" | string;
  authenticated: boolean;
  setupRequired: boolean;
}

export interface StateResponse {
  version: string;
  auth: AuthInfo;
  connection: ConnectionInfo;
  settings: SettingsInfo;
  catalog: CatalogState;
  download: JobSnapshot;
  verify: VerifyState;
  events: ActivityEvent[];
  runs: RunRecord[];
  sites: SiteOption[];
}

export interface Item {
  id: string;
  name: string;
  contentType: string;
  mediaKind: "photo" | "video" | "other" | string;
  size: number;
  md5?: string;
  contentDate: string;
  createdDate: string;
  localPath: string;
  status: "pending" | "downloading" | "done" | "failed" | string;
  downloadedSize: number;
  verificationLevel?: "size+md5" | "size-only" | "";
  description?: string;
  favorite?: boolean;
  error?: string;
  attempts: number;
  inCatalog: boolean;
  completedAt?: string;
}

export interface ItemsResponse {
  items: Item[];
  total: number;
  limit: number;
  offset: number;
}

export type PageKey = "overview" | "library" | "activity" | "settings";
