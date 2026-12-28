import { useEffect, useMemo, useRef, useState } from "react";
import {
  ArrowUpRight,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  CircleAlert,
  File,
  Film,
  Image as ImageIcon,
  LoaderCircle,
  RefreshCw,
  Search,
  X,
} from "lucide-react";
import { api } from "../api";
import { Pill } from "../components/ui";
import { formatBytes, formatDate, formatNumber, pluralize, shortPath } from "../format";
import type { PageProps } from "../props";
import type { Item, ItemsResponse } from "../types";

const PAGE_SIZE = 25;

export function Library({ state, openConnect }: PageProps) {
  const { connection, catalog, download } = state;
  const [query, setQuery] = useState("");
  const [debounced, setDebounced] = useState("");
  const [kind, setKind] = useState("all");
  const [status, setStatus] = useState("all");
  const [album, setAlbum] = useState("all");
  const [offset, setOffset] = useState(0);
  const [data, setData] = useState<ItemsResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [reloadKey, setReloadKey] = useState(0);
  const requestId = useRef(0);

  const canBrowse = connection.connected && catalog.scanned && !catalog.scanning;

  useEffect(() => {
    const timer = window.setTimeout(() => setDebounced(query.trim()), 260);
    return () => window.clearTimeout(timer);
  }, [query]);

  const activeIds = useMemo(() => new Set(download.active.map((file) => file.id)), [download.active]);

  useEffect(() => {
    if (!canBrowse) return;
    const id = ++requestId.current;
    setLoading(true);
    setError(null);
    api
      .items({ q: debounced, kind, status, album: album === "all" ? undefined : album, limit: PAGE_SIZE, offset })
      .then((res) => {
        if (requestId.current !== id) return;
        setData(res);
        setLoading(false);
      })
      .catch((err: unknown) => {
        if (requestId.current !== id) return;
        setError(err instanceof Error ? err.message : "Could not load the library.");
        setLoading(false);
      });
    return () => {
      // Invalidate the in-flight response when filters change.
      requestId.current++;
    };
  }, [canBrowse, debounced, kind, status, album, offset, reloadKey, catalog.doneItems, catalog.failedItems, catalog.scannedAt]);

  const resetFilters = () => {
    setQuery("");
    setDebounced("");
    setKind("all");
    setStatus("all");
    setAlbum("all");
    setOffset(0);
  };

  if (!connection.connected) {
    return (
      <div className="page">
        <header className="page-head">
          <div>
            <span className="eyebrow">Library</span>
            <h1 className="display-title">Every file, accounted for.</h1>
            <p className="page-sub">Once connected, the whole catalog lives here — searchable by name, kind, and download status.</p>
          </div>
        </header>
        <EmptyStage
          icon={<ImageIcon size={28} aria-hidden="true" />}
          title="Connect to meet the library."
          copy="Homeward needs a session from the account that owns the Amazon Photos library before it can count anything."
          action={
            <button type="button" className="btn btn-primary btn-lg" onClick={openConnect}>
              Connect Amazon Photos <ArrowUpRight size={17} aria-hidden="true" />
            </button>
          }
        />
      </div>
    );
  }

  if (!catalog.scanned || catalog.scanning) {
    return (
      <div className="page">
        <header className="page-head">
          <div>
            <span className="eyebrow">Library</span>
            <h1 className="display-title">{catalog.scanning ? "Counting every memory." : "The shelves are still empty."}</h1>
            <p className="page-sub">
              {catalog.scanning
                ? "Files will appear here as soon as the count finishes. Nothing is being downloaded yet."
                : "Count the Amazon Photos library first and every file will be listed here."}
            </p>
          </div>
        </header>
        <EmptyStage
          icon={catalog.scanning ? <LoaderCircle size={28} className="spin" aria-hidden="true" /> : <Search size={28} aria-hidden="true" />}
          title={catalog.scanning ? `${formatNumber(catalog.scan.found)} found so far` : "Nothing counted yet."}
          copy={
            catalog.scanning
              ? catalog.scan.note || "Walking the library by upload date."
              : "Counting is read-only and only needs to happen once before the first download."
          }
          action={
            catalog.scanning ? (
              <a className="btn btn-outline" href="#/overview">
                Watch the count <ArrowUpRight size={16} aria-hidden="true" />
              </a>
            ) : (
              <a className="btn btn-primary" href="#/overview">
                Go to overview <ArrowUpRight size={16} aria-hidden="true" />
              </a>
            )
          }
        />
      </div>
    );
  }

  const total = data?.total ?? 0;
  const startIndex = total === 0 ? 0 : offset + 1;
  const endIndex = Math.min(offset + PAGE_SIZE, total);
  const hasFilters = query.trim() !== "" || kind !== "all" || status !== "all" || album !== "all";
  const pageCount = Math.max(1, Math.ceil(total / PAGE_SIZE));
  const pageNumber = Math.floor(offset / PAGE_SIZE) + 1;

  return (
    <div className="page">
      <header className="page-head">
        <div>
          <span className="eyebrow">Library</span>
          <h1 className="display-title">Every file, accounted for.</h1>
          <p className="page-sub">
            {pluralize(catalog.total, "file")} in the current catalog — {formatNumber(catalog.photos)} photos, {formatNumber(catalog.videos)} videos, {formatBytes(catalog.totalBytes)} in total.
            {catalog.albums.length > 0 && ` ${pluralize(catalog.albums.length, "album")} and ${pluralize(catalog.folders, "folder")} preserved as metadata.`}
          </p>
        </div>
        <div className="head-actions">
          {catalog.albums.length > 0 && <Pill tone="info">{pluralize(catalog.albums.length, "album")}</Pill>}
          <Pill tone={catalog.complete ? "success" : "warn"} dot>
            {catalog.complete ? "Count matches Amazon" : "Count has notes"}
          </Pill>
        </div>
      </header>

      {catalog.total === 0 ? (
        <EmptyStage
          icon={<ImageIcon size={28} aria-hidden="true" />}
          title="This library is empty."
          copy="Amazon returned no photos or videos for this account. Check the marketplace, or reconnect with a session from the account that owns the library."
          action={
            <a className="btn btn-outline" href="#/overview">
              Back to overview <ArrowUpRight size={16} aria-hidden="true" />
            </a>
          }
        />
      ) : (
        <section className="card table-card">
          <div className="table-toolbar">
            <div className="search-box">
              <Search size={17} aria-hidden="true" />
              <input
                type="search"
                value={query}
                onChange={(event) => {
                  setQuery(event.target.value);
                  setOffset(0);
                }}
                placeholder="Search filenames…"
                aria-label="Search filenames"
              />
              {query && (
                <button
                  type="button"
                  className="search-clear"
                  aria-label="Clear search"
                  onClick={() => {
                    setQuery("");
                    setOffset(0);
                  }}
                >
                  <X size={14} aria-hidden="true" />
                </button>
              )}
            </div>

            <div className="segmented" role="group" aria-label="Filter by kind">
              {[
                { key: "all", label: "All" },
                { key: "photo", label: "Photos" },
                { key: "video", label: "Videos" },
              ].map((option) => (
                <button
                  key={option.key}
                  type="button"
                  className={kind === option.key ? "is-active" : ""}
                  aria-pressed={kind === option.key}
                  onClick={() => {
                    setKind(option.key);
                    setOffset(0);
                  }}
                >
                  {option.label}
                </button>
              ))}
            </div>

            <div className="select-wrap select-wrap--small">
              <select
                className="select select--small"
                value={status}
                aria-label="Filter by status"
                onChange={(event) => {
                  setStatus(event.target.value);
                  setOffset(0);
                }}
              >
                <option value="all">All statuses</option>
                <option value="pending">Queued</option>
                <option value="done">Saved</option>
                <option value="failed">Needs attention</option>
              </select>
              <ChevronDown size={15} aria-hidden="true" className="select-chevron" />
            </div>

            {catalog.albums.length > 0 && (
              <div className="select-wrap select-wrap--small select-wrap--album">
                <select
                  className="select select--small"
                  value={album}
                  aria-label="Filter by album"
                  onChange={(event) => {
                    setAlbum(event.target.value);
                    setOffset(0);
                  }}
                >
                  <option value="all">All albums</option>
                  {catalog.albums.map((item) => (
                    <option key={item.id} value={item.id}>
                      {item.name} ({item.knownItems})
                    </option>
                  ))}
                </select>
                <ChevronDown size={15} aria-hidden="true" className="select-chevron" />
              </div>
            )}
          </div>

          {error && (
            <div className="table-error" role="alert">
              <CircleAlert size={16} aria-hidden="true" />
              <span>{error}</span>
              <button type="button" className="text-link" onClick={() => setReloadKey((k) => k + 1)}>
                <RefreshCw size={13} aria-hidden="true" /> Try again
              </button>
            </div>
          )}

          <div className={`table-scroll ${loading && data ? "is-refreshing" : ""}`} tabIndex={0} role="region" aria-label="Library files table">
            <table className="library-table">
              <thead>
                <tr>
                  <th>File</th>
                  <th>Captured</th>
                  <th>Size</th>
                  <th>Status</th>
                  <th>Archive folder</th>
                </tr>
              </thead>
              <tbody>
                {!data && loading
                  ? Array.from({ length: 6 }).map((_, i) => (
                      <tr key={i} className="skeleton-row">
                        <td colSpan={5}>
                          <span className="skeleton-line" style={{ width: `${55 + ((i * 13) % 30)}%` }} />
                        </td>
                      </tr>
                    ))
                  : data?.items.map((item) => <LibraryRow key={item.id} item={item} active={activeIds.has(item.id)} />)}
                {data && data.items.length === 0 && !loading && (
                  <tr>
                    <td colSpan={5}>
                      <div className="table-empty">
                        <Search size={22} aria-hidden="true" />
                        <p>No files match these filters.</p>
                        {hasFilters && (
                          <button type="button" className="btn btn-outline btn-small" onClick={resetFilters}>
                            Clear filters
                          </button>
                        )}
                      </div>
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>

          <div className="table-footer">
            <span className="table-count">
              {total === 0 ? "No files" : `Showing ${formatNumber(startIndex)}–${formatNumber(endIndex)} of ${formatNumber(total)}`}
              {loading && data ? <LoaderCircle size={13} className="spin table-spin" aria-hidden="true" /> : null}
            </span>
            <div className="pager">
              <button type="button" className="btn btn-outline btn-small" onClick={() => setOffset(Math.max(0, offset - PAGE_SIZE))} disabled={offset === 0 || loading}>
                <ChevronLeft size={15} aria-hidden="true" /> Previous
              </button>
              <span className="pager-label">
                Page {pageNumber} of {pageCount}
              </span>
              <button
                type="button"
                className="btn btn-outline btn-small"
                onClick={() => setOffset(offset + PAGE_SIZE)}
                disabled={offset + PAGE_SIZE >= total || loading}
              >
                Next <ChevronRight size={15} aria-hidden="true" />
              </button>
            </div>
          </div>
        </section>
      )}
    </div>
  );
}

function LibraryRow({ item, active }: { item: Item; active: boolean }) {
  const { folder } = shortPath(item.localPath);
  const kind = item.mediaKind;
  const shownStatus = active ? "downloading" : item.status;
  const date = item.contentDate || item.createdDate;
  return (
    <tr>
      <td>
        <div className="file-cell">
          <span className={`file-thumb file-thumb--${kind}`} aria-hidden="true">
            {kind === "video" ? <Film size={18} /> : kind === "photo" ? <ImageIcon size={18} /> : <File size={18} />}
          </span>
          <div className="file-text">
            <span className="file-name" title={item.description ? `${item.name} — ${item.description}` : item.name}>
              {item.favorite && (
                <span className="favorite-mark" title="Favorite in Amazon Photos" aria-label="Favorite">
                  ★
                </span>
              )}
              {item.name}
            </span>
            {item.status === "failed" && item.error ? (
              <span className="file-sub file-sub--error" title={item.error}>
                {item.error}
              </span>
            ) : (
              <span className="file-sub">
                {kind === "video" ? "Video" : kind === "photo" ? "Photo" : "File"} · {item.contentType || "unknown type"}
              </span>
            )}
          </div>
        </div>
      </td>
      <td data-label="Captured">
        <span className="cell-muted">{date ? formatDate(date) : "Undated"}</span>
      </td>
      <td data-label="Size">
        <span className="cell-muted cell-mono">{formatBytes(item.size)}</span>
      </td>
      <td data-label="Status">
        <div className="status-cell">
          {shownStatus === "done" ? (
            <Pill tone="success">Saved</Pill>
          ) : shownStatus === "downloading" ? (
            <Pill tone="accent" dot>
              Downloading
            </Pill>
          ) : shownStatus === "failed" ? (
            <Pill tone="danger">Failed</Pill>
          ) : (
            <Pill tone="neutral">Queued</Pill>
          )}
          {shownStatus === "done" && item.verificationLevel && (
            <span className={`verify-tag ${item.verificationLevel === "size-only" ? "verify-tag--size" : ""}`}>
              {item.verificationLevel === "size+md5" ? "size + MD5" : "size only"}
            </span>
          )}
        </div>
      </td>
      <td data-label="Archive folder">
        <span className="folder-chip">{folder || "—"}</span>
      </td>
    </tr>
  );
}

function EmptyStage({ icon, title, copy, action }: { icon: React.ReactNode; title: string; copy: string; action: React.ReactNode }) {
  return (
    <section className="card empty-stage">
      <div className="empty-icon">{icon}</div>
      <h2 className="section-title">{title}</h2>
      <p className="section-copy">{copy}</p>
      <div className="empty-action">{action}</div>
    </section>
  );
}
