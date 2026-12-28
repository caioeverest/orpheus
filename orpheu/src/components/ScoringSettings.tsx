import { useState, type ReactNode } from "react";
import {
  getScoringPrefs,
  resetScoringPrefs,
  setScoringPrefs,
} from "../lib/scoringPrefs";
import type { ScoringParams } from "../lib/scoring";
import { useT } from "../lib/i18n";
import Button from "./ui/Button";

export default function ScoringSettings() {
  const t = useT();
  const [prefs, setPrefs] = useState(getScoringPrefs);
  const update = (patch: Partial<ScoringParams>) =>
    setPrefs(setScoringPrefs(patch));

  const pct = (n: number) => Math.round(n * 100);

  return (
    <div className="flex flex-col gap-4">
      <p className="text-xs text-neutral-500">{t("scoring.hint")}</p>

      <Group
        title={t("scoring.group.weights")}
        note={t("scoring.group.weightsNote")}
      >
        <Slider
          label={t("scoring.weightPitch")}
          description={t("scoring.weightPitchDesc")}
          valueLabel={`${pct(prefs.weightPitch)}`}
          value={pct(prefs.weightPitch)}
          min={0}
          max={100}
          step={5}
          onChange={(v) => update({ weightPitch: v / 100 })}
        />
        <Slider
          label={t("scoring.weightEnergy")}
          description={t("scoring.weightEnergyDesc")}
          valueLabel={`${pct(prefs.weightEnergy)}`}
          value={pct(prefs.weightEnergy)}
          min={0}
          max={100}
          step={5}
          onChange={(v) => update({ weightEnergy: v / 100 })}
        />
        <Slider
          label={t("scoring.weightTiming")}
          description={t("scoring.weightTimingDesc")}
          valueLabel={`${pct(prefs.weightTiming)}`}
          value={pct(prefs.weightTiming)}
          min={0}
          max={100}
          step={5}
          onChange={(v) => update({ weightTiming: v / 100 })}
        />
      </Group>

      <Group title={t("scoring.group.pitch")}>
        <Slider
          label={t("scoring.pitchTolerance")}
          description={t("scoring.pitchToleranceDesc")}
          valueLabel={`${prefs.pitchFreeCents}`}
          value={prefs.pitchFreeCents}
          min={0}
          max={100}
          step={5}
          onChange={(v) => update({ pitchFreeCents: v })}
        />
        <Slider
          label={t("scoring.pitchLeniency")}
          description={t("scoring.pitchLeniencyDesc")}
          valueLabel={prefs.pitchSoftness.toFixed(2)}
          value={prefs.pitchSoftness}
          min={0.5}
          max={5}
          step={0.25}
          onChange={(v) => update({ pitchSoftness: v })}
        />
      </Group>

      <Group title={t("scoring.group.energy")}>
        <Slider
          label={t("scoring.voicedTarget", {
            percent: pct(prefs.voicedTarget),
          })}
          description={t("scoring.voicedTargetDesc")}
          value={pct(prefs.voicedTarget)}
          min={10}
          max={100}
          step={5}
          onChange={(v) => update({ voicedTarget: v / 100 })}
        />
      </Group>

      <Group title={t("scoring.group.timing")}>
        <Slider
          label={t("scoring.allowedSilence", {
            percent: pct(prefs.continuityFreeRatio),
          })}
          description={t("scoring.allowedSilenceDesc")}
          value={pct(prefs.continuityFreeRatio)}
          min={0}
          max={90}
          step={5}
          onChange={(v) => update({ continuityFreeRatio: v / 100 })}
        />
      </Group>

      <Button
        className="self-start"
        onClick={() => setPrefs(resetScoringPrefs())}
      >
        {t("scoring.reset")}
      </Button>
    </div>
  );
}

function Group({
  title,
  note,
  children,
}: {
  title: string;
  note?: string;
  children: ReactNode;
}) {
  return (
    <div className="flex flex-col gap-3 rounded-2xl border border-white/10 bg-white/[0.02] p-3">
      <div>
        <h3 className="text-[10px] font-semibold tracking-widest text-emerald-300/80 uppercase">
          {title}
        </h3>
        {note && <p className="mt-0.5 text-[11px] text-neutral-500">{note}</p>}
      </div>
      {children}
    </div>
  );
}

function Slider({
  label,
  description,
  valueLabel,
  value,
  min,
  max,
  step,
  onChange,
}: {
  label: string;
  description?: string;
  valueLabel?: string;
  value: number;
  min: number;
  max: number;
  step: number;
  onChange: (n: number) => void;
}) {
  return (
    <label className="flex flex-col gap-1">
      <span className="flex justify-between text-xs text-neutral-300">
        <span>{label}</span>
        {valueLabel !== undefined && (
          <span className="text-neutral-400 tabular-nums">{valueLabel}</span>
        )}
      </span>
      <input
        type="range"
        min={min}
        max={max}
        step={step}
        value={value}
        onChange={(e) => onChange(Number(e.target.value))}
        className="w-full accent-emerald-500"
      />
      {description && (
        <span className="text-[11px] leading-snug text-neutral-500">
          {description}
        </span>
      )}
    </label>
  );
}
