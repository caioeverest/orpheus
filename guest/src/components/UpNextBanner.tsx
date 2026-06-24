import { useEffect } from "react";
import type { T } from "../lib/i18n";

interface Props {
  onDismiss: () => void;
  t: T;
}

// UpNextBanner is the in-page cue shown when the guest becomes next while the
// tab is open — the foreground counterpart to the Web Push notification. It
// auto-dismisses so it never lingers past the singer's turn.
export default function UpNextBanner({ onDismiss, t }: Props) {
  useEffect(() => {
    const timer = window.setTimeout(onDismiss, 12000);
    return () => window.clearTimeout(timer);
  }, [onDismiss]);

  return (
    <div className="sticky top-0 z-20 animate-pulse border-b border-fuchsia-400/40 bg-fuchsia-600/90 px-5 py-4 backdrop-blur-xl">
      <div className="flex items-center gap-3">
        <span className="text-2xl">🎤</span>
        <div className="min-w-0 flex-1">
          <p className="text-sm font-bold text-white">{t("upnext.title")}</p>
          <p className="truncate text-xs text-white/80">{t("upnext.hint")}</p>
        </div>
        <button
          onClick={onDismiss}
          aria-label={t("common.dismiss")}
          className="h-9 w-9 shrink-0 rounded-full bg-white/20 text-white transition active:scale-95"
        >
          ✕
        </button>
      </div>
    </div>
  );
}
