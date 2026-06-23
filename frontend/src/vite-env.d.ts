/// <reference types="vite/client" />

interface ImportMetaEnv {
  // Override the cloud API base URL for local dev (e.g. http://localhost:8080).
  readonly VITE_ORPHEUS_API_URL?: string;
  // Shared host key sent on POST /sessions. Falls back to a dev key in source.
  readonly VITE_ORPHEUS_HOST_KEY?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
