export function LogoMark({ size = 38 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 40 40" fill="none" aria-hidden="true" className="logo-mark">
      <rect width="40" height="40" rx="11" fill="#F3EEE4" />
      <rect x="8.5" y="10" width="23" height="20" rx="4.5" fill="#FCFAF5" stroke="#17372B" strokeWidth="1.6" />
      <circle cx="15.6" cy="16.4" r="2.7" fill="#E45C36" />
      <path d="M9.8 27.2L16.2 21.4L20.8 25.2L24.6 21.8L30.2 27.2H9.8Z" fill="#2F7A58" />
      <path d="M27.5 6.7C30.3 8.1 31 11.2 29.2 13.2" stroke="#E45C36" strokeWidth="1.8" strokeLinecap="round" />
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
