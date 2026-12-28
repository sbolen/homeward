import { useState } from "react";
import {
  ArrowUpRight,
  Check,
  CircleAlert,
  Download,
  FolderOpen,
  HardDrive,
  Info,
  LockKeyhole,
  Minus,
  Plus,
  RefreshCw,
  ShieldCheck,
  Unplug,
} from "lucide-react";
import { api } from "../api";
import { Pill, Spinner } from "../components/ui";
import { formatBytes, formatDate } from "../format";
import type { PageProps } from "../props";

export function Settings({ state, busy, run, openConnect, notify }: PageProps) {
  const { connection, settings, catalog, download } = state;
  const [confirmDisconnect, setConfirmDisconnect] = useState(false);
  const jobActive = download.status === "downloading" || download.status === "paused";
  const scanActive = catalog.scanning;
  const lockedForConnectionChange = jobActive || scanActive;

  const changeConcurrency = async (next: number) => {
    if (next < 1 || next > 8 || next === settings.concurrency) return;
    const ok = await run("concurrency", () => api.setConcurrency(next));
    if (ok) notify(`Concurrency set to ${next}.`, "success");
  };

  const disconnect = async () => {
    const ok = await run("disconnect", api.disconnect);
    if (ok) {
      setConfirmDisconnect(false);
      notify("Disconnected. The saved Amazon session was removed from this server.", "success");
    }
  };

  return (
    <div className="page">
      <header className="page-head">
        <div>
          <span className="eyebrow">Settings</span>
          <h1 className="display-title">Make it yours.</h1>
          <p className="page-sub">A few quiet controls for the connection, the archive, and how hard Homeward works.</p>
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
                  {scanActive ? "A library scan is running. Wait for it to finish before changing the connection." : "A download is running. Stop it before changing the connection."}
                </p>
              )}

              {confirmDisconnect && (
                <div className="confirm-panel" role="alertdialog" aria-labelledby="disconnect-title">
                  <div>
                    <strong id="disconnect-title">Disconnect this Amazon account?</strong>
                    <p>The saved session will be removed from this server. Your archive files and catalog stay put, so reconnecting the same account picks up where it left off.</p>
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

        <section className="card settings-card">
          <div className="settings-head">
            <span className="settings-icon settings-icon--gold">
              <HardDrive size={19} aria-hidden="true" />
            </span>
            <div>
              <h2 className="card-title">Download behavior</h2>
              <p className="settings-desc">How many files Homeward fetches at the same time.</p>
            </div>
          </div>

          <div className="stepper-row">
            <div>
              <span className="field-label">Parallel downloads</span>
              <p className="settings-desc">Gentle is good. Raise this only if Amazon isn't throttling; lower it if you see slowdowns.</p>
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
            {jobActive ? "A download is running — this applies to the next run." : "Saved immediately and applied to the next run."}
          </p>
        </section>

        <section className="card settings-card">
          <div className="settings-head">
            <span className="settings-icon settings-icon--moss">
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
              <dd>Never overwritten — a numbered sibling is used instead</dd>
            </div>
            <div>
              <dt>Name collisions</dt>
              <dd>A short node id is added to both same-day duplicates</dd>
            </div>
          </dl>
          <div className="manifest-block">
            <div>
              <strong>Archive manifest</strong>
              <p>Versioned export of paths, checksums, verification levels, dates, and status. No credentials included.</p>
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

        <section className="card settings-card">
          <div className="settings-head">
            <span className="settings-icon settings-icon--sage">
              <ShieldCheck size={19} aria-hidden="true" />
            </span>
            <div>
              <h2 className="card-title">Verification & safety</h2>
              <p className="settings-desc">Always on. Each saved file records exactly how it was verified.</p>
            </div>
          </div>
          <ul className="check-list">
            <li>
              <span className="check-bullet">
                <Check size={13} aria-hidden="true" />
              </span>
              <div>
                <strong>Size always; MD5 when reported</strong>
                <p>Files stream to a hidden <code>.part</code> file and get their real name only after the byte count matches Amazon&rsquo;s metadata. When Amazon reports an MD5 digest it is checked too; files without one are recorded as size-only.</p>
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
                <strong>Read-only by design</strong>
                <p>Homeward only calls Amazon's list and download endpoints. It has no delete or upload code at all.</p>
              </div>
            </li>
          </ul>
        </section>

        <section className="card settings-card settings-card--wide about-card">
          <div className="about-brand">
            <span className="eyebrow">About</span>
            <h2 className="card-title">Homeward <span className="version-tag">v{state.version}</span></h2>
            <p className="settings-desc">A small, self-hosted way to bring an Amazon Photos library home. Unofficial and not affiliated with Amazon. Built to run in one container on a machine you own.</p>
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
