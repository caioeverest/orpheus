import { useCallback, useEffect, useState } from "react";
import {
  activeCreds,
  type AddSongInput,
  ApiError,
  App,
  type AuthUser,
  type LeaderboardEntry,
  type QueueItem,
  type Session,
  type Settings,
} from "./lib/api";
import { getStoredSettings } from "./lib/settings";
import { useSessionEvents } from "./lib/useSessionEvents";
import LoginScreen from "./components/LoginScreen";
import SessionQR from "./components/SessionQR";
import { I18nProvider, normalizeLocale, translate } from "./lib/i18n";
import SessionBar from "./components/SessionBar";
import SearchPanel from "./components/SearchPanel";
import QueueList from "./components/QueueList";
import SettingsPanel from "./components/SettingsPanel";
import Sessions from "./components/Sessions";
import PlayView from "./components/PlayView";
import PresenterControls from "./components/PresenterControls";
import NowPlayingBar from "./components/NowPlayingBar";
import Leaderboard from "./components/Leaderboard";
import Lounge from "./components/Lounge";
import UpdateBar from "./components/UpdateBar";

type View = "manage" | "play";
type DisplayMode = "single" | "dual";

function AppView() {
  const [user, setUser] = useState<AuthUser | null>(null);
  const [authChecked, setAuthChecked] = useState(false);
  const [session, setSession] = useState<Session | null>(null);
  const [sessionChecked, setSessionChecked] = useState(false);
  const [queue, setQueue] = useState<QueueItem[]>([]);
  const [settings, setSettings] = useState(getStoredSettings);
  const [showSettings, setShowSettings] = useState(false);
  const [showSessions, setShowSessions] = useState(false);
  const [view, setView] = useState<View>("manage");
  const [displayMode, setDisplayMode] = useState<DisplayMode>("single");
  const [noticeDismissed, setNoticeDismissed] = useState(false);
  const [leaderboard, setLeaderboard] = useState<LeaderboardEntry[] | null>(
    null,
  );
  const [qrURL, setQRURL] = useState("");
  const [showQR, setShowQR] = useState(false);
  const [showLounge, setShowLounge] = useState(false);

  const loadSession = useCallback(async (pending: Promise<Session | null>) => {
    try {
      const next = await pending;
      setSession(next);
      setQueue([]);
      setQRURL(activeCreds()?.qrUrl ?? "");
      setView("manage");
      setShowLounge(false);
      if (next) setQueue(await App.QueueList(next.ID));
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) {
        setUser(null);
        setSession(null);
      } else console.error(e);
    } finally {
      setSessionChecked(true);
    }
  }, []);

  const openSession = (id: number) => loadSession(App.OpenSession(id));

  const handleLogout = useCallback(async () => {
    await App.Logout().catch(() => {});
    setUser(null);
    setSession(null);
    setSessionChecked(false);
    setQueue([]);
  }, []);

  useEffect(() => {
    App.ApplyStoredIcon().catch(() => {});

    App.Me()
      .then(setUser)
      .catch((e) => console.error(e))
      .finally(() => setAuthChecked(true));
  }, []);

  useEffect(() => {
    if (!user || user.MustChangePassword) return;
    void loadSession(App.AdoptSession());
  }, [loadSession, user]);

  useSessionEvents(session?.ID ?? null, setQueue);

  const mode = settings.DisplayMode;
  useEffect(() => {
    let cancelled = false;
    setNoticeDismissed(false);
    App.ApplyDisplayMode(mode || "auto")
      .then((eff) => {
        if (!cancelled) setDisplayMode(eff === "dual" ? "dual" : "single");
      })
      .catch((e) => console.error(e));
    return () => {
      cancelled = true;
    };
  }, [mode]);

  const handleAdd = async (input: AddSongInput) => {
    if (!session) throw new Error("No active session.");
    const item = await App.AddToQueue(session.ID, input);
    // The SSE snapshot can arrive before the POST response.
    setQueue((prev) =>
      prev.some((q) => q.ID === item.ID) ? prev : [...prev, item],
    );
  };

  const handleReorder = async (orderedIDs: number[]) => {
    if (!session) return;
    await App.ReorderQueue(session.ID, orderedIDs).catch((e) =>
      console.error(e),
    );
  };

  const handleRemove = async (id: number) => {
    await App.RemoveFromQueue(id).catch((e) => console.error(e));
  };

  const handleEndSession = async () => {
    if (!session) return;
    try {
      const entries = await App.Leaderboard(session.ID);
      await App.EndSession(session.ID);
      setLeaderboard(entries);
    } catch (e) {
      console.error(e);
      return;
    }
    setSession(null);
    setQueue([]);
    setQRURL("");
    setShowLounge(false);
  };

  const handleShowLeaderboard = async () => {
    if (!session) return;
    try {
      setLeaderboard(await App.Leaderboard(session.ID));
    } catch (e) {
      console.error(e);
    }
  };

  const handleSaveSettings = async (next: Settings) => {
    const saved = await App.SaveSettings(next);
    setSettings(saved);
    setShowSettings(false);
  };

  const dualUnavailable =
    settings.DisplayMode === "dual" &&
    displayMode === "single" &&
    !noticeDismissed;

  const playSurface =
    displayMode === "dual" ? (
      <PresenterControls items={queue} />
    ) : (
      <PlayView items={queue} settings={settings} />
    );

  const locale = normalizeLocale(settings.Locale);

  if (!authChecked || (user && !user.MustChangePassword && !sessionChecked)) {
    return (
      <I18nProvider locale={locale}>
        <div className="flex h-full items-center justify-center" />
      </I18nProvider>
    );
  }

  if (!user || user.MustChangePassword) {
    return (
      <I18nProvider locale={locale}>
        <div className="flex h-full flex-col">
          <LoginScreen user={user} onLoggedIn={setUser} />
          <UpdateBar />
        </div>
      </I18nProvider>
    );
  }

  return (
    <I18nProvider locale={locale}>
      <div className="flex h-full flex-col">
        {session === null || showLounge ? (
          <Lounge
            user={user}
            activeSession={session}
            onResume={() => setShowLounge(false)}
            onOpenSession={openSession}
            onStart={() => loadSession(App.StartSession())}
            onLogout={handleLogout}
          />
        ) : (
          <>
            <SessionBar
              session={session}
              view={view}
              onToggleView={() =>
                setView((v) => (v === "manage" ? "play" : "manage"))
              }
              onOpenLounge={() => setShowLounge(true)}
              onEndSession={handleEndSession}
              onShowLeaderboard={handleShowLeaderboard}
              onOpenSessions={() => setShowSessions(true)}
              onOpenSettings={() => setShowSettings(true)}
              onShowQR={qrURL ? () => setShowQR(true) : undefined}
              onLogout={handleLogout}
            />

            {dualUnavailable && (
              <div className="flex items-center justify-between gap-3 border-b border-amber-400/20 bg-amber-400/10 px-6 py-2 text-xs text-amber-200">
                <span>{translate(locale, "notice.dualUnavailable")}</span>
                <button
                  onClick={() => setNoticeDismissed(true)}
                  className="rounded-full px-2 py-0.5 text-amber-200/80 transition hover:bg-amber-400/15"
                >
                  {translate(locale, "notice.dismiss")}
                </button>
              </div>
            )}

            {view === "play" ? (
              playSurface
            ) : (
              <>
                <NowPlayingBar />
                <main className="grid flex-1 grid-cols-1 gap-6 overflow-hidden p-6 lg:grid-cols-2">
                  <SearchPanel
                    key={session.ID}
                    onAdd={handleAdd}
                    sessionID={session.ID}
                  />
                  <QueueList
                    items={queue}
                    onReorder={handleReorder}
                    onRemove={handleRemove}
                  />
                </main>
              </>
            )}
          </>
        )}

        {showQR && qrURL && (
          <SessionQR url={qrURL} onClose={() => setShowQR(false)} />
        )}

        {showSessions && session && (
          <Sessions
            currentID={session.ID}
            onOpen={openSession}
            onEnd={handleEndSession}
            onClose={() => setShowSessions(false)}
          />
        )}

        <UpdateBar />

        {showSettings && (
          <SettingsPanel
            settings={settings}
            onClose={() => setShowSettings(false)}
            onSave={handleSaveSettings}
          />
        )}

        {leaderboard && (
          <Leaderboard
            entries={leaderboard}
            onClose={() => setLeaderboard(null)}
          />
        )}
      </div>
    </I18nProvider>
  );
}

export default AppView;
