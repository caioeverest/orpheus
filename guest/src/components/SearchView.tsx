import { useEffect, useState } from "react";
import type { Guest, GuestClient, SearchResult } from "../lib/api";
import type { T } from "../lib/i18n";
import AddSongSheet from "./AddSongSheet";

interface Props {
  client: GuestClient;
  deviceUuid: string;
  singerName: string;
  guestID: number;
  onAdded: () => void;
  t: T;
}

function durationLabel(secs: number): string {
  const m = Math.floor(secs / 60);
  const s = secs % 60;
  return `${m}:${s.toString().padStart(2, "0")}`;
}

export default function SearchView({
  client,
  deviceUuid,
  singerName,
  guestID,
  onAdded,
  t,
}: Props) {
  const [query, setQuery] = useState("");
  const [results, setResults] = useState<SearchResult[]>([]);
  const [searching, setSearching] = useState(false);
  const [addingID, setAddingID] = useState<string | null>(null);
  const [addedIDs, setAddedIDs] = useState<Set<string>>(new Set());
  const [previewID, setPreviewID] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [guests, setGuests] = useState<Guest[]>([]);
  const [pending, setPending] = useState<SearchResult | null>(null);

  useEffect(() => {
    client
      .listGuests()
      .then(setGuests)
      .catch((e) => console.error(e));
  }, [client]);

  const others = guests.filter((g) => g.id !== guestID);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    const q = query.trim();
    if (!q || searching) return;
    setSearching(true);
    setError(null);
    try {
      setResults(await client.search(q));
    } catch (err) {
      setError(err instanceof Error ? err.message : t("search.failed"));
    } finally {
      setSearching(false);
    }
  };

  const add = async (r: SearchResult, companionGuestIds: number[]) => {
    setAddingID(r.videoId);
    setError(null);
    try {
      await client.addSong(deviceUuid, {
        videoId: r.videoId,
        title: r.title,
        artist: r.artist ?? r.channel,
        artworkUrl: r.artworkUrl ?? r.thumbnailUrl,
        singerName,
        ...(companionGuestIds.length > 0 ? { companionGuestIds } : {}),
      });
      setAddedIDs((prev) => new Set(prev).add(r.videoId));
      onAdded();
    } catch (err) {
      setError(err instanceof Error ? err.message : t("search.addError"));
    } finally {
      setAddingID(null);
    }
  };

  return (
    <div className="px-4 pt-4 pb-28">
      <form onSubmit={submit} className="flex gap-2">
        <input
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder={t("search.placeholder")}
          className="h-12 flex-1 rounded-2xl border border-white/10 bg-white/5 px-4 text-base outline-none focus:border-fuchsia-400/60 focus:bg-white/10"
        />
        <button
          type="submit"
          disabled={searching || !query.trim()}
          className="h-12 shrink-0 rounded-2xl bg-fuchsia-500 px-5 font-semibold transition active:scale-[0.98] disabled:opacity-40"
        >
          {searching ? "…" : t("search.go")}
        </button>
      </form>

      {error && <p className="mt-3 text-sm text-rose-400">{error}</p>}

      <ul className="mt-4 space-y-2">
        {results.map((r) => (
          <li
            key={r.videoId}
            className="overflow-hidden rounded-2xl border border-white/10 bg-white/5"
          >
            <div className="flex items-center gap-3 p-2">
              <img
                src={r.thumbnailUrl}
                alt=""
                className="h-14 w-14 shrink-0 rounded-xl object-cover"
              />
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-semibold">{r.title}</p>
                <p className="truncate text-xs text-white/50">
                  {r.artist || r.channel}
                  {r.durationSecs > 0 && ` · ${durationLabel(r.durationSecs)}`}
                  {r.isKaraoke && " · 🎤"}
                </p>
              </div>
              <button
                onClick={() =>
                  setPreviewID((p) => (p === r.videoId ? null : r.videoId))
                }
                className="h-11 w-11 shrink-0 rounded-full bg-white/10 text-base text-white/80 transition active:scale-95"
                aria-label={t("aria.preview", { title: r.title })}
              >
                {previewID === r.videoId ? "✕" : "▶"}
              </button>
              <button
                onClick={() => setPending(r)}
                disabled={addingID === r.videoId}
                className={`h-11 w-11 shrink-0 rounded-full text-xl font-bold transition active:scale-95 disabled:opacity-60 ${
                  addedIDs.has(r.videoId)
                    ? "bg-emerald-500/25 text-emerald-300"
                    : "bg-fuchsia-500/20 text-fuchsia-200"
                }`}
                aria-label={t("aria.add", { title: r.title })}
              >
                {addingID === r.videoId
                  ? "…"
                  : addedIDs.has(r.videoId)
                    ? "✓"
                    : "+"}
              </button>
            </div>
            {previewID === r.videoId && (
              <div className="aspect-video w-full bg-black">
                <iframe
                  src={`https://www.youtube.com/embed/${r.videoId}?playsinline=1&rel=0`}
                  title={r.title}
                  allow="autoplay; encrypted-media; fullscreen"
                  allowFullScreen
                  className="h-full w-full border-0"
                />
              </div>
            )}
          </li>
        ))}
      </ul>

      {!searching && results.length === 0 && (
        <p className="mt-16 text-center text-sm text-white/40">
          {t("search.empty")}
        </p>
      )}

      {/* Confirms the add; the song is solo unless other singers are picked. */}
      {pending && (
        <AddSongSheet
          result={pending}
          guests={others}
          t={t}
          onClose={() => setPending(null)}
          onConfirm={(ids) => {
            const r = pending;
            setPending(null);
            void add(r, ids);
          }}
        />
      )}
    </div>
  );
}
