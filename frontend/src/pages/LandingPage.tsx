import { Link } from "react-router-dom";
import {
  ArrowRight,
  Bot,
  Boxes,
  Database,
  Fingerprint,
  GitMerge,
  KeyRound,
  Layers,
  Lock,
  Moon,
  ScanLine,
  Search,
  ShieldCheck,
  Sun,
  Timer,
  Users,
} from "lucide-react";
import { ParticleField } from "../landing/ParticleField";
import { CountUp } from "../landing/CountUp";
import { useReveal } from "../landing/useReveal";
import { useTheme } from "../lib/theme";
import { useAuth } from "../lib/auth";
import { SectionHead } from "../components/ui";

/* ---------------------------------- nav ---------------------------------- */

function LandingNav() {
  const { resolved, toggle } = useTheme();
  const { user } = useAuth();
  return (
    <header className="fixed inset-x-0 top-0 z-40 border-b border-line bg-bg/75 backdrop-blur">
      <div className="mx-auto flex h-14 max-w-6xl items-center justify-between px-6">
        <Link to="/" className="flex items-center gap-2">
          <span className="brand-gradient inline-block size-5 rounded-[5px]" aria-hidden />
          <span className="font-semibold tracking-tight">WorkScope</span>
        </Link>
        <nav className="hidden items-center gap-6 text-sm text-fg-2 md:flex" aria-label="Sections">
          <a href="#loop" className="transition-colors hover:text-fg">The loop</a>
          <a href="#capabilities" className="transition-colors hover:text-fg">Capabilities</a>
          <a href="#pipeline" className="transition-colors hover:text-fg">Pipeline</a>
          <a href="#proof" className="transition-colors hover:text-fg">Proof</a>
        </nav>
        <div className="flex items-center gap-2">
          <button
            onClick={toggle}
            aria-label={resolved === "dark" ? "Switch to light theme" : "Switch to dark theme"}
            className="rounded-md p-2 text-fg-2 transition-colors hover:bg-surface-2 hover:text-fg"
          >
            {resolved === "dark" ? <Sun className="size-4" /> : <Moon className="size-4" />}
          </button>
          {user ? (
            <Link
              to="/app"
              className="rounded-md bg-accent px-4 py-2 text-sm font-medium text-[#04121a] transition-all hover:brightness-110 active:scale-[0.98]"
            >
              Open the app
            </Link>
          ) : (
            <Link
              to="/login"
              className="rounded-md bg-accent px-4 py-2 text-sm font-medium text-[#04121a] transition-all hover:brightness-110 active:scale-[0.98]"
            >
              Sign in
            </Link>
          )}
        </div>
      </div>
    </header>
  );
}

/* ---------------------------------- hero ---------------------------------- */

function Hero() {
  return (
    <section className="grain relative overflow-hidden pt-14">
      <div className="absolute inset-0">
        <ParticleField />
      </div>
      <div className="scrim absolute inset-0" aria-hidden />
      <div className="relative mx-auto max-w-6xl px-6 pb-28 pt-24 md:pt-32">
        <p className="reveal mb-6 inline-flex items-center gap-2 rounded-full border border-line bg-surface px-3 py-1 font-mono text-xs uppercase tracking-[0.2em] text-fg-2">
          <span className="pulse-dot text-insight" aria-hidden />
          Workforce intelligence
        </p>
        <h1
          className="reveal max-w-3xl text-5xl font-semibold leading-[1.05] tracking-tight md:text-6xl"
          style={{ "--reveal-delay": "80ms" } as React.CSSProperties}
        >
          Your people and your systems,
          <br />
          <span className="text-gradient">converged.</span>
        </h1>
        <p
          className="reveal mt-6 max-w-xl text-lg text-fg-2"
          style={{ "--reveal-delay": "160ms" } as React.CSSProperties}
        >
          WorkScope ingests GitHub, Jira, GitLab and CSV exports into one
          canonical model — then answers questions about how your
          organisation runs, with evidence attached.
        </p>
        <div
          className="reveal mt-8 flex flex-wrap items-center gap-3"
          style={{ "--reveal-delay": "240ms" } as React.CSSProperties}
        >
          <Link
            to="/login"
            className="inline-flex items-center gap-2 rounded-md bg-accent px-5 py-2.5 text-sm font-medium text-[#04121a] transition-all hover:brightness-110 active:scale-[0.98]"
          >
            Open the demo
            <ArrowRight className="size-4" aria-hidden />
          </Link>
          <a
            href="#loop"
            className="rounded-md border border-line bg-surface px-5 py-2.5 text-sm text-fg transition-all hover:bg-surface-2 active:scale-[0.98]"
          >
            See how it works
          </a>
        </div>
        <dl
          className="reveal mt-16 grid max-w-2xl grid-cols-2 gap-6 border-t border-line pt-6 sm:grid-cols-4"
          style={{ "--reveal-delay": "320ms" } as React.CSSProperties}
        >
          {[
            { v: 4, suffix: "", label: "data connectors" },
            { v: 5, suffix: "", label: "canonical domains" },
            { v: 17, suffix: "/17", label: "golden eval cases" },
            { v: 14, suffix: "ms", label: "analytics p95" },
          ].map((s) => (
            <div key={s.label}>
              <dt className="sr-only">{s.label}</dt>
              <dd className="font-mono text-2xl font-semibold tabular-nums text-fg">
                <CountUp value={s.v} suffix={s.suffix} />
              </dd>
              <dd className="mt-1 text-xs text-fg-3">{s.label}</dd>
            </div>
          ))}
        </dl>
      </div>
    </section>
  );
}

