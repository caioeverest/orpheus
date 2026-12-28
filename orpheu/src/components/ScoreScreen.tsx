import { useEffect, useRef, useState } from "react";
import type { QueueItem } from "../lib/api";
import type { ScoreResult } from "../lib/scoring";
import { useT, type TFunc } from "../lib/i18n";

interface Props {
  item: QueueItem | null;
  result: ScoreResult | null;
  unavailable: boolean;
}

export default function ScoreScreen({ item, result, unavailable }: Props) {
  const t = useT();
  if (!item) return null;

  return (
    <div className="absolute inset-0 z-20 flex flex-col items-center justify-center gap-5 overflow-hidden bg-black/85 backdrop-blur-sm">
      <p className="text-[clamp(1.25rem,2vw,1.6rem)] tracking-[0.3em] text-neutral-400 uppercase">
        {item.SingerName}
      </p>
      <h2 className="max-w-6xl px-6 text-center text-[clamp(2rem,4.5vw,5.1rem)] font-semibold tracking-tight text-neutral-100">
        {item.Title}
      </h2>

      {unavailable ? (
        <p className="text-[clamp(1.5rem,3vw,2.55rem)] text-neutral-400">
          {t("score.noMic")}
        </p>
      ) : result === null ? (
        <Suspense t={t} />
      ) : (
        <Reveal result={result} t={t} />
      )}
    </div>
  );
}

function Suspense({ t }: { t: TFunc }) {
  return (
    <div className="flex flex-col items-center gap-4">
      <p className="text-6xl font-medium text-neutral-200">
        {t("score.calculating")}
      </p>
      <div className="flex gap-2">
        {[0, 1, 2].map((i) => (
          <span
            key={i}
            className="h-3 w-3 animate-bounce rounded-full bg-emerald-400"
            style={{ animationDelay: `${i * 0.15}s` }}
          />
        ))}
      </div>
    </div>
  );
}

function Reveal({ result, t }: { result: ScoreResult; t: TFunc }) {
  const [counting, setCounting] = useState(false);

  useEffect(() => {
    const id = window.setTimeout(() => setCounting(true), 1400);
    return () => window.clearTimeout(id);
  }, []);

  if (!counting) return <Suspense t={t} />;
  return <Counting result={result} t={t} />;
}

function Counting({ result, t }: { result: ScoreResult; t: TFunc }) {
  const { value, done } = useCountUp(result.overall, 2800);
  const r = ratingFor(result.overall);
  const celebrate = result.overall >= 90;

  return (
    <div className="relative flex flex-col items-center gap-6">
      {done && celebrate && <Confetti />}

      <div
        className={`flex flex-col items-center transition-transform duration-500 ${
          done ? "scale-100" : "scale-95"
        }`}
      >
        <span
          className={`font-display text-[24rem] leading-none font-black tabular-nums ${r.text}`}
          style={{
            textShadow: `0 0 ${12 + value * 0.7}px rgba(${r.glow},0.75)`,
          }}
        >
          {value}
        </span>
        <span className="mt-2 text-3xl tracking-widest text-neutral-400 uppercase">
          {t("score.points")}
        </span>
      </div>

      <div
        className={`transition-all duration-500 ${
          done ? "scale-100 opacity-100" : "scale-50 opacity-0"
        }`}
      >
        <span
          className={`font-display text-9xl font-black tracking-wide uppercase ${r.text}`}
          style={{ textShadow: `0 0 24px rgba(${r.glow},0.6)` }}
        >
          {t(r.key)}
        </span>
      </div>

      <div
        className={`flex w-[44rem] flex-col gap-5 transition-opacity duration-700 ${
          done ? "opacity-100" : "opacity-0"
        }`}
      >
        <Bar label={t("score.pitch")} value={result.pitch} fill={done} />
        <Bar label={t("score.energy")} value={result.energy} fill={done} />
        <Bar label={t("score.timing")} value={result.timing} fill={done} />
      </div>
    </div>
  );
}

interface Rating {
  key: string;
  text: string;
  glow: string;
}

