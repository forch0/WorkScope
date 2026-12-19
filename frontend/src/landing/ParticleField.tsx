import { useEffect, useRef } from "react";

/*
 * The signature hero: two particle streams (people cyan / systems violet)
 * travel toward centre; near-centre their y converges and their colour
 * lerps to mint — "matching" rendered as particles.
 *
 * 2D canvas (no WebGL dependency): fixed small dots, additive feel via
 * low-alpha trails. Renders nothing under prefers-reduced-motion, pauses
 * offscreen and when the tab is hidden, and re-reads palette on theme swap.
 */

interface Particle {
  x: number;
  y: number;
  side: -1 | 1;
  laneY: number; // starting lane (0..1 of height)
  speed: number;
  size: number;
  wobble: number;
}

const DPR_CAP = 1.75;
const COUNT = 260;

function palette() {
  const s = getComputedStyle(document.documentElement);
  const grab = (name: string) => s.getPropertyValue(name).trim() || "#4cc9f0";
  return { people: grab("--people"), systems: grab("--systems"), insight: grab("--insight") };
}

function hexToRgb(hex: string): [number, number, number] {
  const h = hex.replace("#", "");
  const n = parseInt(
    h.length === 3 ? h.split("").map((c) => c + c).join("") : h,
    16,
  );
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
}

export function ParticleField() {
  const ref = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const canvas = ref.current;
    if (!canvas) return;
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;

    let colors = palette();
    const rgb = () => ({
      people: hexToRgb(colors.people),
      systems: hexToRgb(colors.systems),
      insight: hexToRgb(colors.insight),
    });
    let c = rgb();

    // re-read palette when the theme attribute flips
    const mo = new MutationObserver(() => {
      colors = palette();
      c = rgb();
    });
    mo.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ["data-theme"],
    });

    const parent = canvas.parentElement!;
    let w = 0;
    let h = 0;
    let dpr = 1;
    const resize = () => {
      dpr = Math.min(window.devicePixelRatio || 1, DPR_CAP);
      w = parent.clientWidth;
      h = parent.clientHeight;
      canvas.width = w * dpr;
      canvas.height = h * dpr;
      canvas.style.width = `${w}px`;
      canvas.style.height = `${h}px`;
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    };
    resize();
    const ro = new ResizeObserver(resize);
    ro.observe(parent);

    const spawn = (): Particle => {
      const side = Math.random() < 0.5 ? -1 : 1;
      return {
        side,
        x: side === -1 ? -20 : w + 20,
        laneY: 0.15 + Math.random() * 0.7,
        y: 0,
        speed: 0.45 + Math.random() * 0.75,
        size: 1 + Math.random() * 1.6,
        wobble: Math.random() * Math.PI * 2,
      };
    };

    const particles = Array.from({ length: COUNT }, () => {
      const p = spawn();
      p.x = Math.random() * w; // seed across the field on first paint
      p.y = p.laneY * h;
      return p;
    });

    let running = true;
    let visible = true;
    let raf = 0;
    let last = performance.now();

    const lerp = (a: number, b: number, t: number) => a + (b - a) * t;
    const smooth = (t: number) => t * t * (3 - 2 * t);

    const tick = (now: number) => {
      raf = requestAnimationFrame(tick);
      const dt = Math.min((now - last) / 16.7, 3); // normalise to ~60fps steps
      last = now;
      if (!running || !visible) return;

      // translucent fill => short trails
      const isLight = document.documentElement.dataset.theme === "light";
      ctx.fillStyle = isLight
        ? "rgba(242,245,249,0.18)"
        : "rgba(6,9,15,0.18)";
      ctx.fillRect(0, 0, w, h);

      const cx = w / 2;
      const cy = h * 0.48;

      for (const p of particles) {
        const toward = cx - p.x;
        const dist = Math.abs(toward);
        const prog = 1 - Math.min(dist / (w * 0.5), 1); // 0 edge → 1 centre
        const t = smooth(prog);

        p.wobble += 0.02 * dt;
        p.x += p.speed * dt * (p.side === -1 ? 1 : -1) * (1 + t * 0.8);
        const targetY = cy + Math.sin(p.wobble) * (1 - t) * 26;
        p.y = lerp(p.y, targetY, 0.06 * dt) + (p.laneY * h - p.y) * 0.004 * (1 - t);

        // colour: own side → mint as it "matches" near centre
        const base = p.side === -1 ? c.people : c.systems;
        const r = Math.round(lerp(base[0], c.insight[0], t));
        const g = Math.round(lerp(base[1], c.insight[1], t));
        const b = Math.round(lerp(base[2], c.insight[2], t));
        const alpha = lerp(0.35, 0.95, t);

        ctx.fillStyle = `rgba(${r},${g},${b},${alpha})`;
        ctx.beginPath();
        ctx.arc(p.x, p.y, p.size, 0, Math.PI * 2);
        ctx.fill();

        // recycle once past centre
        if ((p.side === -1 && p.x > cx + 30) || (p.side === 1 && p.x < cx - 30)) {
          const np = spawn();
          Object.assign(p, np, { y: np.laneY * h });
        }
      }
    };

    raf = requestAnimationFrame(tick);

    const io = new IntersectionObserver(
      ([e]) => {
        visible = e.isIntersecting;
      },
      { threshold: 0.05 },
    );
    io.observe(canvas);

    const onVis = () => {
      running = !document.hidden;
      last = performance.now();
    };
    document.addEventListener("visibilitychange", onVis);

    return () => {
      cancelAnimationFrame(raf);
      io.disconnect();
      ro.disconnect();
      mo.disconnect();
      document.removeEventListener("visibilitychange", onVis);
    };
  }, []);

  if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
    return null;
  }
  return (
    <canvas
      ref={ref}
      className="absolute inset-0"
      aria-hidden="true"
    />
  );
}
