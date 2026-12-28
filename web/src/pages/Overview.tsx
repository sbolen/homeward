import {
  ArrowRight,
  ArrowUpRight,
  Calendar,
  Check,
  CircleAlert,
  Download,
  Film,
  HardDrive,
  Image,
  KeyRound,
  LockKeyhole,
  Pause,
  Play,
  RefreshCw,
  RotateCcw,
  Search,
  Server,
  ShieldCheck,
  Square,
} from "lucide-react";
import type { ReactNode } from "react";
import { api } from "../api";
import { PhotoStack } from "../components/PhotoStack";
import { Pill, ProgressBar, ProgressRing, Spinner } from "../components/ui";
import {
  formatBytes,
  formatDuration,
  formatNumber,
  formatSpeed,
  percent,
  pluralize,
  prettyDate,
  relativeTime,
} from "../format";
import type { PageProps } from "../props";
import type { StateResponse } from "../types";

export function Overview({ state, busy, run, openConnect, notify }: PageProps) {
  const { connection, catalog, download } = state;
  if (!connection.connected) {
    return <Welcome onConnect={openConnect} />;
  }

  const jobActive = download.status === "downloading" || download.status === "paused";
  const jobFinished = download.status === "complete" || download.status === "error" || download.status === "auth_required";

  if (!catalog.scanned && !catalog.scanning && !jobActive) {
    return <ScanStage state={state} busy={busy} run={run} openConnect={openConnect} notify={notify} />;
  }

  if (catalog.scanning) {
    return <ScanStage state={state} busy={busy} run={run} openConnect={openConnect} notify={notify} />;
  }

  const savedItems = jobFinished ? download.doneItems : catalog.doneItems;
  const savedBytes = jobFinished ? download.doneBytes : catalog.doneBytes;

  const title = activeTitle(state);
  const subtitle = activeSubtitle(state);
  const years = catalog.byYear.filter((y) => y.year !== "Unknown");
  const range = years.length > 0 ? `${years[years.length - 1].year} – ${years[0].year}` : "—";

  return (
    <div className="page">
      <header className="page-head">
        <div>
          <span className="eyebrow">Overview</span>
          <h1 className="display-title">{title}</h1>
          <p className="page-sub">{subtitle}</p>
        </div>
        <span className="page-date">{prettyDate(new Date().toISOString())}</span>
      </header>

      {catalog.warnings && catalog.warnings.length > 0 && (!catalog.complete || jobActive) && (
        <div className="callout callout--warn callout--wide" role="status">
          <CircleAlert size={18} aria-hidden="true" />
          <div>
            <strong>The count needs a second look.</strong>
            <ul className="warning-list">
              {catalog.warnings.map((w, i) => (
                <li key={i}>{w}</li>
              ))}
            </ul>
          </div>
          {!jobActive && (
            <button type="button" className="btn btn-small btn-outline" onClick={() => run("scan", api.scan)} disabled={busy !== null}>
              {busy === "scan" ? <Spinner /> : <RefreshCw size={14} aria-hidden="true" />} Count again
            </button>
          )}
        </div>
      )}

      <div className="stat-strip">
        <StatCard icon={<Image size={19} />} tone="accent" label="Photos" value={formatNumber(catalog.photos)} note="Originals, untouched" />
        <StatCard icon={<Film size={19} />} tone="blue" label="Videos" value={formatNumber(catalog.videos)} note="Included in full" />
        <StatCard
          icon={<HardDrive size={19} />}
          tone="lime"
          label="Library size"
          value={formatBytes(catalog.totalBytes)}
          note={savedBytes >= catalog.totalBytes && catalog.totalBytes > 0 ? "Fully on this server" : `${formatBytes(savedBytes)} saved so far`}
        />
        <StatCard icon={<Calendar size={19} />} tone="gray" label="Years" value={years.length > 0 ? String(years.length) : "—"} note={range} />
      </div>

      <div className="overview-grid">
        <section className="card archive-card">
          <ArchiveCard state={state} busy={busy} run={run} openConnect={openConnect} notify={notify} />
        </section>
        <aside className="card year-card">
          <YearChart state={state} />
        </aside>
      </div>

      <RecentActivity state={state} />
      <p className="footnote">
        {savedItems > 0 ? `${formatNumber(savedItems)} of ${formatNumber(catalog.total)} files are saved in ${state.settings.destination}.` : `Files will be written to ${state.settings.destination}.`}
      </p>
    </div>
  );
}