function ratingFor(score: number): Rating {
  if (score >= 100)
    return {
      key: "score.rating.perfect",
      text: "text-amber-300",
      glow: "251,191,36",
    };
  if (score >= 90)
    return {
      key: "score.rating.amazing",
      text: "text-emerald-300",
      glow: "52,211,153",
    };
  if (score >= 75)
    return {
      key: "score.rating.great",
      text: "text-emerald-300",
      glow: "52,211,153",
    };
  if (score >= 60)
    return {
      key: "score.rating.good",
      text: "text-sky-300",
      glow: "56,189,248",
    };
  if (score >= 40)
    return {
      key: "score.rating.ok",
      text: "text-neutral-200",
      glow: "163,163,163",
    };
  return {
    key: "score.rating.practice",
    text: "text-neutral-300",
    glow: "115,115,115",
  };
}

function Bar({
  label,
  value,
  fill,
}: {
  label: string;
  value: number;
  fill: boolean;
}) {
  return (
    <div className="flex flex-col gap-1">
      <div className="flex justify-between text-3xl text-neutral-400">
        <span>{label}</span>
        <span className="tabular-nums">{value}</span>
      </div>
      <div className="h-7 overflow-hidden rounded-full bg-white/10">
        <div
          className="h-full rounded-full bg-emerald-400/80 transition-[width] duration-1000 ease-out"
          style={{ width: `${fill ? value : 0}%` }}
        />
      </div>
    </div>
  );
}

function useCountUp(
  target: number,
  duration: number,
): { value: number; done: boolean } {
  const [value, setValue] = useState(0);
  const [done, setDone] = useState(false);

  useEffect(() => {
    let raf = 0;
    const start = performance.now();
    const tick = (now: number) => {
      const t = Math.min(1, (now - start) / duration);
      const eased = 1 - (1 - t) ** 5; // easeOutQuint: fast rise, slow settle
      setValue(Math.round(target * eased));
      if (t < 1) {
        raf = requestAnimationFrame(tick);
      } else {
        setValue(target);
        setDone(true);
      }
    };
    raf = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(raf);
  }, [target, duration]);

  return { value, done };
}

function Confetti() {
  const ref = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const canvas = ref.current;
    const ctx = canvas?.getContext("2d");
    if (!canvas || !ctx) return;

    const dpr = window.devicePixelRatio || 1;
    const resize = () => {
      canvas.width = canvas.offsetWidth * dpr;
      canvas.height = canvas.offsetHeight * dpr;
    };
    resize();

    const colors = [
      "#34d399",
      "#fbbf24",
      "#f472b6",
      "#60a5fa",
      "#a78bfa",
      "#f87171",
    ];
    const parts = Array.from({ length: 180 }, () => ({
      x: Math.random() * canvas.width,
      y: Math.random() * -canvas.height,
      size: (5 + Math.random() * 8) * dpr,
      color: colors[Math.floor(Math.random() * colors.length)],
      vx: (-1 + Math.random() * 2) * dpr,
      vy: (2 + Math.random() * 4) * dpr,
      rot: Math.random() * Math.PI,
      vr: -0.2 + Math.random() * 0.4,
    }));

    let raf = 0;
    const start = performance.now();
    const life = 5000;
    const tick = (now: number) => {
      const elapsed = now - start;
      ctx.clearRect(0, 0, canvas.width, canvas.height);
      ctx.globalAlpha = Math.max(0, 1 - elapsed / life);
      for (const p of parts) {
        p.x += p.vx;
        p.y += p.vy;
        p.vy += 0.04 * dpr;
        p.rot += p.vr;
        ctx.save();
        ctx.translate(p.x, p.y);
        ctx.rotate(p.rot);
        ctx.fillStyle = p.color;
        ctx.fillRect(-p.size / 2, -p.size / 2, p.size, p.size * 0.6);
        ctx.restore();
      }
      if (elapsed < life) raf = requestAnimationFrame(tick);
    };
    raf = requestAnimationFrame(tick);
    window.addEventListener("resize", resize);
    return () => {
      cancelAnimationFrame(raf);
      window.removeEventListener("resize", resize);
    };
  }, []);

  return (
    <canvas
      ref={ref}
      className="pointer-events-none absolute -inset-x-[50vw] -inset-y-[50vh] h-[200vh] w-[200vw]"
    />
  );
}
