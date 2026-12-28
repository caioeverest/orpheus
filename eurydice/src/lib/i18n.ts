// Minimal i18n for the guest app. The locale is the host's UI language,
// carried on the session and returned by the token resolve, so the invite
// pages render in the same language the host picked in the desktop GUI.

export type Locale = "en" | "pt-BR";
type Vars = Record<string, string | number>;
export type T = (key: string, vars?: Vars) => string;

const dictionaries: Record<Locale, Record<string, string>> = {
  en: {
    "name.subtitle": "Join the party and queue your songs.",
    "name.prompt": "What should we call you?",
    "name.placeholder": "Your name",
    "name.submit": "Let's sing",
    "name.joining": "Joining…",
    "name.errorJoin": "Could not join",

    "nowplaying.idle": "Nothing playing yet",
    "nowplaying.idleHint": "Add a song to get things started",
    "nowplaying.onMic": "{name} on the mic",
    "common.position": "You're #{n}",

    "search.placeholder": "Search for a song",
    "search.go": "Go",
    "search.empty": "Search YouTube for any song to add it to the queue.",
    "search.failed": "Search failed",
    "search.addError": "Could not add song",
    "search.addTitle": "Add to the queue?",
    "search.singWithMore": "Sing with more people",
    "search.singWithSearch": "Search for a person",
    "search.noPeople": "No one found",
    "search.addConfirm": "Add",
    "search.addCancel": "Cancel",
    "aria.add": "Add {title}",
    "aria.preview": "Preview {title}",

    "mysongs.empty":
      "You haven't queued any songs yet. Head to Search to add one.",
    "mysongs.removeError": "Could not remove",
    "aria.remove": "Remove {title}",

    "tab.search": "Search",
    "tab.mine": "My songs",
    "tab.mineCount": "My songs ({n})",
    "tab.queue": "Queue",
    "tab.ranking": "Ranking",

    "name.taken":
      "That name is already taken. Add your surname or initials so everyone can tell you apart.",

    "queue.nowPlaying": "On stage now",
    "queue.next": "Up next",
    "queue.you": "You",
    "queue.line": "{n} in line",
    "queue.empty": "The line is empty. Add a song from Search to get started.",

    "ranking.empty": "No scores yet. Sing a song to get on the board.",
    "ranking.songOne": "song",
    "ranking.songMany": "songs",
    "ranking.total": "total",
    "ranking.you": "You",

    "upnext.title": "You're up next!",
    "upnext.body": "{title} is next — grab the mic.",

    "app.loading": "Loading…",
    "app.errMissing": "Scan the QR code on the karaoke screen to join.",
    "app.errEnded": "This party has ended or the link is invalid.",
    "app.endedTitle": "This party has ended",
    "app.endedHint":
      "The host closed this session, so you can't add songs anymore.",
  },
  "pt-BR": {
    "name.subtitle": "Entre na festa e adicione suas músicas.",
    "name.prompt": "Como podemos te chamar?",
    "name.placeholder": "Seu nome",
    "name.submit": "Bora cantar",
    "name.joining": "Entrando…",
    "name.errorJoin": "Não foi possível entrar",

    "nowplaying.idle": "Nada tocando ainda",
    "nowplaying.idleHint": "Adicione uma música para começar",
    "nowplaying.onMic": "{name} no microfone",
    "common.position": "Você é o #{n}",

    "search.placeholder": "Buscar uma música",
    "search.go": "Buscar",
    "search.empty":
      "Pesquise qualquer música no YouTube para adicionar à fila.",
    "search.failed": "Falha na busca",
    "search.addError": "Não foi possível adicionar a música",
    "search.addTitle": "Adicionar à fila?",
    "search.singWithMore": "Cantar com mais pessoas",
    "search.singWithSearch": "Buscar pessoa",
    "search.noPeople": "Ninguém encontrado",
    "search.addConfirm": "Adicionar",
    "search.addCancel": "Cancelar",
    "aria.add": "Adicionar {title}",
    "aria.preview": "Pré-visualizar {title}",

    "mysongs.empty":
      "Você ainda não adicionou músicas. Vá em Buscar para adicionar uma.",
    "mysongs.removeError": "Não foi possível remover",
    "aria.remove": "Remover {title}",

    "tab.search": "Buscar",
    "tab.mine": "Minhas músicas",
    "tab.mineCount": "Minhas músicas ({n})",
    "tab.queue": "Fila",
    "tab.ranking": "Ranking",

    "name.taken":
      "Esse nome já está em uso. Adicione seu sobrenome ou as iniciais para te diferenciarem.",

    "queue.nowPlaying": "No palco agora",
    "queue.next": "A seguir",
    "queue.you": "Você",
    "queue.line": "{n}º na fila",
    "queue.empty": "A fila está vazia. Adicione uma música em Buscar.",

    "ranking.empty": "Sem pontuações ainda. Cante para entrar no ranking.",
    "ranking.songOne": "música",
    "ranking.songMany": "músicas",
    "ranking.total": "total",
    "ranking.you": "Você",

    "upnext.title": "É a sua vez!",
    "upnext.body": "{title} é a próxima — pegue o microfone.",

    "app.loading": "Carregando…",
    "app.errMissing": "Escaneie o QR code na tela do karaokê para entrar.",
    "app.errEnded": "Esta festa terminou ou o link é inválido.",
    "app.endedTitle": "Esta festa terminou",
    "app.endedHint":
      "O anfitrião encerrou esta sessão, então você não pode mais adicionar músicas.",
  },
};

export function normalizeLocale(value: string | undefined): Locale {
  return value === "pt-BR" ? "pt-BR" : "en";
}

export function makeT(locale: Locale): T {
  const table = dictionaries[locale] ?? dictionaries.en;
  return (key, vars) => {
    let out = table[key] ?? dictionaries.en[key] ?? key;
    if (vars) {
      for (const k of Object.keys(vars)) {
        out = out.split(`{${k}}`).join(String(vars[k]));
      }
    }
    return out;
  };
}
