/// <reference types="vite/client" />

interface ImportMetaEnv {
  // Override the cloud API base URL for local dev (e.g. http://localhost:8080).
  readonly VITE_ORPHEUS_API_URL?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
