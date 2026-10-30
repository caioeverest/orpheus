import { useState } from "react";
import {
  resultArtist,
  resultTitle,
  type Guest,
  type SearchResult,
} from "../lib/api";
import { useT } from "../lib/i18n";
import Button from "./ui/Button";

// Five singers max for one song, the same cap the server enforces.
const MAX_SINGERS = 5;

interface Picked {
  name: string;
  guestId: number | null;
}

interface Props {
  result: SearchResult;
  guests: Guest[];
  onConfirm: (
    leadName: string,
    leadGuestId: number | null,
    companionIDs: number[],
  ) => Promise<void>;
  onClose: () => void;
}

export default function AddSingersModal({
  result,
  guests,
  onConfirm,
  onClose,
}: Props) {
  const t = useT();
  const [query, setQuery] = useState("");
  const [picked, setPicked] = useState<Picked[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const q = query.trim().toLowerCase();
  const filtered = guests.filter((g) => g.Name.toLowerCase().includes(q));
  const exact = guests.some((g) => g.Name.toLowerCase() === q);
  const freeLead = picked.some((p) => p.guestId === null);
  const atCap = picked.length >= MAX_SINGERS;
  const canAddNew = q.length > 0 && !exact && (!atCap || freeLead);

  const toggle = (g: Guest) =>
    setPicked((prev) => {
      if (prev.some((p) => p.guestId === g.ID)) {
        return prev.filter((p) => p.guestId !== g.ID);
      }
      return prev.length < MAX_SINGERS
        ? [...prev, { name: g.Name, guestId: g.ID }]
        : prev;
    });

  const addNew = () => {
    const name = query.trim();
    if (!name) return;
    setPicked((prev) => [
      { name, guestId: null },
      ...prev.filter((p) => p.guestId !== null),
    ]);
    setQuery("");
  };

  const confirm = async () => {
    const [lead, ...rest] = picked;
    setBusy(true);
    setError(null);
    try {
      await onConfirm(
        lead?.name ?? "",
        lead?.guestId ?? null,
        rest.flatMap((p) => (p.guestId === null ? [] : [p.guestId])),
      );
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
        className="flex max-h-[80vh] w-full max-w-md flex-col gap-4 rounded-3xl border border-white/10 bg-neutral-900/90 p-6 shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex flex-col gap-1">
          <h2 className="text-lg font-semibold tracking-tight">
            {t("search.pickTitle")}
          </h2>
          <p className="truncate text-sm text-neutral-400">
            {resultTitle(result)} · {resultArtist(result)}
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
            const isPicked = picked.some((p) => p.guestId === g.ID);
            return (
              <button
                key={g.ID}
                type="button"
                onClick={() => toggle(g)}
                disabled={!isPicked && atCap}
                className={`flex items-center justify-between gap-3 rounded-2xl border px-4 py-2.5 text-left text-sm transition disabled:opacity-40 ${
                  isPicked
                    ? "border-emerald-400/50 bg-emerald-400/15 text-emerald-100"
                    : "border-white/10 bg-white/5 text-neutral-200 hover:bg-white/10"
                }`}
              >
                <span className="truncate">{g.Name}</span>
                {isPicked && <span aria-hidden>✓</span>}
              </button>
            );
          })}
          {guests.length === 0 && (
            <p className="px-2 py-6 text-center text-sm text-neutral-500">
              {t("search.pickEmpty")}
            </p>
          )}
          {canAddNew && (
            <button
              type="button"
              onClick={addNew}
              className="flex items-center gap-2 rounded-2xl border border-dashed border-white/20 px-4 py-2.5 text-left text-sm text-neutral-300 transition hover:border-emerald-400/40 hover:bg-white/5"
            >
              {t("search.pickNew", { name: query.trim() })}
            </button>
          )}
        </div>

        <div className="flex items-center justify-between gap-3 text-xs">
          <span className="truncate text-neutral-400">
            {picked.length > 0
              ? picked.map((p) => p.name).join(" & ")
              : t("search.pickSolo")}
          </span>
          {picked.length > 0 && (
            <span className="flex-none text-neutral-500">
              {picked.length}/{MAX_SINGERS}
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