function activeTitle(state: StateResponse): string {
  const { catalog, download } = state;
  if (download.status === "downloading") return "Bringing the library home.";
  if (download.status === "paused") return "Paused, right where you left off.";
  if (download.status === "auth_required") return "The session needs a refresh.";
  if (download.status === "error") return "A small detour on the way home.";
  if (download.status === "complete") {
    return download.failedItems > 0 ? "Almost everything is home." : "Welcome home.";
  }
  if (!catalog.scanned) return "Let's see what's in the library.";
  if (catalog.total === 0) return "A clean, empty library.";
  if (catalog.doneItems === catalog.total) return "Everything is home.";
  if (catalog.doneItems > 0) return "Pick up where you left off.";
  return "Ready when you are.";
}

function activeSubtitle(state: StateResponse): string {
  const { catalog, download } = state;
  if (download.status === "downloading") {
    return "Every file is checked before it gets its final name — size always, and MD5 whenever Amazon reports it. You can close this tab; the server keeps going, and progress will be here when you return.";
  }
  if (download.status === "paused") return "Open transfers were closed cleanly and partial files are waiting. Resume whenever the connection is ready.";
  if (download.status === "auth_required") return "Amazon ended the session before the last files arrived. Reconnect with fresh cookies and finished files will be skipped.";
  if (download.status === "error") return "The run stopped before finishing. Finished files are safe; the details are below.";
  if (download.status === "complete") {
    return download.failedItems > 0
      ? "Most of the library made it. A few files need another try — everything already saved is safe."
      : "Every file that could be saved is on this server, in folders that make sense. Come back and count again whenever the library grows.";
  }
  if (!catalog.scanned) return "Connected. Counting the library is the next step, and it downloads nothing.";
  if (catalog.total === 0) return "Amazon returned no photos or videos for this account. If you expected some, check the marketplace and reconnect.";
  if (catalog.doneItems === catalog.total) return "This catalog is complete. Count again to pick up anything new in Amazon Photos.";
  if (catalog.doneItems > 0) return "Finished files are skipped and partial downloads pick up from their last byte. Nothing is ever overwritten.";
  return "The library is counted and nothing has been downloaded yet. Start whenever you like — Homeward will pace itself.";
}

/* ------------------------------------------------------------------ */
/* Welcome (disconnected)                                              */
/* ------------------------------------------------------------------ */

function Welcome({ onConnect }: { onConnect: () => void }) {
  return (
    <div className="page welcome">
      <section className="hero">
        <div className="hero-copy">
          <span className="eyebrow">Amazon Photos · brought home</span>
          <h1 className="hero-title">
            A safe way <em>home</em> for the photos you love.
          </h1>
          <p className="hero-sub">
            Homeward counts every photo and video in an Amazon Photos library, then brings the untouched originals to folders you control — resumable, checked, and never in a hurry.
          </p>
          <div className="hero-actions">
            <button type="button" className="btn btn-primary btn-lg" onClick={onConnect}>
              Connect Amazon Photos <ArrowUpRight size={18} aria-hidden="true" />
            </button>
            <button
              type="button"
              className="btn btn-quiet btn-lg"
              onClick={() => document.getElementById("how-it-works")?.scrollIntoView({ behavior: "smooth", block: "start" })}
            >
              How it works <ArrowRight size={17} aria-hidden="true" />
            </button>
          </div>
          <ul className="hero-trust">
            <li>
              <ShieldCheck size={16} aria-hidden="true" /> No password stored
            </li>
            <li>
              <Server size={16} aria-hidden="true" /> Runs on this server
            </li>
            <li>
              <LockKeyhole size={16} aria-hidden="true" /> Nothing leaves it
            </li>
          </ul>
        </div>
        <PhotoStack />
      </section>

      <section className="steps-section" id="how-it-works">
        <div className="section-heading">
          <span className="eyebrow">Three quiet steps</span>
          <h2>From cloud to keepsake, without the busywork.</h2>
        </div>
        <div className="steps-grid">
          <article className="step-card">
            <div className="step-top">
              <span className="step-icon">
                <KeyRound size={20} aria-hidden="true" />
              </span>
              <span className="step-num">01</span>
            </div>
            <h3>Connect the owner's session</h3>
            <p>Sign in to Amazon Photos in your browser and paste the session header once. Your password never touches Homeward, and the session never leaves this server.</p>
          </article>
          <article className="step-card">
            <div className="step-top">
              <span className="step-icon step-icon--blue">
                <Search size={20} aria-hidden="true" />
              </span>
              <span className="step-num">02</span>
            </div>
            <h3>Count the whole library</h3>
            <p>Homeward walks every upload year in adaptive date windows, so even very large libraries are listed without missing a corner. Then it checks its count against Amazon's total.</p>
          </article>
          <article className="step-card">
            <div className="step-top">
              <span className="step-icon step-icon--lime">
                <Download size={20} aria-hidden="true" />
              </span>
              <span className="step-num">03</span>
            </div>
            <h3>Bring the originals home</h3>
            <p>Photos and videos land in <code>year / month</code> folders under their original names. Every file is size-checked, and MD5-checked when Amazon reports it. An interrupted run picks up where it stopped.</p>
          </article>
        </div>
      </section>

      <section className="promise-band">
        <div className="promise-item">
          <span className="promise-icon">
            <ShieldCheck size={18} aria-hidden="true" />
          </span>
          <div>
            <strong>Read-only by design</strong>
            <p>Homeward only ever lists and downloads. It cannot delete, move, or upload a single photo.</p>
          </div>
        </div>
        <div className="promise-item">
          <span className="promise-icon promise-icon--blue">
            <LockKeyhole size={18} aria-hidden="true" />
          </span>
          <div>
            <strong>Yours alone</strong>
            <p>No accounts, no analytics, no third-party servers. Your library travels only between Amazon and this machine.</p>
          </div>
        </div>
        <div className="promise-item">
          <span className="promise-icon promise-icon--lime">
            <RefreshCw size={18} aria-hidden="true" />
          </span>
          <div>
            <strong>Built to be interrupted</strong>
            <p>Pause, stop, or lose Wi-Fi. Finished files are skipped, partial ones resume, and existing files are never overwritten.</p>
          </div>
        </div>
      </section>
    </div>
  );
}

