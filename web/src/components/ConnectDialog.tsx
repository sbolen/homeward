import { useEffect, useRef, useState } from "react";
import { ArrowUpRight, Check, ChevronDown, CircleAlert, ExternalLink, LoaderCircle, LockKeyhole, X } from "lucide-react";
import type { ConnectionInfo, SiteOption } from "../types";

const cookieHints: Record<string, string[]> = {
  com: ["ubid-main", "at-main", "ubid_main", "at_main"],
  ca: ["ubid-acbca", "at-acbca"],
  "co.uk": ["ubid-acbuk", "at-acbuk"],
  de: ["ubid-acbde", "at-acbde"],
  fr: ["ubid-acbfr", "at-acbfr"],
  it: ["ubid-acbit", "at-acbit"],
  es: ["ubid-acbes", "at-acbes"],
  "co.jp": ["ubid-acbjp", "at-acbjp"],
  "com.au": ["ubid-acbau", "at-acbau"],
};

function detectSite(cookies: string, sites: SiteOption[]): string | null {
  const value = cookies.toLowerCase();
  for (const site of sites) {
    const hints = cookieHints[site.key];
    if (hints?.some((hint) => value.includes(hint))) return site.key;
  }
  return null;
}

export interface ConnectDialogProps {
  open: boolean;
  sites: SiteOption[];
  existing?: ConnectionInfo;
  onClose: () => void;
  onConnect: (site: string, cookies: string) => Promise<void>;
}

