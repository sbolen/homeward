import type { ReactNode } from "react";

export type PillTone = "neutral" | "accent" | "success" | "warn" | "danger" | "navy" | "info";

export function Pill({ tone = "neutral", dot = false, children, className = "" }: { tone?: PillTone; dot?: boolean; children: ReactNode; className?: string }) {
  return (
    <span className={`pill pill--${tone} ${className}`}>
      {dot && <span className="pill-dot" aria-hidden="true" />}
      {children}
    </span>
  );
}

export function ProgressBar({ value, tone = "accent", thin = false, animated = false, label = "Progress" }: { value: number; tone?: "accent" | "success" | "navy" | "warn"; thin?: boolean; animated?: boolean; label?: string }) {
  const clamped = Math.max(0, Math.min(100, Number.isFinite(value) ? value : 0));
  return (
    <div
      className={`progress ${thin ? "progress--thin" : ""} ${animated ? "is-animated" : ""}`}
      role="progressbar"
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={Math.round(clamped)}
      aria-label={label}
    >
      <div className={`progress-fill progress-fill--${tone}`} style={{ width: `${clamped}%` }} />
    </div>
  );
}

export function ProgressRing({
  value,
  size = 108,
  stroke = 9,
  tone = "accent",
  children,
  ariaLabel,
}: {
  value: number;
  size?: number;
  stroke?: number;
  tone?: "accent" | "success" | "navy" | "warn";
  children?: ReactNode;
  ariaLabel?: string;
}) {
  const clamped = Math.max(0, Math.min(100, Number.isFinite(value) ? value : 0));
  const r = (size - stroke) / 2;
  const c = 2 * Math.PI * r;
  const dash = (clamped / 100) * c;
  return (
    <div className={`ring ring--${tone}`} style={{ width: size, height: size }} role="img" aria-label={ariaLabel ?? `${Math.round(clamped)} percent complete`}>
      <svg width={size} height={size} viewBox={`0 0 ${size} ${size}`} aria-hidden="true">
        <circle cx={size / 2} cy={size / 2} r={r} fill="none" stroke="currentColor" strokeOpacity="0.13" strokeWidth={stroke} />
        <circle
          cx={size / 2}
          cy={size / 2}
          r={r}
          fill="none"
          stroke="currentColor"
          strokeWidth={stroke}
          strokeLinecap="round"
          strokeDasharray={`${dash} ${c - dash}`}
          transform={`rotate(-90 ${size / 2} ${size / 2})`}
          className="ring-value"
        />
      </svg>
      <div className="ring-label">{children ?? <span className="ring-percent">{Math.round(clamped)}%</span>}</div>
    </div>
  );
}

export function Spinner({ size = 16 }: { size?: number }) {
  return <span className="spinner" style={{ width: size, height: size }} aria-hidden="true" />;
}