/* ------------------------------------------------------------------ */
/* Scanning stage                                                      */
/* ------------------------------------------------------------------ */

function ScanStage({ state, busy, run, openConnect }: PageProps) {
  const { catalog, connection } = state;
  const scanning = catalog.scanning;
  const scanError = catalog.scan.error;
  const connectedDate = connection.connectedAt ? prettyDate(connection.connectedAt) : null;

  return (
    <div className="page">
      <header className="page-head">
        <div>
          <span className="eyebrow">Overview</span>
          <h1 className="display-title">{scanning ? "Counting every memory." : scanError ? "The count didn't finish." : "Let's see what's in the library."}</h1>
          <p className="page-sub">
            {scanning
              ? "Homeward is walking the library in date windows, checking its count against Amazon's total. Nothing is being downloaded yet."
              : "Connected and ready. Counting is read-only, gentle on Amazon, and usually takes a minute or two."}
          </p>
        </div>
        <span className="page-date">{prettyDate(new Date().toISOString())}</span>
      </header>

      <div className="scan-grid">
        <section className="card scan-card">
          {scanning ? (
            <div className="scanning-panel">
              <div className="scan-visual" aria-hidden="true">
                <span className="scan-ring scan-ring--one" />
                <span className="scan-ring scan-ring--two" />
                <span className="scan-ring scan-ring--three" />
                <span className="scan-center">
                  <Search size={26} />
                </span>
              </div>
              <span className="eyebrow">Scanning Amazon Photos</span>
              <div className="scan-count">
                {formatNumber(catalog.scan.found)} <small>found so far</small>
              </div>
              <p className="scan-note">{catalog.scan.note || "Walking the library by upload date"}</p>
              <div className="scan-progress" role="progressbar" aria-label="Scanning library">
                <span />
              </div>
              <button type="button" className="btn btn-ghost btn-small" onClick={() => run("scan-cancel", api.cancelScan)} disabled={busy !== null}>
                {busy === "scan-cancel" ? <Spinner /> : <Square size={13} aria-hidden="true" />} Cancel scan
              </button>
            </div>
          ) : (
            <div className="ready-scan">
              {scanError && (
                <div className="callout callout--error" role="alert">
                  <CircleAlert size={17} aria-hidden="true" />
                  <p>{scanError}</p>
                </div>
              )}
              <div className="ready-scan-icon">
                <Search size={26} aria-hidden="true" />
              </div>
              <span className="eyebrow">Step one of two</span>
              <h2 className="section-title">See how much is waiting.</h2>
              <p className="section-copy">
                Homeward will list every photo and video in the library and save a catalog on this server. You will see the count, the total size, and a year-by-year map before a single byte is downloaded.
              </p>
              <div className="ready-scan-actions">
                <button type="button" className="btn btn-primary btn-lg" onClick={() => run("scan", api.scan)} disabled={busy !== null}>
                  {busy === "scan" ? <Spinner /> : <Search size={18} aria-hidden="true" />}
                  {scanError ? "Try counting again" : "Count the library"}
                </button>
                <span className="ready-scan-meta">
                  <LockKeyhole size={13} aria-hidden="true" /> Read-only · downloads nothing
                </span>
              </div>
              <ul className="mini-facts">
                <li>
                  <Check size={15} aria-hidden="true" /> Adaptive date windows keep libraries of any size complete
                </li>
                <li>
                  <Check size={15} aria-hidden="true" /> The final count is compared with Amazon's own total
                </li>
                <li>
                  <Check size={15} aria-hidden="true" /> Counting again later never loses downloaded files
                </li>
              </ul>
            </div>
          )}
        </section>

        <aside className="card connected-card">
          <div className="connected-head">
            <span className="status-dot status-dot--large is-on" aria-hidden="true" />
            <span>Connected</span>
          </div>
          <p className="connected-host">{connection.host}</p>
          <p className="connected-meta">
            {connection.siteLabel} · session saved {connectedDate ?? "just now"}
          </p>
          <div className="connected-divider" />
          <h3 className="mini-title">Using the right account?</h3>
          <p className="mini-copy">
            Homeward reads the library owned by this session. Family Vault items and albums merely shared with another account are not included.
          </p>
          <button type="button" className="btn btn-outline btn-block" onClick={openConnect} disabled={scanning || busy !== null}>
            Change connection
          </button>
          <div className="connected-note">
            <LockKeyhole size={14} aria-hidden="true" />
            <p>The session is stored with owner-only permissions on this server and is never sent back to the browser.</p>
          </div>
        </aside>
      </div>
    </div>
  );
}

