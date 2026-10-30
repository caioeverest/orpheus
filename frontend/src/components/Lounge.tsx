import { useEffect, useState } from "react";
import {
  App,
  type AuthUser,
  type LeaderboardEntry,
  type Session,
  type SessionSummary,
} from "../lib/api";
import { useT } from "../lib/i18n";
import { LOUNGE_SESSION_COUNT } from "../lib/lounge";
import Button from "./ui/Button";
import ScoreboardList from "./ScoreboardList";

interface Props {
  user: AuthUser;
  // The session this device is already running, if any: the lounge then offers
  // a way straight back into it instead of starting another night.
  activeSession: Session | null;
  onResume: () => void;
  onOpenSession: (id: number) => Promise<void>;
  onStart: () => Promise<void>;
  onLogout: () => void;
}

interface Card {
  summary: SessionSummary;
  top: LeaderboardEntry[];
}

interface Totals {
  nights: number;
  songs: number;
  sung: number;
  guests: number;
}

function fmtDate(value: string): string {
  const d = new Date(value);
  return Number.isNaN(d.getTime())
    ? ""
    : d.toLocaleString([], { dateStyle: "medium", timeStyle: "short" });
}

// Roll the listed nights into the headline counts and a combined top-singer
// board (each night contributes only its own top few, so this is a preview).
function aggregate(cards: Card[]): {
  totals: Totals;
  singers: LeaderboardEntry[];
} {
  const totals: Totals = { nights: cards.length, songs: 0, sung: 0, guests: 0 };
  const bySinger = new Map<string, { songs: number; total: number }>();

  for (const { summary, top } of cards) {
    totals.songs += summary.Songs;
    totals.sung += summary.Done;
    totals.guests += summary.Guests;
    for (const entry of top) {
      const acc = bySinger.get(entry.SingerName) ?? { songs: 0, total: 0 };
      acc.songs += entry.Songs;
      acc.total += entry.TotalScore;
      bySinger.set(entry.SingerName, acc);
    }
  }

  const singers = [...bySinger.entries()]
    .map(([SingerName, v]) => ({
      SingerName,
      Songs: v.songs,
      TotalScore: v.total,
      AverageScore: v.songs ? v.total / v.songs : 0,
    }))
    .sort((a, b) => b.TotalScore - a.TotalScore)
    .slice(0, 5);

  return { totals, singers };
}

function Stat({ value, label }: { value: number; label: string }) {
  return (
    <div className="flex flex-col gap-1 rounded-xl border border-white/10 bg-white/5 px-3 py-2.5">
      <span className="text-2xl leading-none font-semibold tabular-nums">
        {value}
      </span>
      <span className="text-[11px] tracking-wide text-neutral-500 uppercase">
        {label}
      </span>
    </div>
  );
}

