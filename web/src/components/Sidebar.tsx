import { Activity, ArrowUpRight, Images, LayoutDashboard, LockKeyhole, Settings2 } from "lucide-react";
import type { PageKey, StateResponse } from "../types";
import { formatNumber } from "../format";
import { Wordmark } from "./Logo";

const navItems: { key: PageKey; label: string; href: string; icon: typeof LayoutDashboard }[] = [
  { key: "overview", label: "Overview", href: "#/overview", icon: LayoutDashboard },
  { key: "library", label: "Library", href: "#/library", icon: Images },
  { key: "activity", label: "Activity", href: "#/activity", icon: Activity },
  { key: "settings", label: "Settings", href: "#/settings", icon: Settings2 },
];

export function Sidebar({ page, state, onConnect }: { page: PageKey; state: StateResponse; onConnect: () => void }) {
  const { connection, catalog } = state;
  return (
    <aside className="sidebar">
      <a className="brand-link" href="#/overview" aria-label="Homeward overview">
        <Wordmark />
      </a>

      <nav className="nav" aria-label="Primary navigation">
        {navItems.map((item) => {
          const Icon = item.icon;
          const active = page === item.key;
          return (
            <a
              key={item.key}
              href={item.href}
              className={`nav-item ${active ? "is-active" : ""}`}
              aria-current={active ? "page" : undefined}
            >
              <Icon size={19} strokeWidth={1.9} aria-hidden="true" />
              <span>{item.label}</span>
              {item.key === "library" && catalog.scanned && catalog.total > 0 && <span className="nav-badge">{formatNumber(catalog.total)}</span>}
              {item.key === "activity" &&
                (catalog.failedItems > 0 ||
                  state.download.status === "downloading" ||
                  state.download.status === "auth_required" ||
                  state.download.status === "error") && (
                  <span
                    className={`nav-dot ${catalog.failedItems > 0 || state.download.status === "auth_required" || state.download.status === "error" ? "nav-dot--warn" : ""}`}
                    aria-hidden="true"
                  />
                )}
            </a>
          );
        })}
      </nav>

      <div className="sidebar-bottom">
        <div className="sidebar-card">
          <div className="sidebar-card-head">
            <span className={`status-dot ${connection.connected ? "is-on" : ""}`} aria-hidden="true" />
            <span>{connection.connected ? "Connected" : "Not connected"}</span>
          </div>
          {connection.connected ? (
            <>
              <p className="sidebar-host">{connection.host}</p>
              <p className="sidebar-copy">{connection.siteLabel} · session stored on this server</p>
              <a className="sidebar-link" href="#/settings">
                Manage connection <ArrowUpRight size={14} aria-hidden="true" />
              </a>
            </>
          ) : (
            <>
              <p className="sidebar-copy">Sign in once with your Amazon session and bring every original home.</p>
              <button type="button" className="btn btn-sidebar" onClick={onConnect}>
                Connect Amazon Photos
              </button>
            </>
          )}
        </div>
        <p className="privacy-note">
          <LockKeyhole size={13} aria-hidden="true" />
          Private by design. Your session never leaves this server.
        </p>
      </div>
    </aside>
  );
}