/* ------------------------------------------------------------------ */
/* Archive card                                                        */
/* ------------------------------------------------------------------ */

function ArchiveCard({ state, busy, run, openConnect }: PageProps) {
  const { catalog, download, settings } = state;
  const activeJob = download.status === "downloading" || download.status === "paused";
  const completed = download.status === "complete";
  const authNeeded = download.status === "auth_required";
  const errored = download.status === "error";

  const usingJob = activeJob || completed || authNeeded || errored;
  const totalItems = usingJob ? download.totalItems || catalog.total : catalog.total;
  const doneItems = usingJob ? download.doneItems : catalog.doneItems;
  const totalBytes = usingJob ? download.totalBytes || catalog.totalBytes : catalog.totalBytes;
  const savedBytes = usingJob ? download.doneBytes : catalog.doneBytes;
  const failedItems = usingJob ? download.failedItems : catalog.failedItems;
  const md5VerifiedItems = usingJob ? download.md5VerifiedItems : catalog.md5VerifiedItems;
  const sizeOnlyItems = usingJob ? download.sizeOnlyItems : catalog.sizeOnlyItems;

  const activeBytes = activeJob ? download.active.reduce((sum, f) => sum + Math.min(f.bytesDone, f.size || f.bytesDone), 0) : 0;
  const pct = totalBytes > 0 ? percent(savedBytes + activeBytes, totalBytes) : percent(doneItems, totalItems);
  const remainingItems = Math.max(0, totalItems - doneItems - (completed ? failedItems : 0));

  // -- Active run -----------------------------------------------------
  if (activeJob) {
    const paused = download.status === "paused";
    return (
      <div className="archive-body">
        <div className="archive-top">
          <div>
            <Pill tone={paused ? "warn" : "accent"} dot>
              {paused ? "Paused" : "Downloading"}
            </Pill>
            <h2 className="section-title">{paused ? "Everything is holding steady." : "Files are coming home."}</h2>
            <p className="section-copy">
              {paused
                ? "The server has closed its open connections. Resume anywhere, anytime — partial files carry on from their last byte."
                : `${pluralize(remainingItems, "file")} still to go. Each file is checked before it is filed away — size always, MD5 when Amazon reports it.`}
            </p>
          </div>
          <ProgressRing value={pct} tone={paused ? "warn" : "accent"} size={116} stroke={10}>
            <span className="ring-percent">
              {Math.floor(pct)}
              <small>%</small>
            </span>
          </ProgressRing>
        </div>

        <ProgressBar value={pct} tone={paused ? "warn" : "accent"} label={paused ? "Paused download progress" : "Download progress"} />

        <div className="metric-row">
          <Metric label="Saved" value={`${formatNumber(doneItems)} / ${formatNumber(totalItems)}`} />
          <Metric label="Speed" value={paused ? "Paused" : formatSpeed(download.speedBps)} />
          <Metric label="Time left" value={paused ? "—" : formatDuration(download.etaSeconds)} />
          <Metric label="Data" value={`${formatBytes(savedBytes + activeBytes)} / ${formatBytes(totalBytes)}`} />
        </div>

        <VerificationLine md5={download.md5VerifiedItems} sizeOnly={download.sizeOnlyItems} />

        <div className="active-files">
          <div className="active-files-head">
            <span className="field-label">In progress</span>
            {failedItems > 0 && (
              <span className="inline-warn">
                <CircleAlert size={13} aria-hidden="true" /> {pluralize(failedItems, "file")} didn't make it
              </span>
            )}
          </div>
          {download.active.length === 0 ? (
            <p className="active-empty">{paused ? "No open transfers. Resume to continue." : "Lining up the next file…"}</p>
          ) : (
            download.active.slice(0, 3).map((file) => {
              const fpct = file.size > 0 ? percent(file.bytesDone, file.size) : 0;
              return (
                <div className="active-file" key={file.id}>
                  <div className="active-file-top">
                    <span className="active-file-name" title={file.path || file.name}>
                      {file.name}
                    </span>
                    <span className="active-file-size">
                      {formatBytes(Math.min(file.bytesDone, file.size || file.bytesDone))} / {formatBytes(file.size)}
                    </span>
                  </div>
                  <ProgressBar value={fpct} tone={paused ? "warn" : "navy"} thin label={`${file.name} download progress`} />
                </div>
              );
            })
          )}
        </div>

        <div className="archive-actions">
          {paused ? (
            <button type="button" className="btn btn-primary" onClick={() => run("resume", api.resumeDownload)} disabled={busy !== null}>
              {busy === "resume" ? <Spinner /> : <Play size={16} aria-hidden="true" />} Resume download
            </button>
          ) : (
            <button type="button" className="btn btn-primary" onClick={() => run("pause", api.pauseDownload)} disabled={busy !== null}>
              {busy === "pause" ? <Spinner /> : <Pause size={16} aria-hidden="true" />} Pause
            </button>
          )}
          <button type="button" className="btn btn-quiet" onClick={() => run("stop", api.stopDownload)} disabled={busy !== null}>
            {busy === "stop" ? <Spinner /> : <Square size={14} aria-hidden="true" />} Stop run
          </button>
          <span className="archive-hint">Stopping keeps every finished file and leaves the rest queued.</span>
        </div>
      </div>
    );
  }

  // -- Session expired -------------------------------------------------
  if (authNeeded) {
    return (
      <div className="archive-body">
        <div className="archive-top">
          <div>
            <Pill tone="danger" dot>
              Session expired
            </Pill>
            <h2 className="section-title">Reconnect to finish the last stretch.</h2>
            <p className="section-copy">Amazon stopped accepting the saved session. Fresh cookies are all it takes — saved files stay saved, and the queue picks up where it left off.</p>
          </div>
          <ProgressRing value={pct} tone="warn" size={116} stroke={10}>
            <span className="ring-percent">
              {Math.floor(pct)}
              <small>%</small>
            </span>
          </ProgressRing>
        </div>
        <ProgressBar value={pct} tone="warn" label="Download progress" />
        <div className="metric-row">
          <Metric label="Saved" value={`${formatNumber(doneItems)} / ${formatNumber(totalItems)}`} />
          <Metric label="Waiting" value={formatNumber(Math.max(0, totalItems - doneItems))} />
          <Metric label="Data" value={`${formatBytes(savedBytes)} / ${formatBytes(totalBytes)}`} />
          <Metric label="Failed" value={String(failedItems)} />
        </div>
        <VerificationLine md5={download.md5VerifiedItems} sizeOnly={download.sizeOnlyItems} />
        <div className="archive-actions">
          <button type="button" className="btn btn-primary" onClick={openConnect}>
            Reconnect Amazon Photos <ArrowUpRight size={16} aria-hidden="true" />
          </button>
          <span className="archive-hint">Use fresh cookies from the same Amazon account.</span>
        </div>
      </div>
    );
  }

  // -- Fatal error -------------------------------------------------------
  if (errored) {
    return (
      <div className="archive-body">
        <div className="archive-top">
          <div>
            <Pill tone="danger" dot>
              Interrupted
            </Pill>
            <h2 className="section-title">The run stopped before the end.</h2>
            <p className="section-copy">Finished files are safe on the destination. Starting again retries whatever is still queued.</p>
          </div>
          <ProgressRing value={pct} tone="warn" size={116} stroke={10}>
            <span className="ring-percent">
              {Math.floor(pct)}
              <small>%</small>
            </span>
          </ProgressRing>
        </div>
        {download.error && (
          <div className="callout callout--error">
            <CircleAlert size={17} aria-hidden="true" />
            <p>{download.error}</p>
          </div>
        )}
        <VerificationLine md5={download.md5VerifiedItems} sizeOnly={download.sizeOnlyItems} />
        <div className="archive-actions">
          <button type="button" className="btn btn-primary" onClick={() => run("start", api.startDownload)} disabled={busy !== null}>
            {busy === "start" ? <Spinner /> : <RotateCcw size={16} aria-hidden="true" />} Try again
          </button>
          <span className="archive-hint">Already-saved files are skipped.</span>
        </div>
      </div>
    );
  }

  // -- Completed run -----------------------------------------------------
  if (completed) {
    const hasFailures = download.failedItems > 0;
    return (
      <div className="archive-body">
        <div className="archive-top">
          <div>
            <Pill tone={hasFailures ? "warn" : "success"} dot>
              {hasFailures ? "Needs another look" : "Complete"}
            </Pill>
            <h2 className="section-title">{hasFailures ? "Most of it made it home." : "Every file is home."}</h2>
            <p className="section-copy">
              {hasFailures
                ? `${formatNumber(download.doneItems)} files are safely saved. ${pluralize(download.failedItems, "file")} could not be saved this time — retrying only touches those. ${verificationSummary(download.md5VerifiedItems, download.sizeOnlyItems)}`
                : `${formatNumber(download.doneItems)} originals are safely in ${settings.destination}. ${verificationSummary(download.md5VerifiedItems, download.sizeOnlyItems)}`}
            </p>
          </div>
          <ProgressRing value={hasFailures ? pct : 100} tone={hasFailures ? "warn" : "success"} size={116} stroke={10} ariaLabel={hasFailures ? `${Math.round(pct)} percent complete` : "Complete"}>
            {hasFailures ? (
              <span className="ring-percent">
                {Math.floor(pct)}
                <small>%</small>
              </span>
            ) : (
              <Check size={36} strokeWidth={2.2} aria-hidden="true" />
            )}
          </ProgressRing>
        </div>
        {hasFailures && <ProgressBar value={pct} tone="warn" label="Download progress" />}
        <div className="metric-row">
          <Metric label="Saved" value={`${formatNumber(download.doneItems)} / ${formatNumber(download.totalItems)}`} />
          <Metric label="Data" value={formatBytes(download.doneBytes)} />
          {hasFailures ? (
            <Metric label="Failed" value={String(download.failedItems)} tone="warn" />
          ) : (
            <Metric label="MD5 verified" value={`${formatNumber(download.md5VerifiedItems)} / ${formatNumber(download.doneItems)}`} tone={download.sizeOnlyItems > 0 ? "warn" : undefined} />
          )}
          {hasFailures ? (
            <Metric label="MD5 verified" value={`${formatNumber(download.md5VerifiedItems)} / ${formatNumber(download.doneItems)}`} tone={download.sizeOnlyItems > 0 ? "warn" : undefined} />
          ) : (
            <Metric label="Finished" value={download.finishedAt ? relativeTime(download.finishedAt) : "just now"} />
          )}
        </div>
        <div className="archive-actions">
          {hasFailures ? (
            <button type="button" className="btn btn-primary" onClick={() => run("start", api.startDownload)} disabled={busy !== null}>
              {busy === "start" ? <Spinner /> : <RotateCcw size={16} aria-hidden="true" />} Retry {pluralize(download.failedItems, "file")}
            </button>
          ) : (
            <button type="button" className="btn btn-primary" onClick={() => run("scan", api.scan)} disabled={busy !== null}>
              {busy === "scan" ? <Spinner /> : <RefreshCw size={16} aria-hidden="true" />} Count again for new photos
            </button>
          )}
          {hasFailures && (
            <button type="button" className="btn btn-quiet" onClick={() => run("scan", api.scan)} disabled={busy !== null}>
              {busy === "scan" ? <Spinner /> : <RefreshCw size={15} aria-hidden="true" />} Recount library instead
            </button>
          )}
        </div>
      </div>
    );
  }

  // -- Everything already saved (after a reload) --------------------------
  if (catalog.total > 0 && catalog.doneItems === catalog.total && catalog.failedItems === 0) {
    return (
      <div className="archive-body">
        <div className="archive-top">
          <div>
            <Pill tone="success" dot>
              Complete
            </Pill>
            <h2 className="section-title">Every file is home.</h2>
            <p className="section-copy">
              {formatNumber(catalog.doneItems)} originals are safely in {settings.destination}. {verificationSummary(catalog.md5VerifiedItems, catalog.sizeOnlyItems)} Count again whenever the Amazon library grows — finished files will be skipped.
            </p>
          </div>
          <ProgressRing value={100} tone="success" size={116} stroke={10} ariaLabel="Complete">
            <Check size={36} strokeWidth={2.2} aria-hidden="true" />
          </ProgressRing>
        </div>
        <div className="metric-row">
          <Metric label="Saved" value={`${formatNumber(catalog.doneItems)} / ${formatNumber(catalog.total)}`} />
          <Metric label="Data" value={formatBytes(catalog.doneBytes)} />
          <Metric label="MD5 verified" value={`${formatNumber(catalog.md5VerifiedItems)} / ${formatNumber(catalog.doneItems)}`} tone={catalog.sizeOnlyItems > 0 ? "warn" : undefined} />
          <Metric label="Last counted" value={catalog.scannedAt ? relativeTime(catalog.scannedAt) : "—"} />
        </div>
        <div className="archive-actions">
          <button type="button" className="btn btn-primary" onClick={() => run("scan", api.scan)} disabled={busy !== null}>
            {busy === "scan" ? <Spinner /> : <RefreshCw size={16} aria-hidden="true" />} Count again for new photos
          </button>
        </div>
      </div>
    );
  }

  // -- Empty library ------------------------------------------------------
  if (catalog.total === 0) {
    return (
      <div className="archive-body">
        <div className="archive-top">
          <div>
            <Pill tone="neutral" dot>
              Nothing to archive
            </Pill>
            <h2 className="section-title">The library came back empty.</h2>
            <p className="section-copy">
              Amazon returned no photos or videos for this session. Double-check that you chose the marketplace where the library lives and that the cookies came from the account that owns it.
            </p>
          </div>
          <ProgressRing value={0} tone="navy" size={116} stroke={10}>
            <Image size={30} aria-hidden="true" />
          </ProgressRing>
        </div>
        <div className="archive-actions">
          <button type="button" className="btn btn-primary" onClick={() => run("scan", api.scan)} disabled={busy !== null}>
            {busy === "scan" ? <Spinner /> : <RefreshCw size={16} aria-hidden="true" />} Count again
          </button>
          <button type="button" className="btn btn-quiet" onClick={openConnect} disabled={busy !== null}>
            Change connection
          </button>
        </div>
      </div>
    );
  }

  // -- Ready / partial ----------------------------------------------------
  const remainingBytes = Math.max(0, totalBytes - savedBytes);
  const insufficientSpace = catalog.availableBytes != null && catalog.availableBytes < remainingBytes + 64 * 1024 * 1024;
  const hasProgress = doneItems > 0;
  return (
    <div className="archive-body">
      <div className="archive-top">
        <div>
          <Pill tone={hasProgress ? "navy" : "accent"} dot>
            {hasProgress ? "Ready to resume" : "Ready to download"}
          </Pill>
          <h2 className="section-title">{hasProgress ? "The rest of the library is waiting." : "Bring the originals home."}</h2>
          <p className="section-copy">
            {hasProgress
              ? `${pluralize(totalItems - doneItems, "file")} remain. Finished files are skipped and partial downloads pick up from their last byte.`
              : `All ${formatNumber(totalItems)} files are counted and ready. Homeward will fetch originals at a gentle pace, check each one's size (and MD5 when Amazon reports it), and file them into year and month folders.`}
          </p>
        </div>
        <ProgressRing value={pct} tone={hasProgress ? "navy" : "accent"} size={116} stroke={10}>
          <span className="ring-percent">
            {Math.floor(pct)}
            <small>%</small>
          </span>
        </ProgressRing>
      </div>
      <ProgressBar value={pct} tone={hasProgress ? "navy" : "accent"} label="Download progress" />
      <div className="metric-row">
        <Metric label="Files" value={`${formatNumber(totalItems)} total`} />
        <Metric label="To download" value={formatNumber(totalItems - doneItems)} />
        <Metric label="Data left" value={formatBytes(remainingBytes)} />
        <Metric label="Free space" value={catalog.availableBytes != null ? formatBytes(catalog.availableBytes) : "—"} tone={insufficientSpace ? "warn" : undefined} />
      </div>
      {hasProgress ? (
        <VerificationLine md5={catalog.md5VerifiedItems} sizeOnly={catalog.sizeOnlyItems} />
      ) : (
        <p className="verify-hint">
          <ShieldCheck size={14} aria-hidden="true" />
          Size is checked for every file; MD5 is checked whenever Amazon reports it.
        </p>
      )}
      {insufficientSpace && (
        <div className="callout callout--warn">
          <CircleAlert size={17} aria-hidden="true" />
          <p>There may not be enough free space at the destination. Free some room or change the archive folder before starting.</p>
        </div>
      )}
      <div className="archive-actions">
        <button type="button" className="btn btn-primary btn-lg" onClick={() => run("start", api.startDownload)} disabled={busy !== null}>
          {busy === "start" ? <Spinner /> : <Download size={18} aria-hidden="true" />}
          {hasProgress ? `Resume download · ${pluralize(totalItems - doneItems, "file")} left` : `Start download · ${formatBytes(remainingBytes)}`}
        </button>
        <span className="archive-hint">
          Original names, year / month folders. Existing files are never overwritten.
        </span>
      </div>
    </div>
  );
}

