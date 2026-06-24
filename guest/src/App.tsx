import { useCallback, useEffect, useMemo, useState } from "react";
import { GuestClient } from "./lib/api";
import { makeT, normalizeLocale, type Locale } from "./lib/i18n";
import {
  deviceUUID,
  loadGuest,
  saveGuest,
  sessionTokenFromPath,
} from "./lib/device";
import type { QueueItem } from "./lib/models";
import { myPending, nowPlaying, positionInLine } from "./lib/position";
import { useGuestEvents } from "./lib/useGuestEvents";
import NameCapture from "./components/NameCapture";
import NowPlayingBar from "./components/NowPlayingBar";
import SearchView from "./components/SearchView";
import MySongs from "./components/MySongs";

type Phase =
  | { kind: "loading" }
  | { kind: "error"; message: string }
  | { kind: "ended" }
  | { kind: "join" }
  | { kind: "ready" };

type Tab = "search" | "mine";

export default function App() {
  const token = useMemo(sessionTokenFromPath, []);
  const device = useMemo(deviceUUID, []);

  const [client, setClient] = useState<GuestClient | null>(null);
  const [phase, setPhase] = useState<Phase>({ kind: "loading" });
  const [guest, setGuest] = useState<{ id: number; name: string } | null>(null);
  const [items, setItems] = useState<QueueItem[]>([]);
  const [tab, setTab] = useState<Tab>("search");
  const [locale, setLocale] = useState<Locale>("en");
  const t = useMemo(() => makeT(locale), [locale]);

  useEffect(() => {
    if (!token) {
      setPhase({ kind: "error", message: t("app.errMissing") });
      return;
    }
    let cancelled = false;
    (async () => {
      try {
        const {
          sessionID,
          locale: loc,
          active,
        } = await GuestClient.resolve(token);
        if (cancelled) return;
        setLocale(normalizeLocale(loc));
        setClient(new GuestClient(token, sessionID));
        if (!active) {
          setPhase({ kind: "ended" });
          return;
        }
        const stored = loadGuest(token);
        if (stored) {
          setGuest(stored);
          setPhase({ kind: "ready" });
        } else {
          setPhase({ kind: "join" });
        }
      } catch {
        if (!cancelled)
          setPhase({
            kind: "error",
            message: t("app.errEnded"),
          });
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [token]);

  const eventsURL =
    client && phase.kind === "ready" ? client.eventsURL() : null;

  const onEnded = useCallback(() => setPhase({ kind: "ended" }), []);
  useGuestEvents(eventsURL, setItems, onEnded);

  const refreshQueue = () => {
    client
      ?.listQueue()
      .then(setItems)
      .catch(() => {});
  };

  const join = async (name: string) => {
    if (!client) return;
    const g = await client.join(device, name);
    const stored = { id: g.id, name: g.name };
    saveGuest(token, stored);
    setGuest(stored);
    setPhase({ kind: "ready" });
  };

  if (phase.kind === "loading") {
    return (
      <div className="grid min-h-full place-items-center text-white/50">
        {t("app.loading")}
      </div>
    );
  }

  if (phase.kind === "error") {
    return (
      <div className="grid min-h-full place-items-center px-8 text-center">
        <div>
          <p className="text-5xl">🎤</p>
          <p className="mt-4 text-lg font-semibold">{phase.message}</p>
        </div>
      </div>
    );
  }

  if (phase.kind === "ended") {
    return (
      <div className="grid min-h-full place-items-center px-8 text-center">
        <div>
          <p className="text-5xl">🎉</p>
          <p className="mt-4 text-lg font-semibold">{t("app.endedTitle")}</p>
          <p className="mt-2 text-sm text-white/60">{t("app.endedHint")}</p>
        </div>
      </div>
    );
  }

  if (phase.kind === "join" || !client || !guest) {
    return <NameCapture onJoin={join} t={t} />;
  }

  const playing = nowPlaying(items);
  const mine = myPending(items, guest.id);
  const myPosition = mine.length > 0 ? positionInLine(items, mine[0].ID) : null;

  return (
    <div className="flex min-h-full flex-col">
      <header className="sticky top-0 z-10">
        <NowPlayingBar nowPlaying={playing} myPosition={myPosition} t={t} />
      </header>

      <main className="flex-1 overflow-y-auto">
        {tab === "search" ? (
          <SearchView
            client={client}
            deviceUuid={device}
            singerName={guest.name}
            onAdded={refreshQueue}
            t={t}
          />
        ) : (
          <MySongs
            client={client}
            deviceUuid={device}
            items={items}
            mine={mine}
            onChanged={refreshQueue}
            t={t}
          />
        )}
      </main>

      <nav className="fixed inset-x-0 bottom-0 z-10 border-t border-white/10 bg-black/60 pb-[env(safe-area-inset-bottom)] backdrop-blur-xl">
        <div className="mx-auto flex max-w-md">
          <TabButton
            active={tab === "search"}
            onClick={() => setTab("search")}
            icon="🔍"
            label={t("tab.search")}
          />
          <TabButton
            active={tab === "mine"}
            onClick={() => setTab("mine")}
            icon="🎵"
            label={
              mine.length > 0
                ? t("tab.mineCount", { n: mine.length })
                : t("tab.mine")
            }
          />
        </div>
      </nav>
    </div>
  );
}

function TabButton({
  active,
  onClick,
  icon,
  label,
}: {
  active: boolean;
  onClick: () => void;
  icon: string;
  label: string;
}) {
  return (
    <button
      onClick={onClick}
      className={`flex h-16 flex-1 flex-col items-center justify-center gap-1 text-xs font-medium transition ${
        active ? "text-fuchsia-300" : "text-white/45"
      }`}
    >
      <span className="text-xl">{icon}</span>
      {label}
    </button>
  );
}
