import {
  forwardRef,
  useEffect,
  type ButtonHTMLAttributes,
  type HTMLAttributes,
  type InputHTMLAttributes,
  type ReactNode,
  type TextareaHTMLAttributes,
} from "react";
import { createPortal } from "react-dom";
import { X } from "lucide-react";

function cx(...parts: Array<string | false | undefined>) {
  return parts.filter(Boolean).join(" ");
}

/* ---------- Button ---------- */

type ButtonVariant = "primary" | "secondary" | "ghost" | "danger";

const BTN_VARIANTS: Record<ButtonVariant, string> = {
  primary:
    "bg-accent text-[#04121a] font-medium hover:brightness-110 active:scale-[0.98]",
  secondary:
    "bg-surface-2 text-fg border border-line hover:bg-surface-3 active:scale-[0.98]",
  ghost: "text-fg-2 hover:bg-surface-2 hover:text-fg active:scale-[0.98]",
  danger:
    "bg-danger/15 text-danger border border-danger/30 hover:bg-danger/25 active:scale-[0.98]",
};

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;
  size?: "sm" | "md";
}

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(
  function Button({ variant = "primary", size = "md", className, ...rest }, ref) {
    return (
      <button
        ref={ref}
        className={cx(
          "inline-flex items-center justify-center gap-2 rounded-md transition-all duration-150 disabled:pointer-events-none disabled:opacity-50",
          size === "sm" ? "px-2.5 py-1 text-sm" : "px-4 py-2 text-sm",
          BTN_VARIANTS[variant],
          className,
        )}
        {...rest}
      />
    );
  },
);

/* ---------- Card ---------- */

export function Card({
  className,
  ...rest
}: HTMLAttributes<HTMLDivElement>) {
  return (
    <div
      className={cx(
        "rounded-[10px] border border-line bg-surface text-fg",
        className,
      )}
      {...rest}
    />
  );
}

export function CardHeader({
  title,
  description,
  actions,
  className,
}: {
  title: ReactNode;
  description?: ReactNode;
  actions?: ReactNode;
  className?: string;
}) {
  return (
    <div className={cx("flex items-start justify-between gap-4 p-4 pb-0", className)}>
      <div>
        <h3 className="font-semibold tracking-tight">{title}</h3>
        {description && <p className="mt-0.5 text-sm text-fg-2">{description}</p>}
      </div>
      {actions}
    </div>
  );
}

export function CardBody({ className, ...rest }: HTMLAttributes<HTMLDivElement>) {
  return <div className={cx("p-4", className)} {...rest} />;
}

/* ---------- Form fields ---------- */

const FIELD =
  "w-full rounded-md border border-line bg-surface-2 px-3 py-2 text-sm text-fg placeholder:text-fg-3 transition-colors hover:border-line-strong focus:border-line-strong focus:outline-none";

export const Input = forwardRef<HTMLInputElement, InputHTMLAttributes<HTMLInputElement>>(
  function Input({ className, ...rest }, ref) {
    return <input ref={ref} className={cx(FIELD, className)} {...rest} />;
  },
);

export const Textarea = forwardRef<
  HTMLTextAreaElement,
  TextareaHTMLAttributes<HTMLTextAreaElement>
>(function Textarea({ className, ...rest }, ref) {
  return <textarea ref={ref} className={cx(FIELD, className)} {...rest} />;
});

export function Field({
  label,
  error,
  children,
  htmlFor,
}: {
  label: string;
  error?: string;
  children: ReactNode;
  htmlFor?: string;
}) {
  return (
    <div className="space-y-1">
      <label htmlFor={htmlFor} className="text-sm font-medium text-fg">
        {label}
      </label>
      {children}
      {error && <p className="text-xs text-danger">{error}</p>}
    </div>
  );
}

/* ---------- Status language ---------- */

type Tone = "insight" | "people" | "systems" | "warn" | "danger" | "neutral";

const TONES: Record<Tone, string> = {
  insight: "text-insight border-insight/40 bg-insight/10",
  people: "text-people border-people/40 bg-people/10",
  systems: "text-systems border-systems/40 bg-systems/10",
  warn: "text-warn border-warn/40 bg-warn/10",
  danger: "text-danger border-danger/40 bg-danger/10",
  neutral: "text-fg-2 border-line bg-surface-2",
};

export function StatusPill({
  tone = "neutral",
  label,
  pulse,
  className,
}: {
  tone?: Tone;
  label: ReactNode;
  pulse?: boolean;
  className?: string;
}) {
  return (
    <span
      className={cx(
        "inline-flex items-center rounded-full border px-2 py-0.5 text-xs font-medium",
        TONES[tone],
        className,
      )}
    >
      <span
        className={cx("mr-1.5 inline-block size-1.5 rounded-full bg-current", pulse && "animate-pulse")}
        aria-hidden
      />
      {label}
    </span>
  );
}

