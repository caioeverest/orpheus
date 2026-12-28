import { useEffect } from "react";
import { subscribeToQueue } from "../../../shared/sessionEvents";
import { accessToken, sseURL, type QueueItem } from "./api";

export function useSessionEvents(
  sessionID: number | null,
  onItems: (items: QueueItem[]) => void,
) {
  const token = accessToken();
  useEffect(() => {
    if (sessionID && token)
      return subscribeToQueue(sseURL(sessionID, token), onItems);
  }, [sessionID, token, onItems]);
}