/* ------------------------------------------------------------------ */
/* Small building blocks                                               */
/* ------------------------------------------------------------------ */

function StatCard({ icon, tone, label, value, note }: { icon: ReactNode; tone: "accent" | "blue" | "lime" | "gray"; label: string; value: string; note: string }) {
  return (
    <div className={`stat-card stat-card--${tone}`}>
      <span className="stat-icon">{icon}</span>
      <div className="stat-text">
        <span className="stat-label">{label}</span>
        <span className="stat-value">{value}</span>
        <span className="stat-note">{note}</span>
      </div>
    </div>
  );
}

function Metric({ label, value, tone }: { label: string; value: string; tone?: "warn" }) {
  return (
    <div className={`metric ${tone === "warn" ? "metric--warn" : ""}`}>
      <span className="metric-label">{label}</span>
      <span className="metric-value">{value}</span>
    </div>
  );
}

function verificationSummary(md5: number, sizeOnly: number): string {
  const total = md5 + sizeOnly;
  if (total === 0) return "";
  if (sizeOnly === 0) {
    return `All ${formatNumber(total)} were verified against Amazon's size and MD5.`;
  }
  return `${formatNumber(md5)} were verified against Amazon's size and MD5; ${formatNumber(sizeOnly)} ${sizeOnly === 1 ? "was" : "were"} verified by size only because Amazon did not report a digest.`;
}