// Maps common API status strings to a tone — colour is always paired
// with the text label, never the only signal.
export function statusTone(status: string): Tone {
  const s = status.toLowerCase();
  if (["completed", "active", "resolved", "success", "matched", "open"].includes(s))
    return "insight";
  if (["running", "pending", "queued", "in_progress", "in progress", "auto_matched"].includes(s))
    return "people";
  if (["review", "ambiguous", "warning", "needs_review"].includes(s))
    return "warn";
  if (["failed", "error", "conflict", "rejected"].includes(s)) return "danger";
  return "neutral";
}

/* ---------- Page chrome ---------- */

export function PageHeader({
  title,
  description,
  actions,
}: {
  title: ReactNode;
  description?: ReactNode;
  actions?: ReactNode;
}) {
  return (
    <header className="flex flex-wrap items-start justify-between gap-4">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
        {description && <p className="mt-1 text-sm text-fg-2">{description}</p>}
      </div>
      {actions && <div className="flex items-center gap-2">{actions}</div>}
    </header>
  );
}

export function SectionHead({
  index,
  eyebrow,
  title,
  lead,
  className,
}: {
  index?: string;
  eyebrow: string;
  title: ReactNode;
  lead?: ReactNode;
  className?: string;
}) {
  return (
    <div className={cx("mb-12 max-w-2xl", className)}>
      <p className="mb-3 font-mono text-xs uppercase tracking-[0.2em] text-fg-3">
        {index ? `${index} / ` : ""}
        {eyebrow}
      </p>
      <h2 className="text-3xl font-semibold tracking-tight text-fg md:text-4xl">
        {title}
      </h2>
      {lead && <p className="mt-3 text-fg-2">{lead}</p>}
    </div>
  );
}

/* ---------- Hairline-separated stat pair ---------- */

export function Stat({
  label,
  value,
  tone,
}: {
  label: string;
  value: ReactNode;
  tone?: "people" | "systems" | "insight" | "warn" | "danger";
}) {
  return (
    <div className="border-l-2 border-line pl-3" style={tone ? { borderColor: `var(--${tone})` } : undefined}>
      <p className="font-mono text-2xl font-semibold tabular-nums" style={tone ? { color: `var(--${tone})` } : undefined}>
        {value}
      </p>
      <p className="mt-0.5 text-xs text-fg-3">{label}</p>
    </div>
  );
}

/* ---------- Drawer ---------- */

export function Drawer({
  open,
  onClose,
  title,
  children,
  width = "max-w-md",
}: {
  open: boolean;
  onClose: () => void;
  title: ReactNode;
  children: ReactNode;
  width?: string;
}) {
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [open, onClose]);

  if (!open) return null;
  return createPortal(
    <div className="fixed inset-0 z-50" role="dialog" aria-modal="true">
      <div
        className="absolute inset-0 bg-bg/70 backdrop-blur-sm"
        onClick={onClose}
        aria-hidden
      />
      <div
        className={`absolute inset-y-0 right-0 w-full ${width} overflow-y-auto border-l border-line bg-surface shadow-2xl`}
        style={{ animation: "drawer-in 0.3s var(--ease-settle)" }}
      >
        <div className="sticky top-0 flex items-center justify-between border-b border-line bg-surface px-5 py-4">
          <h2 className="font-semibold tracking-tight">{title}</h2>
          <button
            onClick={onClose}
            aria-label="Close"
            className="rounded-md p-1 text-fg-2 hover:bg-surface-2 hover:text-fg"
          >
            <X className="size-4" />
          </button>
        </div>
        <div className="p-5">{children}</div>
      </div>
    </div>,
    document.body,
  );
}

/* ---------- Modal ---------- */

export function Modal({
  open,
  onClose,
  title,
  children,
}: {
  open: boolean;
  onClose: () => void;
  title: ReactNode;
  children: ReactNode;
}) {
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [open, onClose]);

  if (!open) return null;
  return createPortal(
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4" role="dialog" aria-modal="true">
      <div
        className="absolute inset-0 bg-bg/70 backdrop-blur-sm"
        onClick={onClose}
        aria-hidden
      />
      <div
        className="relative w-full max-w-md rounded-[10px] border border-line bg-surface shadow-2xl"
        style={{ animation: "modal-in 0.25s var(--ease-settle)" }}
      >
        <div className="flex items-center justify-between border-b border-line px-5 py-4">
          <h2 className="font-semibold tracking-tight">{title}</h2>
          <button
            onClick={onClose}
            aria-label="Close"
            className="rounded-md p-1 text-fg-2 hover:bg-surface-2 hover:text-fg"
          >
            <X className="size-4" />
          </button>
        </div>
        <div className="p-5">{children}</div>
      </div>
    </div>,
    document.body,
  );
}
