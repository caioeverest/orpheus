export interface PerfSample {
  tMs: number;
  freqHz: number | null;
  rms: number;
}

export interface ScoreResult {
  overall: number;
  pitch: number;
  energy: number;
  timing: number;
}

// ScoringParams are the user-tunable dials of the heuristic scorer.
export interface ScoringParams {
  weightPitch: number;
  weightEnergy: number;
  weightTiming: number;
  // pitchFreeCents: frame-to-frame wobble (cents) ignored before penalizing.
  pitchFreeCents: number;
  // pitchSoftness: divisor on the wobble beyond the free band (higher = softer).
  pitchSoftness: number;
  // voicedTarget: fraction of the song voiced to earn full energy.
  voicedTarget: number;
  // continuityFreeRatio: longest-silence fraction of the span allowed for free.
  continuityFreeRatio: number;
}

export const DEFAULT_SCORING: ScoringParams = {
  weightPitch: 0.45,
  weightEnergy: 0.35,
  weightTiming: 0.2,
  pitchFreeCents: 30,
  pitchSoftness: 2,
  voicedTarget: 0.6,
  continuityFreeRatio: 0.25,
};

// Scorer is the seam for future scorers (e.g. a reference-melody DTW matcher).
// The heuristic below needs no reference track, like real karaoke hardware.
export interface Scorer {
  score(samples: PerfSample[]): ScoreResult;
}

export class HeuristicScorer implements Scorer {
  private readonly p: ScoringParams;

  constructor(params: Partial<ScoringParams> = {}) {
    this.p = { ...DEFAULT_SCORING, ...params };
  }

  score(samples: PerfSample[]): ScoreResult {
    if (samples.length === 0) {
      return { overall: 0, pitch: 0, energy: 0, timing: 0 };
    }
    const voiced = samples.filter((s) => s.freqHz !== null);
    const voicedFraction = voiced.length / samples.length;

    const pitch = pitchStability(
      voiced,
      this.p.pitchFreeCents,
      this.p.pitchSoftness,
    );
    const target = Math.max(0.05, this.p.voicedTarget);
    const energy = clamp((voicedFraction / target) * 100);
    const timing = continuity(samples, this.p.continuityFreeRatio);

    const sum = this.p.weightPitch + this.p.weightEnergy + this.p.weightTiming;
    const w =
      sum > 0
        ? {
            pitch: this.p.weightPitch / sum,
            energy: this.p.weightEnergy / sum,
            timing: this.p.weightTiming / sum,
          }
        : { pitch: 0.45, energy: 0.35, timing: 0.2 };

    const overall = w.pitch * pitch + w.energy * energy + w.timing * timing;

    return {
      overall: Math.round(clamp(overall)),
      pitch: Math.round(pitch),
      energy: Math.round(energy),
      timing: Math.round(timing),
    };
  }
}

function clamp(n: number): number {
  return Math.max(0, Math.min(100, n));
}

function cents(freq: number): number {
  return 1200 * Math.log2(freq / 55);
}

function pitchStability(
  voiced: PerfSample[],
  freeCents: number,
  softness: number,
): number {
  if (voiced.length < 8) return 0;
  const deltas: number[] = [];
  for (let i = 1; i < voiced.length; i++) {
    const a = voiced[i - 1].freqHz;
    const b = voiced[i].freqHz;
    if (a && b) deltas.push(Math.abs(cents(b) - cents(a)));
  }
  if (deltas.length === 0) return 0;
  deltas.sort((x, y) => x - y);
  const median = deltas[Math.floor(deltas.length / 2)];
  const penalty = Math.max(0, median - freeCents) / Math.max(0.25, softness);
  return clamp(100 - penalty);
}

function continuity(samples: PerfSample[], freeRatio: number): number {
  const first = samples.findIndex((s) => s.freqHz !== null);
  if (first < 0) return 0;
  const last = samples.length - 1;
  const spanMs = Math.max(1, samples[last].tMs - samples[first].tMs);

  let longestGap = 0;
  let gapStart: number | null = null;
  for (let i = first; i <= last; i++) {
    if (samples[i].freqHz === null) {
      if (gapStart === null) gapStart = samples[i].tMs;
    } else if (gapStart !== null) {
      longestGap = Math.max(longestGap, samples[i].tMs - gapStart);
      gapStart = null;
    }
  }
  if (gapStart !== null) {
    longestGap = Math.max(longestGap, samples[last].tMs - gapStart);
  }

  // Silence up to freeRatio of the span is free; beyond that the penalty ramps
  // to zero at a full-span gap.
  const free = Math.min(0.95, Math.max(0, freeRatio));
  const gapRatio = longestGap / spanMs;
  const over = Math.max(0, gapRatio - free);
  return clamp(100 - (over / (1 - free)) * 100);
}
