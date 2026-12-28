import { useCallback, useEffect, useRef, useState } from "react";
import { CircleAlert, Info, X } from "lucide-react";
import { api, ApiError } from "./api";
import { ConnectDialog } from "./components/ConnectDialog";
import { Wordmark } from "./components/Logo";
import { Sidebar } from "./components/Sidebar";
import { Activity } from "./pages/Activity";
import { Library } from "./pages/Library";
import { Overview } from "./pages/Overview";
import { Settings } from "./pages/Settings";
import type { PageKey, StateResponse } from "./types";
import type { RunAction, ToastTone } from "./props";

const PAGES: PageKey[] = ["overview", "library", "activity", "settings"];

function pageFromHash(): PageKey {
  const raw = window.location.hash.replace(/^#\/?/, "").split("?")[0];
  return (PAGES as string[]).includes(raw) ? (raw as PageKey) : "overview";
}

interface Toast {
  id: number;
  message: string;
  tone: ToastTone;
}

export function App() {
  const [state, setState] = useState<StateResponse | null>(null);
  const [offline, setOffline] = useState<string | null>(null);
  const [authExpired, setAuthExpired] = useState(false);
  const [page, setPage] = useState<PageKey>(() => pageFromHash());
  const [busy, setBusy] = useState<string | null>(null);
  const [connectOpen, setConnectOpen] = useState(false);
  const [toasts, setToasts] = useState<Toast[]>([]);
  const busyRef = useRef<string | null>(null);
  const toastId = useRef(0);

  useEffect(() => {
    const onHash = () => setPage(pageFromHash());
    window.addEventListener("hashchange", onHash);
    return () => window.removeEventListener("hashchange", onHash);
  }, []);

  useEffect(() => {
    window.scrollTo(0, 0);
  }, [page]);

  useEffect(() => {
    let canceled = false;
    let timer = 0;
    const loop = async () => {
      try {
        const next = await api.state();
        if (canceled) return;
        setState(next);
        setOffline(null);
        const active = next.catalog.scanning || next.download.status === "downloading";
        timer = window.setTimeout(loop, active ? 700 : 2200);
      } catch (err) {
        if (canceled) return;
        if (err instanceof ApiError && err.status === 401) {
          setAuthExpired(true);
          setState(null);
          setOffline(null);
          return;
        }
        setOffline(err instanceof Error ? err.message : "Cannot reach the Homeward server.");
        timer = window.setTimeout(loop, 3000);
      }
    };
    void loop();
    return () => {
      canceled = true;
      window.clearTimeout(timer);
    };
  }, []);

  const notify = useCallback((message: string, tone: ToastTone = "info") => {
    const id = ++toastId.current;
    setToasts((current) => [...current.slice(-2), { id, message, tone }]);
    window.setTimeout(() => {
      setToasts((current) => current.filter((toast) => toast.id !== id));
    }, tone === "error" ? 6500 : 4200);
  }, []);

  const dismissToast = useCallback((id: number) => {
    setToasts((current) => current.filter((toast) => toast.id !== id));
  }, []);

  const run: RunAction = useCallback(
    async (key, fn) => {
      if (busyRef.current) return false;
      busyRef.current = key;
      setBusy(key);
      try {
        const next = await fn();
        setState(next);
        return true;
      } catch (err) {
        notify(err instanceof Error ? err.message : "Something went wrong. Please try again.", "error");
        return false;
      } finally {
        busyRef.current = null;
        setBusy(null);
      }
    },
    [notify],
  );

  const openConnect = useCallback(() => setConnectOpen(true), []);

  const handleConnect = useCallback(
    async (site: string, cookies: string) => {
      const next = await api.connect(site, cookies);
      setState(next);
      setOffline(null);
      setConnectOpen(false);
      notify("Connected. The session is stored only on this server.", "success");
      if (window.location.hash !== "#/overview") {
        window.location.hash = "#/overview";
      }
    },
    [notify],
  );

  if (!state) {
    return <BootScreen error={offline} authExpired={authExpired} />;
  }

  const pageProps = {
    state,
    busy,
    run,
    openConnect,
    notify,
  };

  return (
    <>
      <a className="skip-link" href="#main-content">
        Skip to content
      </a>
      <div className="app-shell">
        <Sidebar page={page} state={state} onConnect={openConnect} />

        <div className="main-wrap">
          <header className="mobile-header">
            <a className="mobile-brand" href="#/overview" aria-label="Homeward overview">
              <Wordmark compact />
            </a>
            {state.connection.connected ? (
              <a className="mobile-status" href="#/settings">
                <span className="status-dot is-on" aria-hidden="true" /> {state.connection.host}
              </a>
            ) : (
              <button type="button" className="btn btn-primary btn-small" onClick={openConnect}>
                Connect
              </button>
            )}
          </header>

          {offline && (
            <div className="offline-banner" role="status">
              <CircleAlert size={15} aria-hidden="true" />
              <span>{offline} Retrying…</span>
            </div>
          )}

          <main className="main" id="main-content">
            {page === "overview" && <Overview {...pageProps} />}
            {page === "library" && <Library {...pageProps} />}
            {page === "activity" && <Activity {...pageProps} />}
            {page === "settings" && <Settings {...pageProps} />}
          </main>
        </div>
      </div>

      <ConnectDialog
        open={connectOpen}
        sites={state.sites}
        existing={state.connection}
        onClose={() => setConnectOpen(false)}
        onConnect={handleConnect}
      />

      <div className="toast-stack" aria-live="polite" aria-atomic="false">
        {toasts.map((toast) => (
          <div key={toast.id} className={`toast toast--${toast.tone}`} role={toast.tone === "error" ? "alert" : "status"}>
            <span className="toast-icon" aria-hidden="true">
              {toast.tone === "error" ? <CircleAlert size={17} /> : toast.tone === "success" ? <Info size={17} /> : <Info size={17} />}
            </span>
            <span className="toast-message">{toast.message}</span>
            <button type="button" className="toast-close" onClick={() => dismissToast(toast.id)} aria-label="Dismiss notification">
              <X size={15} aria-hidden="true" />
            </button>
          </div>
        ))}
      </div>
    </>
  );
}

function BootScreen({ error, authExpired = false }: { error: string | null; authExpired?: boolean }) {
  return (
    <div className="boot-screen">
      <div className="boot-card">
        <Wordmark />
        {authExpired ? (
          <>
            <h1 className="boot-title">Please sign in again.</h1>
            <p className="boot-copy">Your browser session ended or authentication is required.</p>
            <button type="button" className="btn btn-primary" onClick={() => window.location.reload()}>
              Sign in
            </button>
          </>
        ) : error ? (
          <>
            <h1 className="boot-title">The archive door is stuck.</h1>
            <p className="boot-copy">{error}</p>
            <button type="button" className="btn btn-primary" onClick={() => window.location.reload()}>
              Try again
            </button>
          </>
        ) : (
          <>
            <div className="boot-loader" aria-hidden="true">
              <span />
              <span />
              <span />
            </div>
            <p className="boot-copy">Opening the archive…</p>
          </>
        )}
      </div>
    </div>
  );
}