export default function Lounge({
  user,
  activeSession,
  onResume,
  onOpenSession,
  onStart,
  onLogout,
}: Props) {
  const t = useT();
  const [cards, setCards] = useState<Card[] | null>(null);
  const [starting, setStarting] = useState(false);
  const [opening, setOpening] = useState<number | null>(null);

  useEffect(() => {
    let cancelled = false;
    App.ListSessions(LOUNGE_SESSION_COUNT)
      .then(async (rows) => {
        const withTop = await Promise.all(
          rows.map(async (summary) => ({
            summary,
            // Past sessions have no stored host token; the login token works
            // for the owner (or an admin) via the backend's session guard.
            top: await App.Leaderboard(summary.ID, true)
              .then((entries) => entries.slice(0, 3))
              .catch(() => []),
          })),
        );
        if (!cancelled) setCards(withTop);
      })
      .catch(() => {
        if (!cancelled) setCards([]);
      });
    return () => {
      cancelled = true;
    };
  }, []);

  const start = async () => {
    setStarting(true);
    try {
      await onStart();
    } finally {
      setStarting(false);
    }
  };

  const open = async (id: number) => {
    setOpening(id);
    try {
      await onOpenSession(id);
    } finally {
      setOpening(null);
    }
  };

  const { totals, singers } = aggregate(cards ?? []);

  return (
    <div className="flex h-full flex-col overflow-hidden">
      <header className="flex items-end justify-between gap-6 px-10 pt-12 pb-6">
        <div className="flex min-w-0 flex-col gap-1">
          <span className="text-[11px] tracking-[0.22em] text-emerald-300/70 uppercase">
            {t("lounge.eyebrow")}
          </span>
          <h1 className="text-3xl font-semibold tracking-tight">
            {t("lounge.title")}
          </h1>
          <p className="max-w-md text-sm text-neutral-400">
            {t("lounge.tagline")}
          </p>
        </div>

        <div className="flex shrink-0 items-center gap-3">
          <div className="flex flex-col items-end leading-tight">
            <span className="text-sm text-neutral-200">{user.Username}</span>
            <span className="text-xs text-neutral-500 capitalize">
              {user.Role}
            </span>
          </div>
          <Button onClick={onLogout}>{t("login.logout")}</Button>
        </div>
      </header>

      <main className="grid flex-1 grid-cols-1 gap-6 overflow-y-auto px-10 pt-2 pb-10 lg:grid-cols-[minmax(0,1fr)_340px]">
        <section className="flex min-w-0 flex-col gap-4">
          <div className="flex items-center justify-between gap-4">
            <h2 className="text-xs font-medium tracking-wide text-neutral-400 uppercase">
              {t("lounge.recent")}
            </h2>
            {activeSession ? (
              <Button variant="primary" onClick={onResume}>
                {t("lounge.backToSession", { id: activeSession.ID })}
              </Button>
            ) : (
              <Button variant="primary" onClick={start} disabled={starting}>
                {starting ? t("lounge.starting") : t("lounge.start")}
              </Button>
            )}
          </div>

          {cards !== null &&
            (cards.length === 0 ? (
              <div className="flex flex-1 flex-col items-center justify-center gap-3 rounded-2xl border border-white/10 bg-white/5 px-6 py-16 text-center">
                <p className="text-sm text-neutral-400">{t("lounge.empty")}</p>
                <Button variant="primary" onClick={start} disabled={starting}>
                  {starting ? t("lounge.starting") : t("lounge.start")}
                </Button>
              </div>
            ) : (
              cards.map(({ summary, top }) => (
                <article
                  key={summary.ID}
                  className={`flex flex-col gap-3 rounded-2xl border px-4 py-3 transition ${
                    summary.Active
                      ? "border-emerald-400/25 bg-emerald-500/[0.07]"
                      : "border-white/10 bg-white/5"
                  }`}
                >
                  <div className="flex items-center gap-2">
                    <span className="text-sm text-neutral-100">
                      {fmtDate(summary.StartedAt)}
                    </span>
                    {summary.Active && (
                      <span className="rounded-full bg-emerald-500/15 px-2 py-0.5 text-[10px] tracking-wide text-emerald-300 uppercase">
                        {t("sessions.active")}
                      </span>
                    )}
                    {summary.Active && (
                      <Button
                        variant="primary"
                        className="ml-auto"
                        onClick={() =>
                          activeSession?.ID === summary.ID
                            ? onResume()
                            : open(summary.ID)
                        }
                        disabled={opening !== null}
                      >
                        {opening === summary.ID
                          ? t("lounge.opening")
                          : t("lounge.open")}
                      </Button>
                    )}
                  </div>
                  <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-neutral-400">
                    {summary.Owner && <span>{summary.Owner}</span>}
                    {summary.Owner && <span aria-hidden>·</span>}
                    <span>
                      {summary.Songs}{" "}
                      {t(
                        summary.Songs === 1
                          ? "lounge.songOne"
                          : "lounge.songMany",
                      )}
                    </span>
                    <span aria-hidden>·</span>
                    <span>
                      {summary.Done}{" "}
                      {t(
                        summary.Done === 1
                          ? "lounge.sungOne"
                          : "lounge.sungMany",
                      )}
                    </span>
                    <span aria-hidden>·</span>
                    <span>
                      {summary.Guests}{" "}
                      {t(
                        summary.Guests === 1
                          ? "lounge.guestOne"
                          : "lounge.guestMany",
                      )}
                    </span>
                  </div>
                  {top.length > 0 ? (
                    <ScoreboardList entries={top} size="sm" />
                  ) : (
                    <p className="text-xs text-neutral-500">
                      {t("lounge.noScores")}
                    </p>
                  )}
                </article>
              ))
            ))}
        </section>

        <aside className="flex min-w-0 flex-col gap-4">
          <div className="flex flex-col gap-3 rounded-2xl border border-white/10 bg-white/5 p-4">
            <div className="flex flex-col gap-0.5">
              <h2 className="text-xs font-medium tracking-wide text-neutral-400 uppercase">
                {t("lounge.glance")}
              </h2>
              <span className="text-xs text-neutral-500">
                {t("lounge.acrossNights")}
              </span>
            </div>
            <div className="grid grid-cols-2 gap-2">
              <Stat value={totals.nights} label={t("lounge.nights")} />
              <Stat value={totals.songs} label={t("lounge.songsLabel")} />
              <Stat value={totals.sung} label={t("lounge.sungLabel")} />
              <Stat value={totals.guests} label={t("lounge.guestsLabel")} />
            </div>
          </div>

          <div className="flex min-h-0 flex-col gap-3 rounded-2xl border border-white/10 bg-white/5 p-4">
            <h2 className="text-xs font-medium tracking-wide text-neutral-400 uppercase">
              {t("lounge.topSingers")}
            </h2>
            {singers.length > 0 ? (
              <ScoreboardList entries={singers} size="sm" />
            ) : (
              <p className="text-xs text-neutral-500">{t("lounge.noScores")}</p>
            )}
          </div>
        </aside>
      </main>
    </div>
  );
}
