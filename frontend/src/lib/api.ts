import { App } from "../../bindings/github.com/caioeverest/orpheus/internal/app";
import {
  QueueItem,
  QueueStatus,
  Session,
  Settings,
} from "../../bindings/github.com/caioeverest/orpheus/internal/domain/models";
import {
  AddInput,
  LeaderboardEntry,
  SearchResult,
  SessionSummary,
} from "../../bindings/github.com/caioeverest/orpheus/internal/usecase/models";

export {
  App,
  AddInput,
  QueueItem,
  QueueStatus,
  Session,
  Settings,
  SearchResult,
  LeaderboardEntry,
  SessionSummary,
};

export function resultArtwork(r: SearchResult): string {
  return r.Metadata.ArtworkURL || r.Candidate.ThumbnailURL;
}

export function resultTitle(r: SearchResult): string {
  return r.Metadata.Title || r.Candidate.Title;
}

export function resultArtist(r: SearchResult): string {
  return r.Metadata.Artist || r.Candidate.Channel;
}

export function formatDuration(ns: number): string {
  const total = Math.max(0, Math.round(ns / 1e9));
  const m = Math.floor(total / 60);
  const s = total % 60;
  return `${m}:${s.toString().padStart(2, "0")}`;
}