function VerificationLine({ md5, sizeOnly }: { md5: number; sizeOnly: number }) {
  const saved = md5 + sizeOnly;
  if (saved === 0) return null;
  return (
    <p className="verify-line">
      <ShieldCheck size={15} aria-hidden="true" />
      <span>
        <strong>{formatNumber(md5)}</strong> of {formatNumber(saved)} saved {saved === 1 ? "file" : "files"} verified with MD5
        {sizeOnly > 0 ? ` · ${formatNumber(sizeOnly)} by size only` : ""}
      </span>
    </p>
  );
}

function YearChart({ state }: { state: StateResponse }) {
  const years = state.catalog.byYear;
  const max = Math.max(1, ...years.map((y) => y.items));
  const hasDone = years.some((y) => y.done > 0);
  if (years.length === 0) {
    return (
      <>
        <div className="card-heading">
          <div>
            <span className="eyebrow">The shape of it</span>
            <h2 className="card-title">By year</h2>
          </div>
        </div>
        <p className="chart-empty">Years will appear here once the library is counted.</p>
      </>
    );
  }
  const known = years.filter((y) => y.year !== "Unknown").length;
  return (
    <>
      <div className="card-heading">
        <div>
          <span className="eyebrow">The shape of it</span>
          <h2 className="card-title">By year</h2>
        </div>
        <Pill tone="neutral">{pluralize(known, "year")}</Pill>
      </div>
      <div className="year-chart-scroll">
        <div className="year-chart" style={years.length > 14 ? { minWidth: years.length * 34 } : undefined}>
          {years.map((y) => {
            const totalH = Math.max(3, (y.items / max) * 100);
            const doneH = y.items > 0 ? (y.done / y.items) * 100 : 0;
            const label = y.year === "Unknown" ? "?" : y.year.slice(2);
            return (
              <div className="year-col" key={y.year} title={`${y.year}: ${formatNumber(y.items)} items, ${formatBytes(y.bytes)}${y.done > 0 ? ` · ${formatNumber(y.done)} saved` : ""}`}>
                <span className="year-count">{y.items >= 1000 ? `${(y.items / 1000).toFixed(1)}k` : y.items}</span>
                <div className="year-track">
                  <div className="year-bar-total" style={{ height: `${totalH}%` }}>
                    {hasDone && <div className="year-bar-done" style={{ height: `${doneH}%` }} />}
                  </div>
                </div>
                <span className="year-label">{label}</span>
              </div>
            );
          })}
        </div>
      </div>
      <div className="chart-legend">
        <span>
          <i className="legend-dot legend-dot--done" /> On this server
        </span>
        <span>
          <i className="legend-dot legend-dot--waiting" /> Still in the cloud
        </span>
      </div>
    </>
  );
}

function RecentActivity({ state }: { state: StateResponse }) {
  const events = state.events.slice(0, 4);
  return (
    <section className="card activity-preview">
      <div className="card-heading">
        <div>
          <span className="eyebrow">Latest notes</span>
          <h2 className="card-title">Recent activity</h2>
        </div>
        <a className="text-link" href="#/activity">
          View everything <ArrowRight size={14} aria-hidden="true" />
        </a>
      </div>
      {events.length === 0 ? (
        <p className="activity-empty">No notes yet. Connection, scan, and download milestones will show up here.</p>
      ) : (
        <ul className="activity-list">
          {events.map((event) => (
            <li key={event.id} className="activity-row">
              <span className={`activity-dot activity-dot--${event.level}`} aria-hidden="true" />
              <p className="activity-message">{event.message}</p>
              <span className="activity-time">{relativeTime(event.ts)}</span>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
