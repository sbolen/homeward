const sacredGeometryLines = [
  "M20 7.4 L30.91 13.7 L30.91 26.3 L20 32.6 L9.09 26.3 L9.09 13.7 Z",
  "M20 7.4 L14.54 10.55 L20 13.7 L25.46 10.55 Z",
  "M20 32.6 L14.54 29.45 L20 26.3 L25.46 29.45 Z",
  "M9.09 20 L14.54 16.85 L20 20 L14.54 23.15 Z",
  "M20 20 L25.46 16.85 L30.91 20 L25.46 23.15 Z",
  "M14.54 10.55 L14.54 16.85",
  "M14.54 23.15 L14.54 29.45",
  "M25.46 10.55 L25.46 16.85",
  "M25.46 23.15 L25.46 29.45",
  "M20 13.7 L20 26.3",
].join(" ");

export function LogoMark({ size = 38 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 40 40" fill="none" aria-hidden="true" className="logo-mark">
      <rect width="40" height="40" rx="11" fill="#F3EEE4" />
      <path d="M20 7.4 L14.54 10.55 L20 13.7 L25.46 10.55 Z" fill="#F9DDD0" />
      <path d="M20 32.6 L14.54 29.45 L20 26.3 L25.46 29.45 Z" fill="#F7E8CD" />
      <path d="M9.09 20 L14.54 16.85 L20 20 L14.54 23.15 Z" fill="#E3EEE5" />
      <path d="M20 20 L25.46 16.85 L30.91 20 L25.46 23.15 Z" fill="#E3EEE5" />
      <path d={sacredGeometryLines} stroke="#17372B" strokeWidth="1.35" strokeLinejoin="round" strokeLinecap="round" />
      <circle cx="20" cy="20" r="2" fill="#E45C36" />
    </svg>
  );
}

export function Wordmark({ compact = false }: { compact?: boolean }) {
  return (
    <span className="wordmark">
      <LogoMark size={compact ? 32 : 38} />
      <span className="wordmark-text">
        <span className="wordmark-name">Homeward</span>
        {!compact && <span className="wordmark-sub">Photos, brought home</span>}
      </span>
    </span>
  );
}
