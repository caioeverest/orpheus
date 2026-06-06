import { useEffect, useState } from "react";
import {
  App,
  formatDuration,
  resultArtist,
  resultArtwork,
  resultTitle,
  type SearchResult,
} from "../lib/api";
import { useT } from "../lib/i18n";
import Button from "./ui/Button";

interface Props {
  onAdd: (result: SearchResult, singer: string) => Promise<void>;
}

export default function SearchPanel({ onAdd }: Props) {
  const t = useT();
  const [query, setQuery] = useState("");
  const [results, setResults] = useState<SearchResult[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(false);
  const [singers, setSingers] = useState<Record<string, string>>({});
  const [adding, setAdding] = useState<string | null>(null);

  useEffect(() => {
    const q = query.trim();
    setError(false);
    if (q.length < 2) {
      setResults([]);
      return;
    }
    const timer = setTimeout(() => {
      setLoading(true);
      App.Search(q, 12)
        .then((r) => {
          setResults(r);
          setError(false);
        })
        .catch((e) => {
          console.error(e);
          setResults([]);
          setError(true);
        })
        .finally(() => setLoading(false));
    }, 350);
    return () => clearTimeout(timer);
  }, [query]);

  const submit = async (r: SearchResult) => {
    const id = r.Candidate.VideoID;
    setAdding(id);
    try {
      await onAdd(r, singers[id] ?? "");
      setSingers((prev) => ({ ...prev, [id]: "" }));
    } catch (e) {
      console.error(e);
    } finally {
      setAdding(null);
    }
  };

  const q = query.trim();

  return (
    <section className="flex h-full min-h-0 flex-col gap-4 rounded-3xl border border-white/10 bg-white/[0.03] p-4">
      <div className="relative">
        <input
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder={t("search.placeholder")}
          className="w-full rounded-2xl border border-white/10 bg-white/5 px-5 py-3 text-base transition outline-none placeholder:text-neutral-500 focus:border-emerald-400/40 focus:bg-white/10"
        />
        {loading && (
          <span className="absolute top-1/2 right-5 -translate-y-1/2 text-xs text-neutral-500">
            {t("search.searching")}
          </span>
        )}
      </div>

      <div className="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto pr-1">
        {q.length < 2 && (
          <div className="flex flex-1 flex-col items-center justify-center gap-2 px-2 text-center text-neutral-500">
            <span className="text-3xl">🎶</span>
            <p className="text-sm">{t("search.prompt")}</p>
          </div>
        )}
        {error && (
          <p className="px-2 py-8 text-center text-sm text-amber-400/90">
            {t("search.error")}
          </p>
        )}
        {!error && results.length === 0 && q.length >= 2 && !loading && (
          <p className="px-2 py-8 text-center text-sm text-neutral-500">
            {t("search.noResults", { query: q })}
          </p>
        )}
        {results.map((r) => {
          const id = r.Candidate.VideoID;
          return (
            <div
              key={id}
              className="flex items-center gap-3 rounded-2xl border border-white/10 bg-white/5 p-3 transition hover:bg-white/10"
            >
              <img
                src={resultArtwork(r)}
                alt=""
                referrerPolicy="no-referrer"
                onError={(e) => {
                  e.currentTarget.style.visibility = "hidden";
                }}
                className="h-14 w-14 flex-none rounded-lg object-cover"
              />
              <div className="min-w-0 flex-1">
                <div className="flex items-center gap-2">
                  <p className="truncate text-sm font-medium">
                    {resultTitle(r)}
                  </p>
                  {r.Candidate.IsKaraoke && (
                    <span className="flex-none rounded-full bg-emerald-500/15 px-2 py-0.5 text-[10px] font-medium tracking-wide text-emerald-300 uppercase">
                      {t("search.karaoke")}
                    </span>
                  )}
                </div>
                <p className="truncate text-xs text-neutral-400">
                  {resultArtist(r)} · {formatDuration(r.Candidate.Duration)}
                </p>
              </div>
              <input
                value={singers[id] ?? ""}
                onChange={(e) =>
                  setSingers((prev) => ({ ...prev, [id]: e.target.value }))
                }
                placeholder={t("search.singerPlaceholder")}
                className="w-24 flex-none rounded-xl border border-white/10 bg-black/20 px-2 py-1.5 text-sm outline-none focus:border-emerald-400/40"
              />
              <Button
                variant="primary"
                onClick={() => submit(r)}
                disabled={adding === id}
              >
                {adding === id ? t("search.adding") : t("search.add")}
              </Button>
            </div>
          );
        })}
      </div>
    </section>
  );
}
