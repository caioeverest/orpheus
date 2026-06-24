import { useEffect, useState } from "react";
import {
  App,
  Settings,
  API_BASE_URL,
  activeCreds,
  IS_DEV,
  devBackend,
  setDevBackend,
  type BackendHealth,
} from "../lib/api";
import { useT, type TFunc } from "../lib/i18n";
import MicSettings from "./MicSettings";
import ScoringSettings from "./ScoringSettings";
import Button from "./ui/Button";

interface Props {
  settings: Settings;
  onClose: () => void;
  onSave: (next: Settings) => Promise<void>;
}

type Tab = "playback" | "microphone" | "scoring" | "appearance" | "status";

const DEFAULTS = {
  gap: 20,
  countdown: 10,
  preload: 3,
  endTrim: 6,
  displayMode: "auto",
  icon: "icon",
  locale: "en",
};

const ICON_OPTIONS = [
  { key: "icon", labelKey: "settings.icon.classic", src: "/icons/icon.png" },
  {
    key: "icon_v2",
    labelKey: "settings.icon.alternate",
    src: "/icons/icon_v2.png",
  },
];

const clamp = (n: number, lo: number, hi: number) =>
  Math.min(hi, Math.max(lo, Number.isFinite(n) ? Math.round(n) : lo));

export default function SettingsPanel({ settings, onClose, onSave }: Props) {
  const t = useT();
  const [tab, setTab] = useState<Tab>("playback");
  const [gap, setGap] = useState(settings.GapSeconds);
  const [countdown, setCountdown] = useState(settings.CountdownSeconds);
  const [preload, setPreload] = useState(settings.PreloadCount);
  const [endTrim, setEndTrim] = useState(settings.EndTrimSeconds);
  const [displayMode, setDisplayMode] = useState(
    settings.DisplayMode || "auto",
  );
  const [iconChoice, setIconChoice] = useState(settings.IconChoice || "icon");
  const [locale, setLocale] = useState(settings.Locale || "en");
  const [saving, setSaving] = useState(false);
  const [version, setVersion] = useState("");

  useEffect(() => {
    App.Version()
      .then((v) =>
        setVersion(
          v.Mode && v.Mode !== "" ? `${v.Version} · ${v.Mode}` : v.Version,
        ),
      )
      .catch(() => setVersion(""));
  }, []);

  const reset = () => {
    setGap(DEFAULTS.gap);
    setCountdown(DEFAULTS.countdown);
    setPreload(DEFAULTS.preload);
    setEndTrim(DEFAULTS.endTrim);
    setDisplayMode(DEFAULTS.displayMode);
    setLocale(DEFAULTS.locale);
    pickIcon(DEFAULTS.icon);
  };

  const pickIcon = (choice: string) => {
    setIconChoice(choice);
    App.SetAppIcon(choice).catch(() => {});
  };

  const save = async () => {
    const safeGap = clamp(gap, 0, 120);
    const safePreload = clamp(preload, 0, 5);
    const safeCountdown = clamp(countdown, 0, Math.min(60, safeGap));
    setSaving(true);
    try {
      await onSave(
        new Settings({
          GapSeconds: safeGap,
          CountdownSeconds: safeCountdown,
          PreloadCount: safePreload,
          EndTrimSeconds: clamp(endTrim, 0, 60),
          DisplayMode: displayMode,
          IconChoice: iconChoice,
          Locale: locale,
        }),
      );
    } finally {
      setSaving(false);
    }
  };

  const countdownTooLong = countdown > gap;

  return (
    <div
      className="fixed inset-0 z-10 flex items-center justify-center bg-black/50 p-6 backdrop-blur-sm"
      onClick={onClose}
    >
      <div
        className="flex max-h-[85vh] w-full max-w-lg flex-col rounded-3xl border border-white/10 bg-neutral-900/90 p-6 shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        <h2 className="mb-4 text-lg font-semibold tracking-tight">
          {t("settings.title")}
        </h2>

        <div className="mb-4 flex gap-1 rounded-xl bg-black/20 p-1">
          <TabButton t={t} tab="playback" active={tab} onSelect={setTab} />
          <TabButton t={t} tab="microphone" active={tab} onSelect={setTab} />
          <TabButton t={t} tab="scoring" active={tab} onSelect={setTab} />
          <TabButton t={t} tab="appearance" active={tab} onSelect={setTab} />
          <TabButton t={t} tab="status" active={tab} onSelect={setTab} />
        </div>

        <div className="min-h-0 flex-1 overflow-y-auto pr-1">
          {tab === "playback" && (
            <div className="flex flex-col gap-4">
              <Field label={t("settings.gap")}>
                <NumberInput value={gap} min={0} max={120} onChange={setGap} />
              </Field>
              <Field label={t("settings.countdown")}>
                <NumberInput
                  value={countdown}
                  min={0}
                  max={60}
                  onChange={setCountdown}
                />
                {countdownTooLong && (
                  <span className="text-xs text-amber-400/90">
                    {t("settings.countdownWarn", { gap })}
                  </span>
                )}
              </Field>
              <Field label={t("settings.preload")}>
                <NumberInput
                  value={preload}
                  min={0}
                  max={5}
                  onChange={setPreload}
                />
              </Field>
              <Field label={t("settings.endTrim")}>
                <NumberInput
                  value={endTrim}
                  min={0}
                  max={60}
                  onChange={setEndTrim}
                />
                <span className="text-[11px] text-neutral-500">
                  {t("settings.endTrimHint")}
                </span>
              </Field>
              <Field label={t("settings.displayMode")}>
                <select
                  value={displayMode}
                  onChange={(e) => setDisplayMode(e.target.value)}
                  className="w-full rounded-xl border border-white/10 bg-black/20 px-3 py-2 text-sm outline-none focus:border-emerald-400/40"
                >
                  <option value="auto">{t("settings.display.auto")}</option>
                  <option value="single">{t("settings.display.single")}</option>
                  <option value="dual">{t("settings.display.dual")}</option>
                </select>
              </Field>
            </div>
          )}

          {tab === "microphone" && <MicSettings />}

          {tab === "status" && <StatusView t={t} />}

          {tab === "scoring" && <ScoringSettings />}

          {tab === "appearance" && (
            <div className="flex flex-col gap-4">
              <Field label={t("settings.appIcon")}>
                <div className="flex gap-3">
                  {ICON_OPTIONS.map((opt) => (
                    <button
                      key={opt.key}
                      type="button"
                      onClick={() => pickIcon(opt.key)}
                      className={`flex flex-1 flex-col items-center gap-2 rounded-2xl border p-3 transition ${
                        iconChoice === opt.key
                          ? "border-emerald-400/70 bg-emerald-500/10"
                          : "border-white/10 hover:bg-white/5"
                      }`}
                    >
                      <img
                        src={opt.src}
                        alt={t(opt.labelKey)}
                        className="h-16 w-16 rounded-xl object-cover"
                      />
                      <span className="text-xs text-neutral-300">
                        {t(opt.labelKey)}
                      </span>
                    </button>
                  ))}
                </div>
              </Field>
              <Field label={t("settings.language")}>
                <select
                  value={locale}
                  onChange={(e) => setLocale(e.target.value)}
                  className="w-full rounded-xl border border-white/10 bg-black/20 px-3 py-2 text-sm outline-none focus:border-emerald-400/40"
                >
                  <option value="en">English</option>
                  <option value="pt-BR">Português (Brasil)</option>
                </select>
              </Field>
            </div>
          )}
        </div>

        <div className="mt-5 flex items-center justify-between gap-2 border-t border-white/10 pt-4">
          <Button onClick={reset}>{t("settings.reset")}</Button>
          <div className="flex gap-2">
            <Button onClick={onClose}>{t("settings.cancel")}</Button>
            <Button variant="primary" onClick={save} disabled={saving}>
              {t("settings.save")}
            </Button>
          </div>
        </div>

        <div className="mt-4 text-center text-xs text-neutral-500">
          Orpheus{version ? ` · v${version}` : ""} — {t("app.karaoke")}
        </div>
      </div>
    </div>
  );
}

