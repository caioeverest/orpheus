import type { QueueItem } from "../lib/api";
import { useT } from "../lib/i18n";

interface Props {
  next: QueueItem | null;
  seconds: number;
}

export default function CountdownOverlay({ next, seconds }: Props) {
  const t = useT();
  return (
    <div className="absolute inset-0 z-20 flex flex-col items-center justify-center gap-5 bg-black/90 backdrop-blur-sm">
      <p className="text-sm tracking-[0.3em] text-neutral-400 uppercase">
        {next ? t("countdown.upNext") : t("countdown.finishing")}
      </p>
      {next ? (
        <>
          <h2 className="max-w-3xl px-6 text-center text-4xl font-semibold tracking-tight text-neutral-100">
            {next.Title}
          </h2>
          <p className="text-lg text-emerald-300">{next.SingerName}</p>
        </>
      ) : (
        <h2 className="text-3xl font-semibold text-neutral-300">
          {t("countdown.endTitle")}
        </h2>
      )}
      <span className="mt-2 text-8xl font-bold text-neutral-100 tabular-nums">
        {seconds}
      </span>
    </div>
  );
}