/* ------------------------------ 01 / the loop ------------------------------ */

const LOOP_STEPS = [
  { icon: Boxes, title: "Connect", body: "GitHub, Jira, GitLab or a CSV export — credentials encrypted at rest." },
  { icon: ScanLine, title: "Ingest", body: "A Postgres job queue drives syncs — claimed with SKIP LOCKED, retried with backoff." },
  { icon: Layers, title: "Canonicalise", body: "Raw payloads normalise into members, work items, requests and transitions." },
  { icon: GitMerge, title: "Resolve", body: "Identities match across sources — auto-linked or queued for review." },
  { icon: Bot, title: "Answer", body: "Metrics serve dashboards; the AI answers with evidence or refuses honestly." },
];

function TheLoop() {
  return (
    <section id="loop" className="bg-band py-28">
      <div className="mx-auto max-w-6xl px-6">
        <SectionHead
          index="01"
          eyebrow="the loop"
          title="From source systems to a straight answer"
          lead="Five stages, one direction. Raw data only ever moves toward the canonical model — never sideways."
        />
        <ol className="relative grid gap-8 md:grid-cols-5 md:gap-4">
          <div
            className="absolute left-0 right-0 top-5 hidden h-px md:block"
            style={{
              background:
                "linear-gradient(90deg, var(--people), var(--systems), var(--insight))",
            }}
            aria-hidden
          />
          {LOOP_STEPS.map((s, i) => (
            <li
              key={s.title}
              className="reveal relative"
              style={{ "--reveal-delay": `${i * 90}ms` } as React.CSSProperties}
            >
              <div
                className="relative z-10 mb-4 flex size-10 items-center justify-center rounded-[10px] border border-line bg-surface"
                style={{
                  color:
                    i < 2 ? "var(--people)" : i < 4 ? "var(--systems)" : "var(--insight)",
                }}
              >
                <s.icon className="size-5" aria-hidden />
              </div>
              <p className="font-mono text-xs text-fg-3">{String(i + 1).padStart(2, "0")}</p>
              <h3 className="mt-1 font-semibold tracking-tight">{s.title}</h3>
              <p className="mt-1 text-sm text-fg-2">{s.body}</p>
            </li>
          ))}
        </ol>
      </div>
    </section>
  );
}

/* ---------------------------- 02 / capabilities ---------------------------- */