function StatusView({ t }: { t: TFunc }) {
  const [health, setHealth] = useState<BackendHealth | null>(null);
  const [state, setState] = useState<"checking" | "online" | "offline">(
    "checking",
  );
  const creds = activeCreds();

  const probe = () => {
    setState("checking");
    App.Health()
      .then((h) => {
        setHealth(h);
        setState("online");
      })
      .catch(() => {
        setHealth(null);
        setState("offline");
      });
  };

  useEffect(probe, []);

  const dot =
    state === "online"
      ? "bg-emerald-400"
      : state === "offline"
        ? "bg-rose-400"
        : "bg-amber-400";

  return (
    <div className="flex flex-col gap-3">
      <StatusRow label={t("status.connection")}>
        <span className="flex items-center gap-2">
          <span className={`h-2 w-2 rounded-full ${dot}`} />
          {t(
            state === "online"
              ? "status.online"
              : state === "offline"
                ? "status.offline"
                : "status.checking",
          )}
        </span>
      </StatusRow>
      <StatusRow label={t("status.backend")}>
        <span className="truncate font-mono text-xs">{API_BASE_URL}</span>
      </StatusRow>
      {IS_DEV && (
        <StatusRow label={t("status.backendPicker")}>
          <span className="flex gap-1">
            {(["prod", "local"] as const).map((opt) => (
              <button
                key={opt}
                onClick={() => devBackend() !== opt && setDevBackend(opt)}
                className={`rounded-lg px-2.5 py-1 text-xs transition ${
                  devBackend() === opt
                    ? "bg-emerald-500/20 text-emerald-300"
                    : "text-neutral-400 hover:bg-white/5"
                }`}
              >
                {t(opt === "prod" ? "status.prod" : "status.local")}
              </button>
            ))}
          </span>
        </StatusRow>
      )}
      <StatusRow label={t("status.database")}>
        {health ? health.db : "—"}
      </StatusRow>
      <StatusRow label={t("status.mode")}>
        {health ? health.mode : "—"}
      </StatusRow>
      <StatusRow label={t("status.serverVersion")}>
        {health ? health.version : "—"}
      </StatusRow>
      <StatusRow label={t("status.session")}>
        {creds && creds.sessionId > 0
          ? `#${creds.sessionId}`
          : t("status.none")}
      </StatusRow>
      <button
        onClick={probe}
        className="mt-1 self-start rounded-lg border border-white/10 px-3 py-1.5 text-xs text-neutral-300 transition hover:bg-white/5"
      >
        {t("status.refresh")}
      </button>
    </div>
  );
}

