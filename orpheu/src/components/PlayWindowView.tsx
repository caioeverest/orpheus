import { useEffect, useState } from "react";
import { App, type QueueItem } from "../lib/api";
import { useSessionEvents } from "../lib/useSessionEvents";
import { I18nProvider, normalizeLocale } from "../lib/i18n";
import { getStoredSettings } from "../lib/settings";
import PlayView from "./PlayView";

export default function PlayWindowView() {
  const [queue, setQueue] = useState<QueueItem[]>([]);
  const [settings] = useState(getStoredSettings);
  const [sessionID, setSessionID] = useState<number | null>(null);

  // A second display can open before the host session is ready.
  useEffect(() => {
    let cancelled = false;
    let timer: number | null = null;

    const attempt = async () => {
      try {
        const session = await App.ActiveSession();
        if (cancelled) return;
        const items = await App.QueueList(session.ID);
        if (cancelled) return;
        setQueue(items);
        setSessionID(session.ID);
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
    <I18nProvider locale={normalizeLocale(settings.Locale)}>
      <div className="flex h-full flex-col bg-black">
        <PlayView items={queue} settings={settings} showControls={false} />
      </div>
    </I18nProvider>
  );
}
