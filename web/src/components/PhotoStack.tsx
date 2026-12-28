import { Check, ShieldCheck } from "lucide-react";

/**
 * The hero illustration: three gently tilted instant-photo prints, each with
 * a small original landscape drawn in SVG. Purely decorative.
 */
export function PhotoStack() {
  return (
    <div className="photo-stack" aria-hidden="true">
      <div className="photo-halo" />
      <svg className="photo-scribble" viewBox="0 0 470 430" fill="none">
        <path
          d="M60 88C25 56 61 21 97 43C132 64 93 107 55 84"
          stroke="#E8590C"
          strokeWidth="2"
          strokeLinecap="round"
          strokeDasharray="2 8"
        />
        <path d="M407 318C444 289 449 339 414 349C389 356 377 335 391 319" stroke="#14436B" strokeWidth="2" strokeLinecap="round" strokeDasharray="2 8" />
      </svg>

      <div className="photo-card photo-card--back">
        <div className="photo-art photo-art--back">
          <svg viewBox="0 0 220 230" preserveAspectRatio="xMidYMid slice">
            <defs>
              <linearGradient id="sky-back" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0" stopColor="#dbe6df" />
                <stop offset="1" stopColor="#f4dfbf" />
              </linearGradient>
            </defs>
            <rect width="220" height="230" fill="url(#sky-back)" />
            <circle cx="166" cy="62" r="27" fill="#f4b35f" opacity="0.9" />
            <path d="M0 165C45 120 82 126 120 150C160 176 192 140 220 132V230H0V165Z" fill="#74927d" />
            <path d="M0 192C50 160 105 182 145 192C176 200 199 190 220 180V230H0V192Z" fill="#2f4f40" />
          </svg>
        </div>
      </div>

      <div className="photo-card photo-card--right">
        <div className="photo-art photo-art--right">
          <svg viewBox="0 0 220 230" preserveAspectRatio="xMidYMid slice">
            <defs>
              <linearGradient id="sky-right" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0" stopColor="#f7d8b6" />
                <stop offset="1" stopColor="#f09b72" />
              </linearGradient>
              <linearGradient id="sea-right" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0" stopColor="#6ca2a0" />
                <stop offset="1" stopColor="#2c5a59" />
              </linearGradient>
            </defs>
            <rect width="220" height="230" fill="url(#sky-right)" />
            <circle cx="150" cy="74" r="31" fill="#fbe6c4" />
            <path d="M0 136C38 122 70 128 110 138C150 148 190 128 220 118V230H0V136Z" fill="url(#sea-right)" />
            <path d="M48 148C70 143 92 146 110 151" stroke="#f6e8d2" strokeWidth="3" strokeLinecap="round" opacity="0.8" />
            <path d="M126 162C148 156 168 159 188 164" stroke="#f6e8d2" strokeWidth="3" strokeLinecap="round" opacity="0.55" />
            <path d="M0 190C42 174 88 181 118 199C140 212 182 208 220 192V230H0V190Z" fill="#e9c79d" />
          </svg>
        </div>
        <div className="photo-caption">
          <span>the coast</span>
          <span>’22</span>
        </div>
      </div>

      <div className="photo-card photo-card--left">
        <div className="photo-art photo-art--left">
          <svg viewBox="0 0 220 230" preserveAspectRatio="xMidYMid slice">
            <defs>
              <linearGradient id="sky-left" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0" stopColor="#bfd5d8" />
                <stop offset="1" stopColor="#edf0e4" />
              </linearGradient>
            </defs>
            <rect width="220" height="230" fill="url(#sky-left)" />
            <circle cx="62" cy="58" r="21" fill="#f6d38c" />
            <path d="M-10 158L50 82L92 130L130 90L230 162V230H-10V158Z" fill="#5d7f7f" />
            <path d="M12 146L50 98L76 130L56 146H12Z" fill="#f6efe2" opacity="0.85" />
            <path d="M112 118L130 100L154 124L128 118Z" fill="#f6efe2" opacity="0.7" />
            <path d="M0 165C42 150 92 152 128 168C164 184 197 170 220 160V230H0V165Z" fill="#24493f" />
            <path d="M30 184C54 176 78 178 100 188C80 198 48 198 30 184Z" fill="#9dbfb0" opacity="0.7" />
          </svg>
        </div>
        <div className="photo-caption">
          <span>lake day</span>
          <span>’23</span>
        </div>
      </div>

      <div className="photo-card photo-card--front">
        <div className="photo-art photo-art--front">
          <svg viewBox="0 0 240 250" preserveAspectRatio="xMidYMid slice">
            <defs>
              <linearGradient id="sky-front" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0" stopColor="#f9d4a2" />
                <stop offset="0.55" stopColor="#f2a06e" />
                <stop offset="1" stopColor="#e27a54" />
              </linearGradient>
              <linearGradient id="dune-front" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0" stopColor="#c86c45" />
                <stop offset="1" stopColor="#8d3c2a" />
              </linearGradient>
            </defs>
            <rect width="240" height="250" fill="url(#sky-front)" />
            <circle cx="166" cy="80" r="38" fill="#fdeccd" />
            <path d="M0 178C40 150 82 146 128 162C172 178 206 162 240 148V250H0V178Z" fill="#b55638" />
            <path d="M0 202C48 180 102 190 142 206C178 220 212 212 240 198V250H0V202Z" fill="url(#dune-front)" />
            <path d="M18 214C34 176 58 158 74 160C92 162 98 190 112 220" stroke="#5b3025" strokeWidth="7" strokeLinecap="round" fill="none" />
            <path d="M0 232C48 218 96 222 142 236C180 247 212 238 240 228V250H0V232Z" fill="#40271f" />
            <path d="M184 56C190 50 196 50 202 56M190 46C194 42 199 43 203 47" stroke="#8b4b36" strokeWidth="2" strokeLinecap="round" fill="none" />
          </svg>
        </div>
        <div className="photo-caption photo-caption--front">
          <span>somewhere warm</span>
          <span>’24</span>
        </div>
      </div>

      <div className="float-chip float-chip--top">
        <span className="float-chip-icon">
          <ShieldCheck size={17} strokeWidth={2} />
        </span>
        <span>
          <strong>Original bytes</strong>
          <small>No recompression</small>
        </span>
      </div>
      <div className="float-chip float-chip--bottom">
        <span className="float-chip-icon float-chip-icon--green">
          <Check size={17} strokeWidth={2.4} />
        </span>
        <span>
          <strong>Checked before naming</strong>
          <small>Size and MD5 when reported</small>
        </span>
      </div>
    </div>
  );
}