function StatusRow({
  label,
  children,
}: {
  label: string;
  children: React.ReactNode;
}) {
  return (
    <div className="flex items-center justify-between gap-3 rounded-xl border border-white/10 bg-white/[0.03] px-3 py-2 text-sm">
      <span className="text-xs text-neutral-400">{label}</span>
      <span className="min-w-0 text-right text-neutral-100">{children}</span>
    </div>
  );
}

function TabButton({
  t,
  tab,
  active,
  onSelect,
}: {
  t: TFunc;
  tab: Tab;
  active: Tab;
  onSelect: (tab: Tab) => void;
}) {
  return (
    <button
      onClick={() => onSelect(tab)}
      className={`flex-1 rounded-lg px-3 py-1.5 text-xs font-medium transition ${
        active === tab
          ? "bg-white/10 text-neutral-100"
          : "text-neutral-400 hover:text-neutral-200"
      }`}
    >
      {t(`settings.section.${tab}`)}
    </button>
  );
}

function Field({
  label,
  children,
}: {
  label: string;
  children: React.ReactNode;
}) {
  return (
    <label className="flex flex-col gap-1.5">
      <span className="text-xs text-neutral-400">{label}</span>
      {children}
    </label>
  );
}

function NumberInput({
  value,
  min,
  max,
  onChange,
}: {
  value: number;
  min: number;
  max: number;
  onChange: (n: number) => void;
}) {
  return (
    <input
      type="number"
      min={min}
      max={max}
      value={value}
      onChange={(e) => onChange(Number(e.target.value))}
      className="w-full rounded-lg border border-white/10 bg-black/20 px-3 py-2 text-sm outline-none focus:border-emerald-400/40"
    />
  );
}
