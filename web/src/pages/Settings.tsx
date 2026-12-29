import { useState } from "react";
import {
  ArrowUpRight,
  Check,
  CircleAlert,
  Coffee,
  Download,
  FolderOpen,
  HardDrive,
  Info,
  LockKeyhole,
  LogOut,
  Minus,
  Plus,
  RefreshCw,
  ShieldCheck,
  Unplug,
} from "lucide-react";
import { api } from "../api";
import { Pill, ProgressBar, Spinner } from "../components/ui";
import { formatBytes, formatDate, formatNumber, pluralize } from "../format";
import type { PageProps } from "../props";

export function Settings({ state, busy, run, openConnect, notify }: PageProps) {
  const { auth, connection, settings, catalog, download, verify } = state;
  const [confirmDisconnect, setConfirmDisconnect] = useState(false);
  const [signingOut, setSigningOut] = useState(false);
  const jobActive = download.status === "downloading" || download.status === "paused";
  const scanActive = catalog.scanning;
  const verifyRunning = verify.status === "running";
  const lockedForConnectionChange = jobActive || scanActive || verifyRunning;
  const verifyIssues = verify.missing + verify.wrongSize + verify.checksumMismatch;
  const verifyProgress = verify.total > 0 ? Math.min(100, (verify.checked / verify.total) * 100) : 100;
  const verifyBlocked = jobActive || scanActive || verifyRunning || !catalog.scanned || catalog.doneItems === 0;

  const repairArchive = async () => {
    const count = verifyIssues;
    const ok = await run("verify-repair", api.repairArchive);
    if (ok) {
      notify(`${count} ${count === 1 ? "file" : "files"} requeued. Start a download from Overview to fetch replacements.`, "success");
    }
  };

  const changeConcurrency = async (next: number) => {
    if (next < 1 || next > 8 || next === settings.concurrency) return;
    const ok = await run("concurrency", () => api.setConcurrency(next));
    if (ok) notify(`Parallel downloads set to ${next}.`, "success");
  };

  const disconnect = async () => {
    const ok = await run("disconnect", api.disconnect);
    if (ok) {
      setConfirmDisconnect(false);
      notify("Disconnected. The saved Amazon session was removed from this server.", "success");
    }
  };

  const signOut = async () => {
    setSigningOut(true);
    try {
      await api.logout();
      window.location.reload();
    } catch (err) {
      setSigningOut(false);
      notify(err instanceof Error ? err.message : "Sign out failed. Try again.", "error");
    }
  };

  return (
    <div className="page">
      <header className="page-head">
        <div>
          <span className="eyebrow">Settings</span>
          <h1 className="display-title">Connection and archive.</h1>
          <p className="page-sub">Control the Amazon connection, archive verification, download concurrency, and browser access.</p>
        </div>
      </header>

      <div className="settings-grid">
        <section className="card settings-card settings-card--wide">
          <div className="settings-head">
            <span className="settings-icon">
              <LockKeyhole size={19} aria-hidden="true" />
            </span>
            <div>
              <h2 className="card-title">Amazon connection</h2>
              <p className="settings-desc">The session lives only on this server. It is never sent back to the browser.</p>
            </div>
          </div>

          {connection.connected ? (
            <>
              <div className="connection-panel">
                <div className="connection-main">
                  <div className="connection-host-row">
                    <span className="status-dot status-dot--large is-on" aria-hidden="true" />
                    <span className="connection-host">{connection.host}</span>
                    <Pill tone="success">Connected</Pill>
                  </div>
                  <p className="connection-meta">
                    {connection.siteLabel} · connected {connection.connectedAt ? formatDate(connection.connectedAt, { withTime: true }) : "recently"}
                  </p>
                </div>
                <div className="connection-actions">
                  <button type="button" className="btn btn-outline btn-small" onClick={openConnect} disabled={lockedForConnectionChange || busy !== null}>
                    <RefreshCw size={14} aria-hidden="true" /> Reconnect
                  </button>
                  <button type="button" className="btn btn-danger-ghost btn-small" onClick={() => setConfirmDisconnect(true)} disabled={lockedForConnectionChange || busy !== null || confirmDisconnect}>
                    <Unplug size={14} aria-hidden="true" /> Disconnect
                  </button>
                </div>
              </div>

              {lockedForConnectionChange && (
                <p className="inline-note">
                  <Info size={14} aria-hidden="true" />
                  {verifyRunning
                    ? "Archive verification is running. Wait for it to finish before changing the connection."
                    : scanActive
                      ? "A library count is running. Wait for it to finish before changing the connection."
                      : "A download is running. Stop it before changing the connection."}
                </p>
              )}

              {confirmDisconnect && (
                <div className="confirm-panel" role="alertdialog" aria-labelledby="disconnect-title">
                  <div>
                    <strong id="disconnect-title">Disconnect this Amazon account?</strong>
                    <p>Homeward will delete the saved session from this server. Archive files and the catalog stay on disk, so reconnecting the same account resumes from where it stopped.</p>
                  </div>
                  <div className="confirm-actions">
                    <button type="button" className="btn btn-outline btn-small" onClick={() => setConfirmDisconnect(false)} disabled={busy === "disconnect"}>
                      Keep connected
                    </button>
                    <button type="button" className="btn btn-danger btn-small" onClick={disconnect} disabled={busy === "disconnect"}>
                      {busy === "disconnect" ? <Spinner /> : <Unplug size={14} aria-hidden="true" />} Disconnect
                    </button>
                  </div>
                </div>
              )}
            </>
          ) : (
            <div className="connection-panel connection-panel--empty">
              <div className="connection-main">
                <div className="connection-host-row">
                  <span className="status-dot status-dot--large" aria-hidden="true" />
                  <span className="connection-host connection-host--muted">No account connected</span>
                </div>
                <p className="connection-meta">Connect the Amazon account that owns the library to count and download it.</p>
              </div>
              <button type="button" className="btn btn-primary btn-small" onClick={openConnect}>
                Connect Amazon Photos <ArrowUpRight size={14} aria-hidden="true" />
              </button>
            </div>
          )}

          <div className="privacy-strip">
            <ShieldCheck size={15} aria-hidden="true" />
            <p>
              <strong>What Homeward can see:</strong> your Amazon session and library metadata. <strong>What it never does:</strong> store your password, upload, delete, or send data anywhere except Amazon.
            </p>
          </div>
        </section>

        {auth.mode !== "none" && (
          <section className="card settings-card settings-card--wide">
            <div className="settings-head">
              <span className="settings-icon settings-icon--lime">
                <ShieldCheck size={19} aria-hidden="true" />
              </span>
              <div>
                <h2 className="card-title">Browser access</h2>
                <p className="settings-desc">
                  {auth.mode === "proxy"
                    ? "Access is controlled by your trusted reverse proxy."
                    : "This server is protected by a password. Browser sessions expire automatically."}
                </p>
              </div>
            </div>
            <div className="connection-panel">
              <div className="connection-main">
                <div className="connection-host-row">
                  <span className="status-dot status-dot--large is-on" aria-hidden="true" />
                  <span className="connection-host">{auth.mode === "proxy" ? "Reverse proxy sign-in" : "Password protected"}</span>
                  <Pill tone="success">Signed in</Pill>
                </div>
                <p className="connection-meta">
                  {auth.mode === "proxy"
                    ? "Homeward accepts the identity header only from configured proxy addresses."
                    : "Session cookies are HttpOnly and SameSite=Lax. Signing out clears this browser session."}
                </p>
              </div>
              {auth.mode === "password" && (
                <div className="connection-actions">
                  <button type="button" className="btn btn-outline btn-small" onClick={signOut} disabled={signingOut}>
                    {signingOut ? <Spinner /> : <LogOut size={14} aria-hidden="true" />} {signingOut ? "Signing out…" : "Sign out"}
                  </button>
                </div>
              )}
            </div>
          </section>
        )}

        <section className="card settings-card settings-card--destination">
          <div className="settings-head">
            <span className="settings-icon settings-icon--lime">
              <FolderOpen size={19} aria-hidden="true" />
            </span>
            <div>
              <h2 className="card-title">Archive destination</h2>
              <p className="settings-desc">Where the originals are filed on this server.</p>
            </div>
          </div>
          <div className="path-box" title={settings.destination}>
            {settings.destination}
          </div>
          <dl className="fact-list">
            <div>
              <dt>Layout</dt>
              <dd>{settings.layoutDescription}</dd>
            </div>
            <div>
              <dt>Free space</dt>
              <dd>{catalog.availableBytes != null ? formatBytes(catalog.availableBytes) : "Not available"}</dd>
            </div>
            <div>
              <dt>Existing files</dt>
              <dd>Never overwritten; a numbered sibling is used instead</dd>
            </div>
            <div>
              <dt>Name collisions</dt>
              <dd>A short node id is added to both same-day duplicates</dd>
            </div>
            <div>
              <dt>Amazon metadata</dt>
              <dd>
                {catalog.albums.length === 0 && catalog.folders === 0
                  ? "No albums or folders reported"
                  : `${pluralize(catalog.albums.length, "album")} · ${pluralize(catalog.folders, "folder")}`}
              </dd>
            </div>
          </dl>
          <div className="manifest-block">
            <div>
              <strong>Archive manifest</strong>
              <p>Versioned export of paths, checksums, verification levels, albums, folders, descriptions, favorites, dates, and status. No credentials included.</p>
            </div>
            {catalog.scanned ? (
              <div className="manifest-actions">
                <a className="btn btn-outline btn-small" href="/api/manifest?format=json" download>
                  <Download size={14} aria-hidden="true" /> JSON
                </a>
                <a className="btn btn-outline btn-small" href="/api/manifest?format=csv" download>
                  <Download size={14} aria-hidden="true" /> CSV
                </a>
              </div>
            ) : (
              <span className="manifest-unavailable">Count the library first</span>
            )}
          </div>
          <p className="inline-note">
            <Info size={14} aria-hidden="true" />
            <span>
              Change the folder with <code>--photos</code> or <code>HOMEWARD_PHOTOS_DIR</code> when starting the server.
            </span>
          </p>
        </section>

        <div className="settings-stack">
          <section className="card settings-card">
            <div className="settings-head">
              <span className="settings-icon settings-icon--blue">
                <HardDrive size={19} aria-hidden="true" />
              </span>
              <div>
                <h2 className="card-title">Download behavior</h2>
                <p className="settings-desc">Number of files Homeward downloads at the same time.</p>
              </div>
            </div>

            <div className="stepper-row">
              <div>
                <span className="field-label">Parallel downloads</span>
                <p className="settings-desc">Lets 1 to 8 files download in parallel. Lower this if Amazon throttles requests; raise it if downloads stay reliable.</p>
              </div>
              <div className="stepper" role="group" aria-label="Parallel downloads">
                <button type="button" className="stepper-btn" aria-label="Decrease parallel downloads" onClick={() => changeConcurrency(settings.concurrency - 1)} disabled={settings.concurrency <= 1 || busy !== null}>
                  <Minus size={15} aria-hidden="true" />
                </button>
                <span className="stepper-value" aria-live="polite">
                  {busy === "concurrency" ? <Spinner /> : settings.concurrency}
                </span>
                <button type="button" className="stepper-btn" aria-label="Increase parallel downloads" onClick={() => changeConcurrency(settings.concurrency + 1)} disabled={settings.concurrency >= 8 || busy !== null}>
                  <Plus size={15} aria-hidden="true" />
                </button>
              </div>
            </div>
            <p className="inline-note">
              <Info size={14} aria-hidden="true" />
              {jobActive ? "A download is running. This change applies to the next run." : "Saved immediately and applied to the next run."}
            </p>
          </section>

          <section className="card settings-card">
            <div className="settings-head">
              <span className="settings-icon settings-icon--lime">
                <ShieldCheck size={19} aria-hidden="true" />
              </span>
              <div>
                <h2 className="card-title">Verification & safety</h2>
                <p className="settings-desc">Always on. Every saved file records which checks ran.</p>
              </div>
            </div>
            <ul className="check-list">
              <li>
                <span className="check-bullet">
                  <Check size={13} aria-hidden="true" />
                </span>
                <div>
                  <strong>Size always; MD5 when reported</strong>
                  <p>Files stream to a hidden <code>.part</code> file and get their final name only after the byte count matches Amazon&rsquo;s metadata. When Amazon reports an MD5 digest, Homeward checks it too; files without one are recorded as size-only.</p>
                </div>
              </li>
              <li>
                <span className="check-bullet">
                  <Check size={13} aria-hidden="true" />
                </span>
                <div>
                  <strong>Resumable transfers</strong>
                  <p>Interrupted downloads continue from their last byte when Amazon supports Range requests; otherwise they restart cleanly.</p>
                </div>
              </li>
              <li>
                <span className="check-bullet">
                  <Check size={13} aria-hidden="true" />
                </span>
                <div>
                  <strong>Read-only toward Amazon</strong>
                  <p>Homeward only calls Amazon's list and download endpoints. It contains no delete, move, rename, or upload code.</p>
                </div>
              </li>
            </ul>
          </section>
        </div>

        <section className="card settings-card settings-card--wide integrity-card">
          <div className="settings-head">
            <span className="settings-icon settings-icon--lime">
              <ShieldCheck size={19} aria-hidden="true" />
            </span>
            <div>
              <h2 className="card-title">Archive integrity</h2>
              <p className="settings-desc">Compares every saved file on disk with the catalog by size and, when Amazon reported one, MD5. It does not upload, delete, or overwrite files.</p>
            </div>
          </div>

          {verifyRunning && (
            <div className="integrity-running">
              <div className="integrity-running-head">
                <div>
                  <strong>Checking saved files…</strong>
                  <span>
                    {formatNumber(verify.checked)} of {formatNumber(verify.total)} checked
                  </span>
                </div>
                <button type="button" className="btn btn-quiet btn-small" onClick={() => run("verify-cancel", api.cancelVerify)} disabled={busy !== null}>
                  {busy === "verify-cancel" ? <Spinner /> : <CircleAlert size={14} aria-hidden="true" />} Cancel verification
                </button>
              </div>
              <ProgressBar value={verifyProgress} tone="navy" label="Archive verification progress" />
              <div className="integrity-live-counts">
                <span>
                  <i className="legend-dot legend-dot--healthy" /> {formatNumber(verify.healthy)} healthy
                </span>
                <span>
                  <i className="legend-dot legend-dot--size-only" /> {formatNumber(verify.sizeOnly)} size-only
                </span>
                <span className={verifyIssues > 0 ? "is-warn" : ""}>
                  <i className="legend-dot legend-dot--issue" /> {formatNumber(verifyIssues)} need repair
                </span>
              </div>
            </div>
          )}

          {(verify.status === "complete" || verify.status === "canceled") && (
            <>
              <div className="integrity-stats">
                <div className="integrity-stat integrity-stat--healthy">
                  <span>Healthy</span>
                  <strong>{formatNumber(verify.healthy)}</strong>
                  <small>size+md5 matched</small>
                </div>
                <div className="integrity-stat integrity-stat--size-only">
                  <span>Size only</span>
                  <strong>{formatNumber(verify.sizeOnly)}</strong>
                  <small>size-only, no digest</small>
                </div>
                <div className={`integrity-stat ${verify.missing > 0 ? "integrity-stat--issue" : ""}`}>
                  <span>Missing</span>
                  <strong>{formatNumber(verify.missing)}</strong>
                  <small>file not found</small>
                </div>
                <div className={`integrity-stat ${verify.wrongSize > 0 ? "integrity-stat--issue" : ""}`}>
                  <span>Wrong size</span>
                  <strong>{formatNumber(verify.wrongSize)}</strong>
                  <small>size differs</small>
                </div>
                <div className={`integrity-stat ${verify.checksumMismatch > 0 ? "integrity-stat--issue" : ""}`}>
                  <span>Checksum</span>
                  <strong>{formatNumber(verify.checksumMismatch)}</strong>
                  <small>MD5 mismatch</small>
                </div>
              </div>

              {verify.status === "canceled" && (
                <div className="callout callout--soft">
                  <Info size={17} aria-hidden="true" />
                  <p>Verification was canceled after {formatNumber(verify.checked)} of {formatNumber(verify.total)} files. Run it again for a complete result.</p>
                </div>
              )}

              {verify.status === "complete" && verifyIssues === 0 && (
                <div className="callout callout--soft">
                  <span className="callout-icon">
                    <Check size={15} aria-hidden="true" />
                  </span>
                  <p>
                    <strong>Every saved file is in place.</strong> {formatNumber(verify.healthy)} matched the catalog by size and MD5
                    {verify.sizeOnly > 0 ? `, and ${formatNumber(verify.sizeOnly)} matched by size only because Amazon reported no digest` : ""}.
                  </p>
                </div>
              )}

              {verify.status === "complete" && verifyIssues > 0 && (
                <>
                  <div className="callout callout--warn">
                    <CircleAlert size={17} aria-hidden="true" />
                    <p>
                      <strong>{formatNumber(verifyIssues)} {verifyIssues === 1 ? "file needs" : "files need"} repair.</strong> Requeue them and start a download. Healthy files are never touched.
                    </p>
                  </div>
                  <ul className="integrity-issues">
                    {verify.issues.slice(0, 6).map((issue) => (
                      <li key={`${issue.kind}-${issue.id}`}>
                        <span className={`issue-kind issue-kind--${issue.kind}`}>
                          {issue.kind === "missing" ? "Missing" : issue.kind === "wrong_size" ? "Wrong size" : "Checksum mismatch"}
                        </span>
                        <span className="issue-path" title={issue.localPath}>
                          {issue.localPath}
                        </span>
                      </li>
                    ))}
                    {verifyIssues > Math.min(6, verify.issues.length) && (
                      <li className="integrity-more">…and {formatNumber(verifyIssues - Math.min(6, verify.issues.length))} more affected files</li>
                    )}
                  </ul>
                  <p className="inline-note">
                    <Info size={14} aria-hidden="true" />
                    <span>Existing damaged files are kept. Replacements are saved under a numbered name such as <code>IMG (2).JPG</code>, and only the affected items are requeued.</span>
                  </p>
                </>
              )}
            </>
          )}

          {verify.status === "error" && (
            <div className="callout callout--error" role="alert">
              <CircleAlert size={17} aria-hidden="true" />
              <p>
                <strong>Verification stopped.</strong> {verify.error || "The archive could not be checked."}
              </p>
            </div>
          )}

          {verify.status === "idle" && (
            <p className="integrity-idle-copy">
              {!catalog.scanned
                ? "Count the library first, then verify the saved archive at any time."
                : catalog.doneItems === 0
                  ? "Verify becomes available once at least one file is saved."
                  : "Check that files on disk still match the catalog. This reads file sizes and, where Amazon reported an MD5, hashes each file. Large archives are verified in the background."}
            </p>
          )}

          <div className="integrity-actions">
            {verify.status === "complete" && verifyIssues > 0 && (
              <button type="button" className="btn btn-primary" onClick={repairArchive} disabled={busy !== null}>
                {busy === "verify-repair" ? <Spinner /> : <RefreshCw size={15} aria-hidden="true" />} Requeue {pluralize(verifyIssues, "file")} for download
              </button>
            )}
            {!verifyRunning && (
              <button
                type="button"
                className={`btn ${verify.status === "complete" && verifyIssues > 0 ? "btn-outline" : "btn-primary"}`}
                onClick={() => run("verify", api.startVerify)}
                disabled={busy !== null || verifyBlocked}
              >
                {busy === "verify" ? <Spinner /> : <ShieldCheck size={16} aria-hidden="true" />}
                {verify.status === "complete" || verify.status === "canceled" || verify.status === "error" ? "Verify archive again" : "Verify archive"}
              </button>
            )}
            {verify.status === "idle" && catalog.scanned && catalog.doneItems > 0 && (jobActive || scanActive) && (
              <span className="archive-hint">
                {jobActive ? "Pause or stop the download before verifying the archive." : "Wait for the library count to finish before verifying."}
              </span>
            )}
          </div>
        </section>

        <section className="card settings-card settings-card--wide about-card">
          <div className="about-brand">
            <span className="eyebrow">About</span>
            <h2 className="card-title">Homeward <span className="version-tag">v{state.version}</span></h2>
            <p className="settings-desc">Self-hosted app that copies an Amazon Photos library to folders you control. Unofficial and not affiliated with Amazon. Runs as one binary or one container on a machine you own.</p>
            <a className="btn btn-primary about-support" href="https://ko-fi.com/O8H12DAZOK" target="_blank" rel="noopener noreferrer">
              <Coffee size={15} aria-hidden="true" />
              Support me on Ko-fi
            </a>
          </div>
          <div className="about-points">
            <div className="about-point">
              <LockKeyhole size={16} aria-hidden="true" />
              <span>No telemetry</span>
            </div>
            <div className="about-point">
              <HardDrive size={16} aria-hidden="true" />
              <span>Local SQLite state</span>
            </div>
            <div className="about-point">
              <CircleAlert size={16} aria-hidden="true" />
              <span>Uses Amazon's private web endpoints, which can change</span>
            </div>
          </div>
        </section>
      </div>
    </div>
  );
}
