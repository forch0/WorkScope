// Brand mark — identical to public/favicon.svg: gradient rounded square,
// two streams converging into a single dot.
export function LogoMark({ size = 20 }: { size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 32 32"
      aria-hidden="true"
      className="shrink-0"
    >
      <defs>
        <linearGradient id="wsg" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#4CC9F0" />
          <stop offset="1" stopColor="#3DDC97" />
        </linearGradient>
      </defs>
      <rect width="32" height="32" rx="7" fill="url(#wsg)" />
      <path
        d="M5 9c6 0 8 5.2 10.5 6.6"
        fill="none"
        stroke="#04121a"
        strokeWidth="2.6"
        strokeLinecap="round"
        strokeOpacity="0.8"
      />
      <path
        d="M5 23c6 0 8-5.2 10.5-6.6"
        fill="none"
        stroke="#04121a"
        strokeWidth="2.6"
        strokeLinecap="round"
        strokeOpacity="0.8"
      />
      <circle cx="20" cy="16" r="3.4" fill="#04121a" />
    </svg>
  );
}

export function Logo({
  size = 20,
  wordmark = true,
  className,
}: {
  size?: number;
  wordmark?: boolean;
  className?: string;
}) {
  return (
    <span className={`inline-flex items-center gap-2 ${className ?? ""}`}>
      <LogoMark size={size} />
      {wordmark && (
        <span className="font-semibold tracking-tight">WorkScope</span>
      )}
    </span>
  );
}
