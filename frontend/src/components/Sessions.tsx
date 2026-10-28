import { useEffect, useState } from "react";
import { App, type SessionSummary } from "../lib/api";
import { useT } from "../lib/i18n";
import Button from "./ui/Button";

interface Props {
  onClose: () => void;
  onRestarted: () => void;
}

function fmtDate(value: SessionSummary["StartedAt"]): string {
  const d = new Date(value as unknown as string);
  return Number.isNaN(d.getTime())
    ? ""
    : d.toLocaleString([], { dateStyle: "medium", timeStyle: "short" });
}

export default function Sessions({ onClose, onRestarted }: Props) {
  const t = useT();
  const [sessions, setSessions] = useState<SessionSummary[] | null>(null);
  const [busy, setBusy] = useState<number | null>(null);

  const load = () => {
    App.ListSessions()
      .then(setSessions)
      .catch(() => setSessions([]));
  };

  useEffect(load, []);

  const restart = async (id: number) => {
    setBusy(id);
    try {
      await App.RestartSession();
      onRestarted();
    } catch (e) {
      console.error(e);
    } finally {
      setBusy(null);
    }
  };

  const end = async (id: number) => {
    setBusy(id);
    try {
      await App.EndSession(id);
      load();
    } catch (e) {
      console.error(e);
    } finally {
      setBusy(null);
    }
  };

  return (
    <div
      className="fixed inset-0 z-20 flex items-center justify-center bg-black/50 p-6 backdrop-blur-sm"
      onClick={onClose}
    >
      <div
        className="flex max-h-[85vh] w-full max-w-lg flex-col gap-4 rounded-3xl border border-white/10 bg-neutral-900/90 p-6 shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between">
          <h2 className="text-lg font-semibold tracking-tight">
            {t("sessions.title")}
          </h2>
          <Button onClick={onClose}>{t("leaderboard.close")}</Button>
        </div>

        {sessions !== null &&
          (sessions.length === 0 ? (
            <p className="py-8 text-center text-sm text-neutral-400">
              {t("sessions.empty")}
            </p>
          ) : (
            <ul className="flex flex-col gap-2 overflow-y-auto">
              {sessions.map((s) => (
                <li
                  key={s.ID}
                  className="flex items-center gap-3 rounded-2xl border border-white/10 bg-white/5 px-4 py-3"
                >
                  <div className="flex min-w-0 flex-1 flex-col">
                    <span className="flex items-center gap-2 text-sm text-neutral-100">
                      {fmtDate(s.StartedAt)}
                      {s.Active && (
                        <span className="rounded-full bg-emerald-500/15 px-2 py-0.5 text-[10px] tracking-wide text-emerald-300 uppercase">
                          {t("sessions.active")}
                        </span>
                      )}
                    </span>
                    <span className="truncate text-xs text-neutral-400">
                      {s.Owner ? `${s.Owner} · ` : ""}
                      {t("queue.count", { count: s.Songs })} ·{" "}
                      {s.TopSinger
                        ? t("sessions.top", {
                            singer: s.TopSinger,
                            score: s.TopScore,
                          })
                        : t("sessions.noScores")}
                    </span>
                  </div>
                  <Button
                    variant="primary"
                    onClick={() => restart(s.ID)}
                    disabled={busy !== null}
                  >
                    {t("sessions.restart")}
                  </Button>
                  {s.Active && (
                    <Button onClick={() => end(s.ID)} disabled={busy !== null}>
                      {t("sessions.end")}
                    </Button>
                  )}
                </li>
              ))}
            </ul>
          ))}

        <p className="text-xs text-neutral-500">{t("sessions.restartHint")}</p>
      </div>
    </div>
  );
}
