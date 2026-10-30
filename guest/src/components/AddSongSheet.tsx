import { useState } from "react";
import type { Guest, SearchResult } from "../lib/api";
import type { T } from "../lib/i18n";

// A song takes at most five singers, so four companions beside the lead.
const MAX_COMPANIONS = 4;

interface Props {
  result: SearchResult;
  guests: Guest[];
  t: T;
  onConfirm: (companionIDs: number[]) => void;
  onClose: () => void;
}

// AddSongSheet confirms adding one song. Who else sings it is a collapsed
// dropdown: nothing picked means the song is added under the guest's name alone.
export default function AddSongSheet({
  result,
  guests,
  t,
  onConfirm,
  onClose,
}: Props) {
  const [picked, setPicked] = useState<number[]>([]);
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");

  const chosen = guests.filter((g) => picked.includes(g.id));
  const needle = query.trim().toLowerCase();
  const visible = needle
    ? guests.filter((g) => g.name.toLowerCase().includes(needle))
    : guests;

  const toggle = (id: number) =>
    setPicked((prev) =>
      prev.includes(id)
        ? prev.filter((x) => x !== id)
        : prev.length < MAX_COMPANIONS
          ? [...prev, id]
          : prev,
    );

  return (
    <div
      className="fixed inset-0 z-20 flex flex-col justify-end bg-black/60"
      style={{ paddingBottom: "env(safe-area-inset-bottom)" }}
    >
      <button
        type="button"
        aria-label={t("search.addCancel")}
        className="flex-1"
        onClick={onClose}
      />
      <div className="rounded-t-3xl border-t border-white/10 bg-neutral-900/95 p-4">
        <p className="text-center text-sm font-semibold">
          {t("search.addTitle")}
        </p>
        <p className="mt-1 mb-3 truncate text-center text-xs text-white/50">
          {result.title}
        </p>

        {guests.length > 0 && (
          <>
            <button
              type="button"
              onClick={() => setOpen((o) => !o)}
              className="flex w-full items-center justify-between gap-2 rounded-2xl border border-white/10 bg-white/5 px-4 py-3 text-left text-sm"
            >
              <span className="truncate">
                {chosen.length > 0
                  ? chosen.map((g) => g.name).join(", ")
                  : t("search.singWithMore")}
              </span>
              <span className="shrink-0 text-white/40">{open ? "▴" : "▾"}</span>
            </button>

            {open && (
              <div className="mt-2">
                <input
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  placeholder={t("search.singWithSearch")}
                  autoFocus
                  className="h-11 w-full rounded-2xl border border-white/10 bg-black/30 px-4 text-sm outline-none focus:border-fuchsia-400/60"
                />
                <ul className="mt-2 max-h-56 space-y-2 overflow-y-auto">
                  {visible.map((g) => {
                    const on = picked.includes(g.id);
                    return (
                      <li key={g.id}>
                        <button
                          type="button"
                          onClick={() => toggle(g.id)}
                          disabled={!on && picked.length >= MAX_COMPANIONS}
                          className={`flex w-full items-center justify-between gap-2 rounded-2xl border px-4 py-3 text-left text-sm transition disabled:opacity-40 ${
                            on
                              ? "border-fuchsia-400/60 bg-fuchsia-500/20 text-fuchsia-100"
                              : "border-white/10 bg-white/5"
                          }`}
                        >
                          <span className="truncate">{g.name}</span>
                          {on && <span className="shrink-0">✓</span>}
                        </button>
                      </li>
                    );
                  })}
                </ul>
                {visible.length === 0 && (
                  <p className="mt-3 text-center text-xs text-white/40">
                    {t("search.noPeople")}
                  </p>
                )}
              </div>
            )}
          </>
        )}

        <div className="mt-3 flex gap-2">
          <button
            type="button"
            onClick={onClose}
            className="h-12 flex-1 rounded-2xl border border-white/10 bg-white/5 text-sm"
          >
            {t("search.addCancel")}
          </button>
          <button
            type="button"
            onClick={() => onConfirm(picked)}
            className="h-12 flex-[2] rounded-2xl bg-fuchsia-500 text-sm font-semibold transition active:scale-[0.98]"
          >
            {t("search.addConfirm")}
          </button>
        </div>
      </div>
    </div>
  );
}