export function ConnectDialog({ open, sites, existing, onClose, onConnect }: ConnectDialogProps) {
  const [site, setSite] = useState("com");
  const [cookies, setCookies] = useState("");
  const [showHelp, setShowHelp] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const dialogRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    setSite(existing?.site ?? sites[0]?.key ?? "com");
    setCookies("");
    setShowHelp(false);
    setError(null);
    setSubmitting(false);
    const prevOverflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    const focusTimer = window.setTimeout(() => textareaRef.current?.focus(), 80);
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape" && !submitting) onClose();
      if (event.key === "Tab" && dialogRef.current) {
        const focusable = dialogRef.current.querySelectorAll<HTMLElement>(
          'button:not([disabled]), textarea, select, a[href], input:not([disabled])',
        );
        if (focusable.length === 0) return;
        const first = focusable[0];
        const last = focusable[focusable.length - 1];
        if (event.shiftKey && document.activeElement === first) {
          event.preventDefault();
          last.focus();
        } else if (!event.shiftKey && document.activeElement === last) {
          event.preventDefault();
          first.focus();
        }
      }
    };
    window.addEventListener("keydown", onKey);
    return () => {
      window.clearTimeout(focusTimer);
      window.removeEventListener("keydown", onKey);
      document.body.style.overflow = prevOverflow;
    };
    // Only reset when the dialog opens or the existing connection changes.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, existing?.site]);

  if (!open) return null;

  const selectedSite = sites.find((s) => s.key === site) ?? sites[0];
  const handleCookiesChange = (value: string) => {
    setCookies(value);
    setError(null);
    const detected = detectSite(value, sites);
    if (detected) setSite(detected);
  };

  const handleSubmit = async (event: React.FormEvent) => {
    event.preventDefault();
    if (submitting) return;
    if (!cookies.trim()) {
      setError("Paste the Cookie request header from a signed-in Amazon Photos request.");
      textareaRef.current?.focus();
      return;
    }
    setSubmitting(true);
    setError(null);
    try {
      await onConnect(site, cookies);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not connect. Please try again.");
      setSubmitting(false);
    }
  };

  return (
    <div
      className="modal-backdrop"
      role="presentation"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget && !submitting) onClose();
      }}
    >
      <div className="modal" role="dialog" aria-modal="true" aria-labelledby="connect-title" ref={dialogRef}>
        <button type="button" className="icon-btn modal-close" onClick={onClose} aria-label="Close connect dialog" disabled={submitting}>
          <X size={19} aria-hidden="true" />
        </button>

        <div className="modal-head">
          <span className="eyebrow">One-time connection</span>
          <h2 id="connect-title" className="modal-title">
            Connect Amazon Photos
          </h2>
          <p className="modal-copy">
            Homeward borrows a signed-in browser session to count and download the library. It never sees your Amazon password.
          </p>
        </div>

        <form onSubmit={handleSubmit} className="connect-form">
          <div className="field">
            <label htmlFor="connect-site" className="field-label">
              Amazon marketplace
            </label>
            <div className="select-wrap">
              <select id="connect-site" className="field-input select" value={site} onChange={(event) => setSite(event.target.value)} disabled={submitting}>
                {sites.map((s) => (
                  <option key={s.key} value={s.key}>
                    {s.label} — {s.host}
                  </option>
                ))}
              </select>
              <ChevronDown size={16} aria-hidden="true" className="select-chevron" />
            </div>
            <p className="field-hint">
              Use the store where the library lives, not necessarily where you live. Not sure?{" "}
              <a href="https://www.amazon.com/photos" target="_blank" rel="noreferrer" className="text-link">
                Open Amazon Photos <ExternalLink size={12} aria-hidden="true" />
              </a>
            </p>
          </div>

          <div className="field">
            <div className="field-label-row">
              <label htmlFor="connect-cookies" className="field-label">
                Cookie request header
              </label>
              <span className="sensitive-tag">
                <LockKeyhole size={11} aria-hidden="true" /> Sensitive · stays on this server
              </span>
            </div>
            <textarea
              id="connect-cookies"
              ref={textareaRef}
              className="field-input cookie-input"
              value={cookies}
              onChange={(event) => handleCookiesChange(event.target.value)}
              placeholder="session-id=…; ubid-main=…; at-main=…"
              rows={4}
              spellCheck={false}
              autoCapitalize="off"
              autoCorrect="off"
              autoComplete="off"
              disabled={submitting}
              aria-describedby="cookie-help"
            />
            <p className="field-hint" id="cookie-help">
              Paste the full <code>Cookie</code> header from a request to <strong>{selectedSite?.host ?? "amazon.com"}</strong> while signed in to the account that owns the library.
            </p>
          </div>

          <div className={`help-panel ${showHelp ? "is-open" : ""}`}>
            <button type="button" className="help-toggle" onClick={() => setShowHelp((v) => !v)} aria-expanded={showHelp}>
              <span>How do I find my session?</span>
              <ChevronDown size={16} aria-hidden="true" className={showHelp ? "rotated" : ""} />
            </button>
            {showHelp && (
              <ol className="help-steps">
                <li>
                  In a private window on your own computer, sign in at{" "}
                  <a href={`https://www.${selectedSite?.host ?? "amazon.com"}/photos`} target="_blank" rel="noreferrer" className="text-link">
                    {selectedSite?.host ?? "amazon.com"}/photos <ExternalLink size={12} aria-hidden="true" />
                  </a>{" "}
                  using the account that owns the library.
                </li>
                <li>Open Developer Tools → Network, then reload the Photos page.</li>
                <li>
                  Select any request to <strong>{selectedSite?.host ?? "amazon.com"}</strong>, find the <strong>Cookie</strong> line under Request Headers, and copy its full value.
                </li>
                <li>Paste it above and connect. A copied browser cookie export (JSON) works too.</li>
              </ol>
            )}
          </div>

          <div className="callout callout--soft">
            <div className="callout-icon">
              <Check size={15} aria-hidden="true" />
            </div>
            <p>
              <strong>Use the account that owns the library.</strong> Family Vault items and albums that are merely shared with another account are not part of the library Homeward can read.
            </p>
          </div>

          {error && (
            <div className="callout callout--error" role="alert">
              <CircleAlert size={17} aria-hidden="true" />
              <p>{error}</p>
            </div>
          )}

          <div className="modal-actions">
            <p className="modal-privacy">
              <LockKeyhole size={13} aria-hidden="true" />
              Stored only on this server, never shown again, and never sent anywhere except Amazon.
            </p>
            <div className="modal-buttons">
              <button type="button" className="btn btn-ghost" onClick={onClose} disabled={submitting}>
                Cancel
              </button>
              <button type="submit" className="btn btn-primary" disabled={submitting || !cookies.trim()}>
                {submitting ? (
                  <>
                    <LoaderCircle size={16} className="spin" aria-hidden="true" /> Checking with Amazon…
                  </>
                ) : (
                  <>
                    Connect securely <ArrowUpRight size={16} aria-hidden="true" />
                  </>
                )}
              </button>
            </div>
          </div>
        </form>
      </div>
    </div>
  );
}
