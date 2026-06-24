import { useEffect, useState } from "react";
import { App, type QueueItem, type Settings } from "../lib/api";
import { useSessionEvents } from "../lib/useSessionEvents";
import { I18nProvider, normalizeLocale } from "../lib/i18n";
import PlayView from "./PlayView";

// Rendered in the dedicated "/play" window (the audience display). It is the
// single playback authority: it runs the real YouTube player via usePlayback,
// emits playback:state, and obeys playback:command from the presenter window.
//
// FALLBACK (Wails v2): if v3 multi-window misbehaves at runtime, the planned
// fallback is a `window.open("/play")` popout driven through the same event bus;
// this component is the popout's content either way, so only OpenPlayWindow on
// the Go side would change.
export default function PlayWindowView() {
  const [queue, setQueue] = useState<QueueItem[]>([]);
  const [settings, setSettings] = useState<Settings | null>(null);
  const [sessionID, setSessionID] = useState<number | null>(null);

  // The play window opens as a separate webview and pulls the host session that
  // the main window stores after StartSession. Those race — with a slower
  // (production) backend the window can ask before the session exists — so we
  // retry until it is available instead of giving up after one empty attempt.
  useEffect(() => {
    let cancelled = false;
    let timer: number | null = null;

    const attempt = async () => {
      try {
        const session = await App.ActiveSession();
        if (cancelled) return;
        setSessionID(session.ID);
        const [q, cfg] = await Promise.all([
          App.QueueList(session.ID),
          App.GetSettings(),
        ]);
        if (cancelled) return;
        setQueue(q);
        setSettings(cfg);
      } catch {
        if (!cancelled) timer = window.setTimeout(attempt, 600);
      }
    };
    attempt();

    return () => {
      cancelled = true;
      if (timer !== null) window.clearTimeout(timer);
    };
  }, []);

  useSessionEvents(sessionID, setQueue);

  return (
    <I18nProvider locale={normalizeLocale(settings?.Locale)}>
      <div className="flex h-full flex-col bg-black">
        <PlayView items={queue} settings={settings} showControls={false} />
      </div>
    </I18nProvider>
  );
}
