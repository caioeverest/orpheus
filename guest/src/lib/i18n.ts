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
    "aria.add": "Add {title}",

    "mysongs.empty":
      "You haven't queued any songs yet. Head to Search to add one.",
    "mysongs.removeError": "Could not remove",
    "aria.remove": "Remove {title}",

    "notify.iosPrefix": "📲 To get buzzed when you're up, tap ",
    "notify.iosAction": "Share → Add to Home Screen",
    "notify.iosSuffix":
      ", then open Orpheus from your home screen. Until then we'll flash a banner in-app.",
    "notify.unsupported":
      "This browser can't send lock-screen alerts — keep this tab open and we'll flash a banner when you're next.",
    "notify.subscribed": "🔔 You'll get a buzz right before your turn.",
    "notify.denied":
      "Notifications are blocked. Enable them in your browser settings to get buzzed before your turn.",
    "notify.enabling": "Enabling…",
    "notify.cta": "🔔 Notify me when I'm up",
    "notify.error": "Couldn't enable notifications. Try again.",

    "upnext.title": "You're up next!",
    "upnext.hint": "Get to the stage — your song is about to start.",
    "common.dismiss": "Dismiss",

    "tab.search": "Search",
    "tab.mine": "My songs",
    "tab.mineCount": "My songs ({n})",

    "app.loading": "Loading…",
    "app.errMissing": "Missing session — rescan the QR.",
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
    "aria.add": "Adicionar {title}",

    "mysongs.empty":
      "Você ainda não adicionou músicas. Vá em Buscar para adicionar uma.",
    "mysongs.removeError": "Não foi possível remover",
    "aria.remove": "Remover {title}",

    "notify.iosPrefix": "📲 Para ser avisado quando for sua vez, toque em ",
    "notify.iosAction": "Compartilhar → Adicionar à Tela de Início",
    "notify.iosSuffix":
      ", e abra o Orpheus pela tela de início. Até lá, mostraremos um aviso no app.",
    "notify.unsupported":
      "Este navegador não envia alertas na tela de bloqueio — deixe esta aba aberta e mostraremos um aviso quando for sua vez.",
    "notify.subscribed": "🔔 Você receberá um aviso pouco antes da sua vez.",
    "notify.denied":
      "As notificações estão bloqueadas. Ative-as nas configurações do navegador para ser avisado antes da sua vez.",
    "notify.enabling": "Ativando…",
    "notify.cta": "🔔 Avise-me quando for minha vez",
    "notify.error": "Não foi possível ativar as notificações. Tente novamente.",

    "upnext.title": "Você é o próximo!",
    "upnext.hint": "Vá para o palco — sua música está prestes a começar.",
    "common.dismiss": "Dispensar",

    "tab.search": "Buscar",
    "tab.mine": "Minhas músicas",
    "tab.mineCount": "Minhas músicas ({n})",

    "app.loading": "Carregando…",
    "app.errMissing": "Sessão ausente — escaneie o QR novamente.",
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
