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

type BrowserGuide = "chromium" | "firefox" | "safari";

function detectBrowser(): BrowserGuide {
  if (typeof navigator === "undefined") return "chromium";
  const userAgent = navigator.userAgent;
  if (/firefox\//i.test(userAgent)) return "firefox";
  if (/safari\//i.test(userAgent) && !/chrome|chromium|crios|edg|opr/i.test(userAgent)) return "safari";
  return "chromium";
}

const browserGuideLabels: { key: BrowserGuide; label: string }[] = [
  { key: "chromium", label: "Chrome, Edge & Brave" },
  { key: "firefox", label: "Firefox" },
  { key: "safari", label: "Safari" },
];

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
  const [guideBrowser, setGuideBrowser] = useState<BrowserGuide>("chromium");
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const dialogRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    setSite(existing?.site ?? sites[0]?.key ?? "com");
    setCookies("");
    setShowHelp(false);
    setGuideBrowser(detectBrowser());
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
      setError("Paste the Copy as cURL request or Cookie header from a signed-in Amazon Photos request.");
      textareaRef.current?.focus();
      return;
    }
    setSubmitting(true);
    setError(null);
    try {
      await onConnect(site, cookies);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not connect. Try again.");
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
          <span className="eyebrow">Amazon Photos connection</span>
          <h2 id="connect-title" className="modal-title">
            Connect Amazon Photos
          </h2>
          <p className="modal-copy">
            Homeward uses a signed-in browser session to count and download the library. It never sees your Amazon password.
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
                    {s.label} ({s.host})
                  </option>
                ))}
              </select>
              <ChevronDown size={16} aria-hidden="true" className="select-chevron" />
            </div>
            <p className="field-hint">
              Choose the marketplace that holds the library, which may differ from where you live.{" "}
              <a href="https://www.amazon.com/photos" target="_blank" rel="noreferrer" className="text-link">
                Open Amazon Photos <ExternalLink size={12} aria-hidden="true" />
              </a>
            </p>
          </div>

          <div className="field">
            <div className="field-label-row">
              <label htmlFor="connect-cookies" className="field-label">
                Amazon session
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
              placeholder="Paste Copy as cURL or Cookie header"
              rows={4}
              spellCheck={false}
              autoCapitalize="off"
              autoCorrect="off"
              autoComplete="off"
              disabled={submitting}
              aria-describedby="cookie-help"
            />
            <p className="field-hint" id="cookie-help">
              Paste the <strong>Copy as cURL</strong> request or <code>Cookie</code> header from a signed-in request to{" "}
              <strong>{selectedSite?.host ?? "amazon.com"}</strong>. A JSON cookie export works too.
            </p>
          </div>

          <div className={`help-panel ${showHelp ? "is-open" : ""}`}>
            <button type="button" className="help-toggle" onClick={() => setShowHelp((v) => !v)} aria-expanded={showHelp}>
              <span>How do I find my session?</span>
              <ChevronDown size={16} aria-hidden="true" className={showHelp ? "rotated" : ""} />
            </button>
            {showHelp && (
              <div className="browser-guide">
                <div className="segmented browser-guide-tabs" role="group" aria-label="Choose your browser">
                  {browserGuideLabels.map((item) => (
                    <button
                      key={item.key}
                      type="button"
                      className={guideBrowser === item.key ? "is-active" : undefined}
                      aria-pressed={guideBrowser === item.key}
                      aria-controls="browser-guide-steps"
                      onClick={() => setGuideBrowser(item.key)}
                    >
                      {item.label}
                    </button>
                  ))}
                </div>
                {guideBrowser === "chromium" && (
                  <ol className="help-steps" id="browser-guide-steps">
                    <li>
                      In a private window, sign in at{" "}
                      <a href={`https://www.${selectedSite?.host ?? "amazon.com"}/photos`} target="_blank" rel="noreferrer" className="text-link">
                        {selectedSite?.host ?? "amazon.com"}/photos <ExternalLink size={12} aria-hidden="true" />
                      </a>{" "}
                      with the account that owns the library, and stay on the Photos page.
                    </li>
                    <li>Press <strong>Option+Command+I</strong> on Mac or <strong>Ctrl+Shift+I</strong> on Windows/Linux to open Developer Tools, choose the <strong>Network</strong> tab, and reload the page.</li>
                    <li>Click any request to <strong>{selectedSite?.host ?? "amazon.com"}</strong> in the list.</li>
                    <li>
                      Right-click that request and choose <strong>Copy</strong> → <strong>Copy as cURL (bash)</strong>. (Or open <strong>Headers</strong> → <strong>Request Headers</strong> and copy the <strong>Cookie</strong> value.)
                    </li>
                    <li>Paste it above. Homeward finds the cookies inside the copied request.</li>
                  </ol>
                )}
                {guideBrowser === "firefox" && (
                  <ol className="help-steps" id="browser-guide-steps">
                    <li>
                      In a private window, sign in at{" "}
                      <a href={`https://www.${selectedSite?.host ?? "amazon.com"}/photos`} target="_blank" rel="noreferrer" className="text-link">
                        {selectedSite?.host ?? "amazon.com"}/photos <ExternalLink size={12} aria-hidden="true" />
                      </a>{" "}
                      with the account that owns the library, and stay on the Photos page.
                    </li>
                    <li>Press <strong>Option+Command+E</strong> on Mac or <strong>Ctrl+Shift+E</strong> on Windows/Linux to open the Network panel, and reload the page.</li>
                    <li>Click any request to <strong>{selectedSite?.host ?? "amazon.com"}</strong> in the list.</li>
                    <li>
                      Right-click that request and choose <strong>Copy</strong> → <strong>Copy as cURL</strong>. (Or copy the <strong>Cookie</strong> value from <strong>Headers</strong> → <strong>Request Headers</strong>.)
                    </li>
                    <li>Paste it above. Homeward finds the cookies inside the copied request.</li>
                  </ol>
                )}
                {guideBrowser === "safari" && (
                  <ol className="help-steps" id="browser-guide-steps">
                    <li>
                      Turn on developer tools once: <strong>Safari</strong> → <strong>Settings</strong> → <strong>Advanced</strong>, then select <strong>Show features for web developer tools</strong> (older versions: <strong>Show Develop menu in menu bar</strong>).
                    </li>
                    <li>
                      In a private window, sign in at{" "}
                      <a href={`https://www.${selectedSite?.host ?? "amazon.com"}/photos`} target="_blank" rel="noreferrer" className="text-link">
                        {selectedSite?.host ?? "amazon.com"}/photos <ExternalLink size={12} aria-hidden="true" />
                      </a>{" "}
                      with the account that owns the library, and stay on the Photos page.
                    </li>
                    <li>Choose <strong>Develop</strong> → <strong>Show Web Inspector</strong> (<strong>Option+Command+I</strong>), open the <strong>Network</strong> tab, and reload the page.</li>
                    <li>
                      Select any request to <strong>{selectedSite?.host ?? "amazon.com"}</strong>, then right-click it and choose <strong>Copy as cURL</strong> (or copy the <strong>Cookie</strong> value from the Headers pane).
                    </li>
                    <li>Paste it above. Homeward finds the cookies inside the copied request.</li>
                  </ol>
                )}
                <p className="help-note">
                  Amazon marks its sign-in cookie as <code>HttpOnly</code>, so bookmarklets and browser scripts cannot read it. Copy as cURL captures the request header instead.
                </p>
              </div>
            )}
          </div>

          <div className="callout callout--soft">
            <div className="callout-icon">
              <Check size={15} aria-hidden="true" />
            </div>
            <p>
              <strong>Use the account that owns the library.</strong> Homeward cannot read Family Vault items or albums shared from another account.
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
              Stored only on this server, never shown again, and sent only to Amazon.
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
                    Connect <ArrowUpRight size={16} aria-hidden="true" />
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
