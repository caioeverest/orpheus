import type { Session } from "../lib/api";
import { useT } from "../lib/i18n";
import Button from "./ui/Button";

// macOS draws its traffic-light window controls over the top-left of a
// frameless window, so reserve leading space for them there.
const isMac =
  typeof navigator !== "undefined" &&
  /Mac/i.test(navigator.platform || navigator.userAgent);

interface Props {
  session: Session | null;
  view: "manage" | "play";
  onToggleView: () => void;
  onOpenLounge: () => void;
  onEndSession: () => void;
  onShowLeaderboard: () => void;
  onOpenSessions: () => void;
  onOpenSettings: () => void;
  onShowQR?: () => void;
  onLogout: () => void;
}

export default function SessionBar({
  session,
  view,
  onToggleView,
  onOpenLounge,
  onEndSession,
  onShowLeaderboard,
  onOpenSessions,
  onOpenSettings,
  onShowQR,
  onLogout,
}: Props) {
  const t = useT();
  const started = session ? new Date(session.StartedAt) : null;

  return (
    <header
      className="flex items-center justify-between border-b border-white/10 bg-white/5 py-4 pr-6 pl-6 backdrop-blur"
      style={isMac ? { paddingLeft: "88px" } : undefined}
    >
      <div className="flex items-baseline gap-3">
        <h1 className="text-xl font-semibold tracking-tight">Orpheus</h1>
        <span className="text-xs text-neutral-400">{t("app.karaoke")}</span>
      </div>

      {started && (
        <span className="hidden min-w-0 truncate px-4 text-xs text-neutral-400 md:block">
          {t("session.line", {
            id: session?.ID ?? 0,
            time: started.toLocaleTimeString([], {
              hour: "2-digit",
              minute: "2-digit",
            }),
          })}
        </span>
      )}

      <div className="flex shrink-0 items-center gap-2">
        <Button onClick={onOpenLounge}>{t("nav.lounge")}</Button>
        <Button variant="primary" onClick={onToggleView}>
          {view === "manage" ? t("nav.play") : t("nav.manage")}
        </Button>
        {onShowQR && (
          <Button onClick={onShowQR} disabled={!session}>
            {t("nav.invite")}
          </Button>
        )}
        <Button onClick={onShowLeaderboard} disabled={!session}>
          {t("nav.leaderboard")}
        </Button>
        <Button onClick={onOpenSessions}>{t("nav.sessions")}</Button>
        <Button onClick={onOpenSettings}>{t("nav.settings")}</Button>
        <Button variant="danger" onClick={onEndSession} disabled={!session}>
          {t("nav.endSession")}
        </Button>
        <Button variant="subtle" onClick={onLogout}>
          {t("login.logout")}
        </Button>
      </div>
    </header>
  );
}
