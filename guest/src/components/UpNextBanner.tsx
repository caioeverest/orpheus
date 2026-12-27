import { useEffect, useRef } from "react";
import type { QueueItem } from "../../../shared/models";
import type { T } from "../lib/i18n";

interface Props {
  item: QueueItem;
  t: T;
}

// UpNextBanner is the one live moment that matters to a guest: their song heads
// the line. It buzzes once per song (mobile) and stays until it starts.
export default function UpNextBanner({ item, t }: Props) {
  const buzzedFor = useRef<number | null>(null);

  useEffect(() => {
    if (buzzedFor.current === item.ID) return;
    buzzedFor.current = item.ID;
    navigator.vibrate?.([90, 60, 90]);
  }, [item.ID]);

  return (
    <div
      role="status"
      aria-live="polite"
      className="rise flex items-center gap-3 border-b border-fuchsia-400/30 bg-fuchsia-500/15 px-5 py-3 backdrop-blur-xl"
    >
      <span className="relative grid h-9 w-9 shrink-0 place-items-center">
        <span className="absolute inset-0 animate-ping rounded-full bg-fuchsia-400/30" />
        <span className="relative text-lg">🎤</span>
      </span>
      <div className="min-w-0 flex-1">
        <p className="text-sm font-bold text-fuchsia-100">
          {t("upnext.title")}
        </p>
        <p className="truncate text-xs text-white/70">
          {t("upnext.body", { title: item.Title })}
        </p>
      </div>
    </div>
  );
}
