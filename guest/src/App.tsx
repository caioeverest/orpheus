import {
  useCallback,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { GuestClient } from "./lib/api";
import { makeT, normalizeLocale, type Locale } from "./lib/i18n";
import {
  deviceUUID,
  loadGuest,
  saveGuest,
  sessionTokenFromPath,
} from "./lib/device";
import type { QueueItem } from "./lib/models";
import {
  isUpNext,
  myPending,
  nowPlaying,
  positionInLine,
} from "./lib/position";
import { useGuestEvents } from "./lib/useGuestEvents";
import NameCapture from "./components/NameCapture";
import NowPlayingBar from "./components/NowPlayingBar";
import SearchView from "./components/SearchView";
import MySongs from "./components/MySongs";
import QueueView from "./components/QueueView";
import ScoreboardView from "./components/ScoreboardView";
import UpNextBanner from "./components/UpNextBanner";

type Phase =
  | { kind: "loading" }
  | { kind: "error"; message: string }
  | { kind: "ended" }
  | { kind: "join" }
  | { kind: "ready" };

type Tab = "search" | "mine" | "queue" | "ranking";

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
        const next = new GuestClient(token, sessionID);
        setClient(next);
        if (!active) {
          setPhase({ kind: "ended" });
          return;
        }
        // The server is the source of truth for this device's guest record, so
        // "my songs" survive a closed tab or cleared local storage.
        const fromServer = await next.resolveGuest(device).catch(() => null);
        if (cancelled) return;
        if (fromServer) {
          const stored = { id: fromServer.id, name: fromServer.name };
          saveGuest(token, stored);
          setGuest(stored);
          setPhase({ kind: "ready" });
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
  }, [token, device]);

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
    refreshQueue();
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
  const upNext = isUpNext(items, guest.id);

  return (
    <div className="flex min-h-full flex-col">
      <header className="sticky top-0 z-10">
        <NowPlayingBar nowPlaying={playing} myPosition={myPosition} t={t} />
        {upNext && <UpNextBanner item={upNext} t={t} />}
      </header>

      <main className="flex-1 overflow-y-auto">
        {tab === "search" && (
          <SearchView
            client={client}
            deviceUuid={device}
            singerName={guest.name}
            guestID={guest.id}
            onAdded={refreshQueue}
            t={t}
          />
        )}
        {tab === "mine" && (
          <MySongs
            client={client}
            deviceUuid={device}
            items={items}
            mine={mine}
            onChanged={refreshQueue}
            t={t}
          />
        )}
        {tab === "queue" && (
          <QueueView items={items} guestID={guest.id} t={t} />
        )}
        {tab === "ranking" && (
          <ScoreboardView
            client={client}
            guestName={guest.name}
            refreshKey={items}
            t={t}
          />
        )}
      </main>

      <nav className="fixed inset-x-0 bottom-0 z-10 border-t border-white/10 bg-black/60 pb-[env(safe-area-inset-bottom)] backdrop-blur-xl">
        <div className="mx-auto flex max-w-md">
          <TabButton
            active={tab === "search"}
            onClick={() => setTab("search")}
            icon={<IconSearch />}
            label={t("tab.search")}
          />
          <TabButton
            active={tab === "mine"}
            onClick={() => setTab("mine")}
            icon={<IconNote />}
            label={
              mine.length > 0
                ? t("tab.mineCount", { n: mine.length })
                : t("tab.mine")
            }
            badge={mine.length}
          />
          <TabButton
            active={tab === "queue"}
            onClick={() => setTab("queue")}
            icon={<IconList />}
            label={t("tab.queue")}
          />
          <TabButton
            active={tab === "ranking"}
            onClick={() => setTab("ranking")}
            icon={<IconPodium />}
            label={t("tab.ranking")}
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
  badge,
}: {
  active: boolean;
  onClick: () => void;
  icon: ReactNode;
  label: string;
  badge?: number;
}) {
  return (
    <button
      onClick={onClick}
      aria-current={active ? "page" : undefined}
      className={`flex h-16 flex-1 flex-col items-center justify-center gap-1 text-[11px] font-medium transition ${
        active ? "text-fuchsia-300" : "text-white/45"
      }`}
    >
      <span className="relative">
        {icon}
        {badge !== undefined && badge > 0 && (
          <span className="absolute -top-1.5 -right-2 grid h-4 min-w-4 place-items-center rounded-full bg-fuchsia-500 px-1 text-[10px] font-bold text-white">
            {badge}
          </span>
        )}
      </span>
      <span className="max-w-full truncate px-1">{label}</span>
      <span
        aria-hidden
        className={`h-0.5 w-6 rounded-full transition ${
          active ? "bg-fuchsia-400" : "bg-transparent"
        }`}
      />
    </button>
  );
}

function IconSearch() {
  return (
    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" aria-hidden>
      <circle cx="11" cy="11" r="7" stroke="currentColor" strokeWidth="2" />
      <path
        d="m16.5 16.5 4 4"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
      />
    </svg>
  );
}

function IconNote() {
  return (
    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" aria-hidden>
      <path
        d="M9 18V6l10-2v12"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <circle cx="6.5" cy="18" r="2.5" stroke="currentColor" strokeWidth="2" />
      <circle cx="16.5" cy="16" r="2.5" stroke="currentColor" strokeWidth="2" />
    </svg>
  );
}

function IconList() {
  return (
    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" aria-hidden>
      <path
        d="M8 6h13M8 12h13M8 18h13"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
      />
      <circle cx="3.5" cy="6" r="1.5" fill="currentColor" />
      <circle cx="3.5" cy="12" r="1.5" fill="currentColor" />
      <circle cx="3.5" cy="18" r="1.5" fill="currentColor" />
    </svg>
  );
}

function IconPodium() {
  return (
    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" aria-hidden>
      <path
        d="M4 20v-6h4v6M10 20V8h4v12M16 20v-9h4v9"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinejoin="round"
      />
      <path
        d="M4 20h16"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
      />
    </svg>
  );
}