function Capabilities() {
  return (
    <section id="capabilities" className="py-28">
      <div className="mx-auto max-w-6xl px-6">
        <SectionHead
          index="02"
          eyebrow="capabilities"
          title="Analytics first, AI on top"
          lead="Deterministic metrics power every dashboard. The AI reads the same tables — never a parallel truth."
        />
        <div className="grid gap-4 md:grid-cols-6">
          {/* featured: intelligence */}
          <div className="reveal rounded-[10px] border border-line bg-surface md:col-span-4">
            <div className="border-b border-line px-5 py-4">
              <h3 className="font-semibold tracking-tight">Intelligence</h3>
              <p className="mt-0.5 text-sm text-fg-2">
                Ask a question; get an answer grounded in tool calls, with
                figures and evidence — or a plain refusal when the data
                isn't there.
              </p>
            </div>
            <div className="space-y-3 p-5 font-mono text-sm">
              <p className="text-fg-3">
                <span className="text-people">›</span> "Which departments have
                the highest median resolution time?"
              </p>
              <div className="rounded-md border border-line bg-surface-2 p-3 text-xs">
                <p className="text-fg-3">get_department_resolution →</p>
                <div className="mt-2 grid grid-cols-3 gap-3">
                  {[
                    ["Support", "21.3h"],
                    ["Operations", "18.1h"],
                    ["Facilities", "9.7h"],
                  ].map(([d, h]) => (
                    <div key={d}>
                      <p className="text-insight tabular-nums">{h}</p>
                      <p className="text-fg-3">{d}</p>
                    </div>
                  ))}
                </div>
              </div>
              <p className="text-xs text-fg-2">
                evidence: 3 departments · period 90d · sync 2h ago
              </p>
            </div>
          </div>

          {[
            {
              icon: GitMerge,
              title: "Engineering",
              body: "Issue aging, PR throughput, reopen rates — per repo, per period.",
              span: "md:col-span-2",
            },
            {
              icon: Timer,
              title: "Operations",
              body: "Backlog, median resolution, SLA pressure by department.",
              span: "md:col-span-2",
            },
            {
              icon: ScanLine,
              title: "Delivery",
              body: "Work-item cycle time and throughput from real transitions.",
              span: "md:col-span-2",
            },
            {
              icon: Fingerprint,
              title: "Identity resolution",
              body: "People matched across sources — auto-linked or queued for human review.",
              span: "md:col-span-3",
            },
            {
              icon: ShieldCheck,
              title: "Audit everything",
              body: "Every mutation writes an audit row — who, what, when, from where.",
              span: "md:col-span-3",
            },
          ].map((c, i) => (
            <div
              key={c.title}
              className={`reveal rounded-[10px] border border-line bg-surface p-5 ${c.span}`}
              style={{ "--reveal-delay": `${i * 70}ms` } as React.CSSProperties}
            >
              <c.icon className="size-5 text-systems" aria-hidden />
              <h3 className="mt-3 font-semibold tracking-tight">{c.title}</h3>
              <p className="mt-1 text-sm text-fg-2">{c.body}</p>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}

/* ------------------------------ 03 / pipeline ------------------------------ */

const PIPELINE = [
  { title: "Extract", body: "Connectors pull deltas from each source API with per-provider rate limits." },
  { title: "Normalise", body: "Raw payloads map to canonical shapes; unknown statuses land in a workflow map." },
  { title: "Match", body: "Identity resolution links the same person across systems by email, name, handles." },
  { title: "Persist", body: "Idempotent upserts — every row carries its sync_run lineage. Replays are free." },
  { title: "Aggregate", body: "Metric services read canonical tables directly; no derived-store drift." },
  { title: "Serve", body: "Dashboards, exports and the AI tool registry all query the same numbers." },
];

function Pipeline() {
  return (
    <section id="pipeline" className="bg-band py-28">
      <div className="mx-auto max-w-6xl px-6">
        <SectionHead
          index="03"
          eyebrow="the pipeline"
          title="Built so a re-run is boring"
          lead="Syncs are idempotent and fully traceable — the property that makes operational data trustworthy."
        />
        <div className="relative max-w-2xl">
          <div
            className="absolute bottom-2 left-[9px] top-2 w-px"
            style={{
              background:
                "linear-gradient(180deg, var(--people), var(--systems), var(--insight))",
            }}
            aria-hidden
          />
          <ol className="space-y-8">
            {PIPELINE.map((s, i) => (
              <li
                key={s.title}
                className="reveal-x relative flex gap-5 pl-8"
                style={{ "--reveal-delay": `${i * 60}ms` } as React.CSSProperties}
              >
                <span
                  className="absolute left-0 top-1 flex size-5 items-center justify-center rounded-full border border-line bg-surface font-mono text-[10px] text-fg-2"
                  aria-hidden
                >
                  {i + 1}
                </span>
                <div>
                  <h3 className="font-semibold tracking-tight">{s.title}</h3>
                  <p className="mt-0.5 text-sm text-fg-2">{s.body}</p>
                </div>
              </li>
            ))}
          </ol>
        </div>
      </div>
    </section>
  );
}

/* -------------------------------- 04 / proof -------------------------------- */

const TERMINAL_LINES = [
  ["$", "python scripts/e2e.py", ""],
  ["✓", "login as admin", "text-fg-2"],
  ["✓", "upload members.csv — 250 rows accepted", "text-fg-2"],
  ["✓", "sync run completes — 1,152 ops records", "text-fg-2"],
  ["✓", "operations overview has data", "text-fg-2"],
  ["✓", "intelligence answer carries figures + evidence", "text-fg-2"],
  ["✓", "intelligence refuses unknown metric honestly", "text-fg-2"],
  ["✓", "audit log records the mutations", "text-fg-2"],
  ["✓", "prometheus scrapes api + worker", "text-fg-2"],
  ["✓", "grafana dashboard renders live data", "text-fg-2"],
  ["", "24 passed, 0 failed", "text-insight"],
];

function Proof() {
  return (
    <section id="proof" className="py-28">
      <div className="mx-auto max-w-6xl px-6">
        <SectionHead
          index="04"
          eyebrow="proof"
          title="Verified, not asserted"
          lead="The e2e script drives the real stack — login, upload, sync, analytics, AI, audit, observability."
        />
        <div className="grid items-start gap-8 lg:grid-cols-5">
          <div className="reveal overflow-hidden rounded-[10px] border border-line bg-[#0a0f16] shadow-2xl lg:col-span-3">
            <div className="flex items-center gap-1.5 border-b border-line px-4 py-3">
              <span className="size-2.5 rounded-full bg-danger/80" aria-hidden />
              <span className="size-2.5 rounded-full bg-warn/80" aria-hidden />
              <span className="size-2.5 rounded-full bg-insight/80" aria-hidden />
              <span className="ml-3 font-mono text-xs text-fg-3">workscope — e2e</span>
            </div>
            <div className="space-y-1.5 p-4 font-mono text-xs md:text-sm">
              {TERMINAL_LINES.map(([mark, text, cls], i) => (
                <p key={i} className={cls || "text-fg"}>
                  <span className={mark === "✓" ? "text-insight" : "text-people"}>{mark}</span>{" "}
                  {text}
                </p>
              ))}
            </div>
          </div>
          <div className="grid grid-cols-2 gap-6 lg:col-span-2">
            {[
              { v: 24, suffix: "/24", label: "e2e checks on the live stack", tone: "insight" },
              { v: 17, suffix: "/17", label: "golden AI eval cases", tone: "people" },
              { v: 9, suffix: "/9", label: "security pack checks", tone: "systems" },
              { v: 4, suffix: "/4", label: "CI jobs green on main", tone: "insight" },
            ].map((s, i) => (
              <div
                key={s.label}
                className="reveal border-l-2 pl-3"
                style={{ borderColor: `var(--${s.tone})`, "--reveal-delay": `${i * 80}ms` } as React.CSSProperties}
              >
                <p className="font-mono text-3xl font-semibold tabular-nums" style={{ color: `var(--${s.tone})` }}>
                  <CountUp value={s.v} suffix={s.suffix} />
                </p>
                <p className="mt-1 text-xs text-fg-3">{s.label}</p>
              </div>
            ))}
          </div>
        </div>
      </div>
    </section>
  );
}

/* ----------------------------- 05 / reliability ----------------------------- */

const TRUST = [
  { icon: Lock, title: "RBAC, six roles", body: "Deny-by-default on every route; nav items hidden by role, not just guarded." },
  { icon: KeyRound, title: "Encrypted credentials", body: "Source secrets sealed with AES-256-GCM; rotation path documented." },
  { icon: ShieldCheck, title: "Session auth", body: "DB-backed sessions — revocable instantly, no JWT expiry limbo." },
  { icon: Database, title: "Lineage on every row", body: "Each canonical record carries the sync_run that produced it." },
  { icon: Search, title: "Observable", body: "Prometheus metrics on api + worker, OTel traces behind a flag, Grafana dashboards." },
  { icon: Users, title: "Honest AI", body: "Deny-by-default tool registry; answers cite figures or refuse — never confabulate." },
];

function Reliability() {
  return (
    <section className="bg-band py-28">
      <div className="mx-auto max-w-6xl px-6">
        <SectionHead
          index="05"
          eyebrow="reliability"
          title="The boring parts, done properly"
        />
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {TRUST.map((t, i) => (
            <div
              key={t.title}
              className="reveal rounded-[10px] border border-line bg-surface p-5"
              style={{ "--reveal-delay": `${i * 60}ms` } as React.CSSProperties}
            >
              <t.icon className="size-5 text-people" aria-hidden />
              <h3 className="mt-3 font-semibold tracking-tight">{t.title}</h3>
              <p className="mt-1 text-sm text-fg-2">{t.body}</p>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}

/* ------------------------------ 06 / use cases ------------------------------ */

const DOSSIERS = [
  {
    no: "01",
    who: "Engineering lead",
    metric: "median issue age",
    value: "4.2d",
    line: "which repos are quietly rotting, and which PRs nobody reviews.",
    tone: "systems",
  },
  {
    no: "02",
    who: "Operations manager",
    metric: "median resolution",
    value: "21h",
    line: "backlog by department, SLA pressure before it becomes an incident.",
    tone: "people",
  },
  {
    no: "03",
    who: "Executive",
    metric: "one question",
    value: '"why?"',
    line: "ask in plain English; the answer carries its evidence or says it doesn't know.",
    tone: "insight",
  },
];

function UseCases() {
  return (
    <section className="py-28">
      <div className="mx-auto max-w-6xl px-6">
        <SectionHead
          index="06"
          eyebrow="who it's for"
          title="Same data, three questions"
          lead="Figures below are from the bundled demo organisation — 250 members, 1,152 operational requests."
        />
        <div className="grid gap-4 md:grid-cols-3">
          {DOSSIERS.map((d, i) => (
            <div
              key={d.no}
              className="reveal rounded-[10px] border border-line bg-surface p-5"
              style={{ "--reveal-delay": `${i * 80}ms` } as React.CSSProperties}
            >
              <p className="font-mono text-xs text-fg-3">
                case {d.no} · {d.who}
              </p>
              <p
                className="mt-4 font-mono text-4xl font-semibold tabular-nums"
                style={{ color: `var(--${d.tone})` }}
              >
                {d.value}
              </p>
              <p className="mt-1 text-xs uppercase tracking-wide text-fg-3">{d.metric}</p>
              <p className="mt-3 text-sm text-fg-2">{d.line}</p>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}

/* --------------------------------- 07 / cta --------------------------------- */

function Cta() {
  return (
    <section className="convergence-wash border-t border-line py-28">
      <div className="mx-auto max-w-6xl px-6 text-center">
        <h2 className="reveal mx-auto max-w-2xl text-4xl font-semibold tracking-tight">
          See your organisation <span className="text-gradient">clearly.</span>
        </h2>
        <p className="reveal mx-auto mt-4 max-w-md text-fg-2" style={{ "--reveal-delay": "100ms" } as React.CSSProperties}>
          Sign in to the demo workspace — the data, dashboards and AI are
          already waiting.
        </p>
        <div className="reveal mt-8" style={{ "--reveal-delay": "200ms" } as React.CSSProperties}>
          <Link
            to="/login"
            className="inline-flex items-center gap-2 rounded-md bg-accent px-6 py-3 text-sm font-medium text-[#04121a] transition-all hover:brightness-110 active:scale-[0.98]"
          >
            Open the demo
            <ArrowRight className="size-4" aria-hidden />
          </Link>
        </div>
      </div>
    </section>
  );
}

/* --------------------------------- page --------------------------------- */

export function LandingPage() {
  const ref = useReveal<HTMLDivElement>();
  return (
    <div ref={ref} className="bg-bg text-fg">
      <LandingNav />
      <main>
        <Hero />
        <TheLoop />
        <Capabilities />
        <Pipeline />
        <Proof />
        <Reliability />
        <UseCases />
        <Cta />
      </main>
      <footer className="border-t border-line py-8">
        <div className="mx-auto flex max-w-6xl items-center justify-between px-6 font-mono text-xs text-fg-3">
          <span>workscope — workforce intelligence</span>
          <a href="https://github.com/forch0/WorkScope" className="transition-colors hover:text-fg-2">
            github
          </a>
        </div>
      </footer>
    </div>
  );
}
