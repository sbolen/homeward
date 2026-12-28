import { Activity as ActivityIcon, Check, CircleAlert, Clock, Download, Info, TriangleAlert } from "lucide-react";
import { Pill, type PillTone } from "../components/ui";
import { formatBytes, formatClock, formatDate, formatNumber, pluralize, relativeTime } from "../format";
import type { PageProps } from "../props";
import type { ActivityEvent, RunRecord } from "../types";

export function Activity({ state }: PageProps) {
  const { events, runs, download } = state;
  const live = download.status === "downloading";

  return (
    <div className="page">
      <header className="page-head">
        <div>
          <span className="eyebrow">Activity</span>
          <h1 className="display-title">A quiet record of the journey home.</h1>
          <p className="page-sub">Connections, counts, and every file saved — written down on this server, newest first.</p>
        </div>
        {live && (
          <Pill tone="accent" dot>
            Live
          </Pill>
        )}
      </header>

      {events.length === 0 && runs.length === 0 ? (
        <section className="card empty-stage">
          <div className="empty-icon">
            <ActivityIcon size={28} aria-hidden="true" />
          </div>
          <h2 className="section-title">Nothing to report just yet.</h2>
          <p className="section-copy">Connect Amazon Photos and count the library. Milestones, saved files, and anything that needs attention will collect here.</p>
          <div className="empty-action">
            <a className="btn btn-outline" href="#/overview">
              Go to overview
            </a>
          </div>
        </section>
      ) : (
        <div className="activity-grid">
          <section className="card feed-card">
            <div className="card-heading">
              <div>
                <span className="eyebrow">The log</span>
                <h2 className="card-title">Live feed</h2>
              </div>
              <span className="feed-count">{pluralize(events.length, "note")}</span>
            </div>
            {events.length === 0 ? (
              <p className="activity-empty">No notes yet. New activity will appear here as it happens.</p>
            ) : (
              <ol className="feed-list" tabIndex={0}>
                {events.map((event) => (
                  <EventRow key={event.id} event={event} />
                ))}
              </ol>
            )}
          </section>

          <div className="activity-side">
            <section className="card runs-card">
              <div className="card-heading">
                <div>
                  <span className="eyebrow">Sessions</span>
                  <h2 className="card-title">Download runs</h2>
                </div>
              </div>
              {runs.length === 0 ? (
                <p className="activity-empty">No download sessions yet. The first run will be listed here with its final count.</p>
              ) : (
                <ul className="run-list">
                  {runs.map((run) => (
                    <RunItem key={run.id} run={run} />
                  ))}
                </ul>
              )}
            </section>

            <section className="card note-card">
              <span className="note-icon">
                <Info size={18} aria-hidden="true" />
              </span>
              <div>
                <h3 className="mini-title">How runs work</h3>
                <p className="mini-copy">Each run skips files that are already saved, retries anything that failed before, and can be paused or stopped at any moment. If the server restarts mid-run, unfinished files return to the queue automatically.</p>
              </div>
            </section>
          </div>
        </div>
      )}
    </div>
  );
}

function EventRow({ event }: { event: ActivityEvent }) {
  const icon =
    event.level === "success" ? (
      <Check size={13} aria-hidden="true" />
    ) : event.level === "error" ? (
      <CircleAlert size={13} aria-hidden="true" />
    ) : event.level === "warn" ? (
      <TriangleAlert size={13} aria-hidden="true" />
    ) : (
      <Clock size={12} aria-hidden="true" />
    );
  return (
    <li className={`feed-row feed-row--${event.level}`}>
      <span className={`feed-icon feed-icon--${event.level}`} aria-hidden="true">
        {icon}
      </span>
      <div className="feed-text">
        <p>{event.message}</p>
        <time dateTime={event.ts} title={formatDate(event.ts, { withTime: true })}>
          {formatClock(event.ts)}
        </time>
      </div>
      <span className="feed-relative">{relativeTime(event.ts)}</span>
    </li>
  );
}

function runPresentation(run: RunRecord): { tone: PillTone; label: string } {
  switch (run.status) {
    case "complete":
      return { tone: "success", label: "Complete" };
    case "partial":
      return { tone: "warn", label: "Needs a retry" };
    case "auth_required":
      return { tone: "danger", label: "Session expired" };
    case "error":
      return { tone: "danger", label: "Stopped on error" };
    case "stopped":
      return { tone: "neutral", label: "Stopped" };
    case "interrupted":
      return { tone: "warn", label: "Interrupted" };
    case "running":
      return { tone: "accent", label: "Running" };
    default:
      return { tone: "neutral", label: run.status || "Run" };
  }
}

function RunItem({ run }: { run: RunRecord }) {
  const { tone, label } = runPresentation(run);
  const started = run.startedAt;
  return (
    <li className="run-item">
      <div className="run-head">
        <div>
          <span className="run-date">{formatDate(started, { withTime: true })}</span>
          <span className="run-id">Run #{run.id}</span>
        </div>
        <Pill tone={tone} dot={run.status === "running"}>
          {label}
        </Pill>
      </div>
      <div className="run-stats">
        <span>
          <Download size={13} aria-hidden="true" /> {formatNumber(run.doneItems)} of {formatNumber(run.totalItems)} files
        </span>
        <span>{formatBytes(run.bytes)}</span>
        {run.md5VerifiedItems + run.sizeOnlyItems > 0 && (
          <span>
            {formatNumber(run.md5VerifiedItems)} MD5 verified
            {run.sizeOnlyItems > 0 ? ` · ${formatNumber(run.sizeOnlyItems)} size-only` : ""}
          </span>
        )}
        {run.failedItems > 0 && <span className="run-failed">{formatNumber(run.failedItems)} failed</span>}
      </div>
      {run.error && <p className="run-error">{run.error}</p>}
    </li>
  );
}
