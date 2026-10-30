import { useCallback, useEffect, useState } from "react";
import {
  activeCreds,
  AddInput,
  ApiError,
  App,
  resultArtist,
  resultArtwork,
  resultTitle,
  type AuthUser,
  type Guest,
  type LeaderboardEntry,
  type QueueItem,
  type SearchResult,
  type Session,
  type Settings,
} from "./lib/api";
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

type View = "manage" | "play";
type DisplayMode = "single" | "dual";

function AppView() {
  const [user, setUser] = useState<AuthUser | null>(null);
  const [authChecked, setAuthChecked] = useState(false);
  const [session, setSession] = useState<Session | null>(null);
  const [sessionChecked, setSessionChecked] = useState(false);
  const [queue, setQueue] = useState<QueueItem[]>([]);
  const [guests, setGuests] = useState<Guest[]>([]);
  const [settings, setSettings] = useState<Settings | null>(null);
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
  // The lounge is reachable while a session runs, so the host can step out to
  // the overview without ending the night.
  const [showLounge, setShowLounge] = useState(false);

  const adoptSession = useCallback(async () => {
    try {
      const s = await App.AdoptSession();
      if (s) {
        setSession(s);
        setQRURL(activeCreds()?.qrUrl ?? "");
        setQueue(await App.QueueList(s.ID));
        setShowLounge(false);
      } else {
        setSession(null);
        setQueue([]);
      }
    } catch (e) {
      // A rejected login token drops back to the sign-in screen.
      if (e instanceof ApiError && e.status === 401) {
        setUser(null);
        setSession(null);
        return;
      }
      console.error(e);
    } finally {
      setSessionChecked(true);
    }
  }, []);

  const startSession = useCallback(async () => {
    try {
      const s = await App.StartSession();
      setSession(s);
      setQRURL(activeCreds()?.qrUrl ?? "");
      setQueue(await App.QueueList(s.ID));
      setView("manage");
      setShowLounge(false);
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) {
        setUser(null);
        setSession(null);
        return;
      }
      console.error(e);
    } finally {
      setSessionChecked(true);
    }
  }, []);

  // openSession enters a night straight from the lounge: the login token is
  // enough for the owner (or an admin), so no host token is needed.
  const openSession = useCallback(async (id: number) => {
    try {
      const s = await App.OpenSession(id);
      setSession(s);
      setQRURL(activeCreds()?.qrUrl ?? "");
      setQueue(await App.QueueList(s.ID));
      setView("manage");
      setShowLounge(false);
    } catch (e) {
      console.error(e);
    }
  }, []);

  // Guests already on their phones are the ones a song can be attributed to,
  // so the picker refreshes whenever the session changes or the host asks.
  const reloadGuests = useCallback(() => {
    if (!session) {
      setGuests([]);
      return;
    }
    App.ListGuests(session.ID)
      .then(setGuests)
      .catch((e) => console.error(e));
  }, [session]);

  useEffect(() => {
    reloadGuests();
  }, [reloadGuests]);

  const handleLogout = useCallback(async () => {
    await App.Logout().catch(() => {});
    setUser(null);
    setSession(null);
  }, []);

  // Settings live in localStorage and must not depend on the cloud session, so
  // the panel still opens when the backend is unreachable.
  useEffect(() => {
    App.GetSettings()
      .then(setSettings)
      .catch((e) => console.error(e));
    App.ApplyStoredIcon().catch(() => {});
  }, []);

  // Restore a persisted login before showing anything else.
  useEffect(() => {
    App.Me()
      .then(setUser)
      .catch((e) => console.error(e))
      .finally(() => setAuthChecked(true));
  }, []);

  useEffect(() => {
    if (!user || user.MustChangePassword) return;
    adoptSession();
  }, [adoptSession, user]);

  useSessionEvents(session?.ID ?? null, setQueue);

  const mode = settings?.DisplayMode;
  useEffect(() => {
    if (mode === undefined) return;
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

  const handleAdd = async (
    r: SearchResult,
    singer: string,
    companionIDs: number[],
  ) => {
    if (!session) throw new Error("No active session — restart the session.");
    const typed = singer.trim();
    const primary = typed
      ? guests.find((g) => g.Name.toLowerCase() === typed.toLowerCase())
      : undefined;
    const item = await App.AddToQueue(
      session.ID,
      new AddInput({
        VideoID: r.Candidate.VideoID,
        Title: resultTitle(r),
        Artist: resultArtist(r),
        ArtworkURL: resultArtwork(r),
        SingerName: (primary?.Name ?? typed) || "Guest",
        GuestID: primary?.ID ?? null,
        CompanionGuestIDs: companionIDs.filter((id) => id !== primary?.ID),
      }),
    );
    // Reflect the add immediately instead of waiting for the SSE delta; the
    // snapshot/queue.changed event dedupes by id when it arrives.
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
    settings?.DisplayMode === "dual" &&
    displayMode === "single" &&
    !noticeDismissed;

  const playSurface =
    displayMode === "dual" ? (
      <PresenterControls items={queue} />
    ) : (
      <PlayView items={queue} settings={settings} />
    );

  const locale = normalizeLocale(settings?.Locale);

  if (!authChecked || (user && !sessionChecked)) {
    return (
      <I18nProvider locale={locale}>
        <div className="flex h-full items-center justify-center" />
      </I18nProvider>
    );
  }

  if (!user || user.MustChangePassword) {
    return (
      <I18nProvider locale={locale}>
        <LoginScreen user={user} onLoggedIn={setUser} />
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
            onStart={startSession}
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
                    onAdd={handleAdd}
                    guests={guests}
                    onFocusGuests={reloadGuests}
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

        {showSessions && (
          <Sessions
            onClose={() => setShowSessions(false)}
            onRestarted={() => {
              setShowSessions(false);
              setView("play");
              void adoptSession();
            }}
          />
        )}

        {showSettings && settings && (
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
