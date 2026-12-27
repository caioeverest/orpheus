import { useEffect, useState } from "react";
import { App, type AddInput, type Guest, type SearchResult } from "../lib/api";
import { useT } from "../lib/i18n";
import Button from "./ui/Button";

const MAX_SINGERS = 5;

interface Props {
  result: SearchResult;
  sessionID: number;
  onConfirm: (input: AddInput) => Promise<void>;
  onClose: () => void;
}

export default function AddSingersModal({
  result,
  sessionID,
  onConfirm,
  onClose,
}: Props) {
  const t = useT();
  const [query, setQuery] = useState("");
  const [guests, setGuests] = useState<Guest[] | null>(null);
  const [picked, setPicked] = useState<Guest[]>([]);
  const [newSinger, setNewSinger] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    App.ListGuests(sessionID)
      .then((list) => {
        if (!cancelled) setGuests(list);
      })
      .catch(() => {
        if (!cancelled) setGuests([]);
      });
    return () => {
      cancelled = true;
    };
  }, [sessionID]);

  const name = query.trim();
  const q = name.toLowerCase();
  const filtered = (guests ?? []).filter((g) =>
    g.name.toLowerCase().includes(q),
  );
  const names = picked.map((g) => g.name);
  if (newSinger) names.unshift(newSinger);
  const atCap = names.length >= MAX_SINGERS;
  const canAddNew =
    name &&
    guests &&
    (!atCap || newSinger) &&
    !filtered.some((g) => g.name.toLowerCase() === q);

  const confirm = async () => {
    const [lead, ...others] = picked;
    const companions = newSinger ? picked : others;
    setBusy(true);
    setError(null);
    try {
      await onConfirm({
        videoId: result.videoId,
        title: result.title,
        artist: result.artist || result.channel,
        artworkUrl: result.artworkUrl || result.thumbnailUrl,
        singerName: newSinger || lead?.name || "Guest",
        guestId: newSinger ? undefined : lead?.id,
        companionGuestIds: companions.length
          ? companions.map((g) => g.id)
          : undefined,
      });
      onClose();
    } catch (e) {
      setError(e instanceof Error ? e.message : t("search.addError"));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div
      className="fixed inset-0 z-30 flex items-center justify-center bg-black/50 p-6 backdrop-blur-sm"
      onClick={onClose}
    >
      <div
        role="dialog"
        aria-labelledby="singers-title"
        className="flex max-h-[80vh] w-full max-w-md flex-col gap-4 rounded-3xl border border-white/10 bg-neutral-900/90 p-6 shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex flex-col gap-1">
          <h2
            id="singers-title"
            className="text-lg font-semibold tracking-tight"
          >
            {t("search.pickTitle")}
          </h2>
          <p className="truncate text-sm text-neutral-400">
            {result.title} · {result.artist || result.channel}
          </p>
        </div>

        <input
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder={t("search.pickSearch")}
          autoFocus
          className="w-full rounded-2xl border border-white/10 bg-white/5 px-4 py-2.5 text-sm transition outline-none placeholder:text-neutral-500 focus:border-emerald-400/40 focus:bg-white/10"
        />

        <div className="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto pr-1">
          {filtered.map((g) => {
            const isPicked = picked.includes(g);
            return (
              <button
                key={g.id}
                aria-pressed={isPicked}
                type="button"
                onClick={() =>
                  setPicked(
                    isPicked ? picked.filter((p) => p !== g) : [...picked, g],
                  )
                }
                disabled={!isPicked && atCap}
                className={`flex items-center justify-between gap-3 rounded-2xl border px-4 py-2.5 text-left text-sm transition disabled:opacity-40 ${
                  isPicked
                    ? "border-emerald-400/50 bg-emerald-400/15 text-emerald-100"
                    : "border-white/10 bg-white/5 text-neutral-200 hover:bg-white/10"
                }`}
              >
                <span className="truncate">{g.name}</span>
                {isPicked && <span aria-hidden>✓</span>}
              </button>
            );
          })}
          {guests?.length === 0 && (
            <p className="px-2 py-6 text-center text-sm text-neutral-500">
              {t("search.pickEmpty")}
            </p>
          )}
          {canAddNew && (
            <button
              type="button"
              onClick={() => {
                setNewSinger(name);
                setQuery("");
              }}
              className="flex items-center gap-2 rounded-2xl border border-dashed border-white/20 px-4 py-2.5 text-left text-sm text-neutral-300 transition hover:border-emerald-400/40 hover:bg-white/5"
            >
              {t("search.pickNew", { name })}
            </button>
          )}
        </div>

        <div className="flex items-center justify-between gap-3 text-xs">
          <span className="truncate text-neutral-400">
            {names.length > 0 ? names.join(" & ") : t("search.pickSolo")}
          </span>
          {names.length > 0 && (
            <span className="flex-none text-neutral-500">
              {names.length}/{MAX_SINGERS}
            </span>
          )}
        </div>

        {error && <p className="text-sm text-rose-400">{error}</p>}

        <div className="flex gap-2">
          <Button onClick={onClose} className="flex-1">
            {t("settings.cancel")}
          </Button>
          <Button
            variant="primary"
            onClick={confirm}
            disabled={busy}
            className="flex-1"
          >
            {busy ? t("search.adding") : t("search.add")}
          </Button>
        </div>
      </div>
    </div>
  );
}
