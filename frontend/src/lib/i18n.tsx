import { createContext, useContext, type ReactNode } from "react";

export type Locale = "en" | "pt-BR";

type Vars = Record<string, string | number>;

export const dictionaries: Record<Locale, Record<string, string>> = {
  en: {
    "app.karaoke": "Karaoke",
    "nav.play": "▶ Play",
    "nav.manage": "☰ Manage",
    "nav.leaderboard": "Leaderboard",
    "nav.settings": "Settings",
    "nav.endSession": "End session",
    "nav.sessions": "Sessions",
    "nav.invite": "Invite",
    "nav.lounge": "Lounge",
    "login.subtitle": "Sign in to host karaoke.",
    "login.username": "Username",
    "login.password": "Password",
    "login.signIn": "Sign in",
    "login.signingIn": "Signing in…",
    "login.changeSubtitle":
      "Your account requires a new password before you continue.",
    "login.currentPassword": "Current password",
    "login.newPassword": "New password",
    "login.confirm": "Confirm new password",
    "login.changePassword": "Change password",
    "login.changing": "Saving…",
    "login.failed": "Invalid username or password.",
    "login.changeFailed": "Couldn’t change the password.",
    "login.mismatch": "The passwords don’t match.",
    "login.tooShort": "Use at least 8 characters.",
    "login.logout": "Log out",
    "qr.title": "Scan to join",
    "qr.hint": "Open your phone camera and scan to add songs from your seat.",
    "qr.copy": "Copy link",
    "qr.copied": "Copied!",
    "session.line": "Session #{id} · started {time}",
    "sessions.title": "Sessions",
    "sessions.empty": "No sessions yet.",
    "sessions.active": "Active",
    "sessions.restart": "Restart",
    "sessions.end": "End",
    "sessions.restartHint":
      "Reopens the session and requeues its songs to play again.",

    "lounge.title": "Orpheus Lounge",
    "lounge.tagline":
      "Welcome back. Resume an old night below or start a new one.",
    "lounge.start": "Start session",
    "lounge.starting": "Starting…",
    "lounge.backToSession": "Back to session #{id}",
    "lounge.open": "Open",
    "lounge.opening": "Opening…",
    "lounge.empty": "No sessions yet — start the first one.",
    "lounge.songOne": "song",
    "lounge.songMany": "songs",
    "lounge.sungOne": "sung",
    "lounge.sungMany": "sung",
    "lounge.guestOne": "guest",
    "lounge.guestMany": "guests",
    "lounge.noScores": "No scores yet",
    "lounge.eyebrow": "Karaoke host",
    "lounge.recent": "Recent nights",
    "lounge.glance": "At a glance",
    "lounge.acrossNights": "Across the nights below",
    "lounge.nights": "Nights",
    "lounge.songsLabel": "Songs",
    "lounge.sungLabel": "Sung",
    "lounge.guestsLabel": "Guests",
    "lounge.topSingers": "Top singers",

    "search.placeholder": "Search for a song…",
    "search.searching": "searching…",
    "search.search": "Search",
    "search.prompt": "Type a song and press Enter to search YouTube.",
    "search.error":
      "Couldn’t reach search. Check your connection (and that yt-dlp is available), then try again.",
    "search.noResults": "No results for “{query}”.",
    "search.karaoke": "Karaoke",
    "search.add": "Add",
    "search.adding": "Adding…",
    "search.addError": "Could not add the song.",
    "search.pickTitle": "Who's singing?",
    "search.pickSearch": "Search guests or type a new name…",
    "search.pickNew": "Add “{name}” as a new guest",
    "search.pickSolo": "Singing solo — nobody else picked",
    "search.pickEmpty": "No guests yet",

    "queue.title": "Queue",
    "queue.count": "{count} songs",
    "queue.empty": "The queue is empty. Search and add a song.",
    "queue.upNext": "Up next",
    "queue.remove": "Remove",
    "queue.moveUp": "Move up",
    "queue.moveDown": "Move down",
    "queue.points": "{score} pts",
    "status.queued": "queued",
    "status.playing": "playing",
    "status.done": "done",
    "status.skipped": "skipped",

    "settings.title": "Settings",
    "settings.gap": "Gap between songs (seconds)",
    "settings.countdown": "Next-song countdown (seconds)",
    "settings.countdownWarn":
      "Countdown is longer than the gap — it will be capped at {gap}s.",
    "settings.preload": "Songs to preload",
    "settings.endTrim": "End trim (seconds)",
    "settings.endTrimHint":
      "End each song this many seconds early to skip trailing silence. 0 = off.",
    "settings.displayMode": "Display mode",
    "settings.display.auto": "Auto",
    "settings.display.single": "Single screen",
    "settings.display.dual": "Dual screen",
    "settings.appIcon": "App icon",
    "settings.icon.classic": "Classic",
    "settings.icon.alternate": "Alternate",
    "settings.language": "Language",
    "settings.reset": "Reset to defaults",
    "settings.cancel": "Cancel",
    "settings.save": "Save",
    "settings.section.playback": "Playback",
    "settings.section.microphone": "Microphone",
    "settings.section.scoring": "Scoring",
    "settings.section.appearance": "Appearance",
    "settings.section.status": "Status",
    "status.connection": "Connection",
    "status.online": "Online",
    "status.offline": "Offline",
    "status.checking": "Checking…",
    "status.backend": "Backend URL",
    "status.backendPicker": "Backend (dev)",
    "status.prod": "Production",
    "status.local": "Local",
    "status.database": "Database",
    "status.mode": "Mode",
    "status.serverVersion": "Server version",
    "status.session": "Active session",
    "status.none": "None",
    "status.refresh": "Refresh",
    "scoring.hint":
      "Tune how performances are scored. Changes apply to the next song.",
    "scoring.weightPitch": "Pitch weight",
    "scoring.weightEnergy": "Energy weight",
    "scoring.weightTiming": "Timing weight",
    "scoring.pitchTolerance": "Pitch tolerance (cents)",
    "scoring.pitchLeniency": "Pitch leniency",
    "scoring.voicedTarget": "Voice activity target ({percent}%)",
    "scoring.allowedSilence": "Allowed silence ({percent}%)",
    "scoring.reset": "Reset scoring",
    "scoring.group.weights": "Weights",
    "scoring.group.weightsNote":
      "Balance of the three components (auto-normalized).",
    "scoring.group.pitch": "Pitch",
    "scoring.group.energy": "Energy",
    "scoring.group.timing": "Timing",
    "scoring.weightPitchDesc":
      "How much pitch accuracy counts toward the score.",
    "scoring.weightEnergyDesc": "How much singing out (vocal presence) counts.",
    "scoring.weightTimingDesc": "How much steady, continuous singing counts.",
    "scoring.pitchToleranceDesc":
      "Wobble (in cents) ignored before pitch is penalized — higher is more forgiving.",
    "scoring.pitchLeniencyDesc":
      "How gently drift beyond the tolerance is penalized — higher is softer.",
    "scoring.voicedTargetDesc":
      "Share of the song you should be singing to earn full energy points.",
    "scoring.allowedSilenceDesc":
      "Longest pause (as % of the song) allowed before timing drops.",
    "notice.dualUnavailable":
      "Dual-screen is selected, but only one display was detected — playing in this window.",
    "notice.dismiss": "Dismiss",

    "mic.title": "Microphone",
    "mic.systemDefault": "System default",
    "mic.allow": "Allow microphone to list devices",
    "mic.monitor": "Hear my microphone (monitor)",
    "mic.volume": "Monitor volume — {percent}%",
    "mic.test": "▶ Test microphone",
    "mic.stopTest": "■ Stop test",
    "mic.label": "Microphone {n}",
    "mic.feedbackWarn":
      "You should hear yourself. Use headphones to avoid feedback.",

    "play.idleTitle": "Nothing playing",
    "play.idleHint": "Add songs from Manage to begin.",
    "play.retry": "Retry",
    "play.skip": "Skip",
    "play.start": "Start playing",
    "error.embedTitle": "This video can’t be embedded",
    "error.embedHint":
      "Its uploader disabled playback on other sites. Skip it, or choose a different version from Manage.",
    "error.unavailableTitle": "Video not available",
    "error.unavailableHint":
      "It may have been removed, made private, or is blocked in your region.",
    "error.invalidTitle": "Invalid video",
    "error.invalidHint": "The video link looks invalid — try another result.",
    "error.startHint":
      "The player couldn’t start. Check your connection, then retry.",
    "error.genericTitle": "This video couldn’t be played",
    "error.genericHint": "It may be unavailable or blocked from embedding.",

    "transport.play": "Play",
    "transport.start": "Start",
    "transport.pause": "Pause",
    "transport.restart": "Restart",
    "transport.stop": "Stop",
    "transport.skip": "Skip",

    "score.scoring": "Scoring…",
    "score.calculating": "Calculating your score",
    "score.noMic": "No microphone — not scored",
    "score.pitch": "Pitch",
    "score.energy": "Energy",
    "score.timing": "Timing",
    "score.rating.perfect": "PERFECT!",
    "score.rating.amazing": "Amazing!",
    "score.rating.great": "Great!",
    "score.rating.good": "Good",
    "score.rating.ok": "Not bad",
    "score.rating.practice": "Keep practicing",

    "presenter.nowPlaying": "Now playing",
    "presenter.idle": "Idle",
    "presenter.upNext": "Up next: {title}",
    "presenter.endOfQueue": "end of queue",

    "countdown.upNext": "Up next",
    "countdown.seconds": "{seconds}s",

    "leaderboard.title": "Leaderboard",
    "leaderboard.empty": "No scores yet this session.",
    "leaderboard.singer": "Singer",
    "leaderboard.songs": "Songs",
    "leaderboard.avg": "Avg",
    "leaderboard.close": "Close",
    "leaderboard.songOne": "song",
    "leaderboard.songMany": "songs",
    "leaderboard.total": "total",
    "score.points": "points",
    "countdown.finishing": "Finishing up",
    "countdown.endTitle": "End of queue",
    "presenter.statusNextIn": "Next up in {seconds}s",
    "presenter.statusPaused": "Paused",
    "presenter.statusPlaying": "Playing",
    "presenter.upNextLabel": "Up next:",
    "presenter.queueEmpty": "Queue is empty",
    "strip.now": "Now",
  },
  "pt-BR": {
    "app.karaoke": "Karaokê",
    "nav.play": "▶ Tocar",
    "nav.manage": "☰ Gerenciar",
    "nav.leaderboard": "Ranking",
    "nav.settings": "Configurações",
    "nav.endSession": "Encerrar sessão",
    "nav.sessions": "Sessões",
    "nav.invite": "Convidar",
    "nav.lounge": "Lounge",
    "login.subtitle": "Entre para comandar o karaokê.",
    "login.username": "Usuário",
    "login.password": "Senha",
    "login.signIn": "Entrar",
    "login.signingIn": "Entrando…",
    "login.changeSubtitle":
      "Sua conta exige uma nova senha antes de continuar.",
    "login.currentPassword": "Senha atual",
    "login.newPassword": "Nova senha",
    "login.confirm": "Confirmar nova senha",
    "login.changePassword": "Trocar senha",
    "login.changing": "Salvando…",
    "login.failed": "Usuário ou senha inválidos.",
    "login.changeFailed": "Não foi possível trocar a senha.",
    "login.mismatch": "As senhas não coincidem.",
    "login.tooShort": "Use pelo menos 8 caracteres.",
    "login.logout": "Sair",
    "qr.title": "Escaneie para entrar",
    "qr.hint": "Abra a câmera do celular e escaneie para adicionar músicas.",
    "qr.copy": "Copiar link",
    "qr.copied": "Copiado!",
    "session.line": "Sessão #{id} · iniciada {time}",
    "sessions.title": "Sessões",
    "sessions.empty": "Nenhuma sessão ainda.",
    "sessions.active": "Ativa",
    "sessions.restart": "Reiniciar",
    "sessions.end": "Encerrar",
    "sessions.restartHint":
      "Reabre a sessão e recoloca as músicas na fila para tocar de novo.",

    "lounge.title": "Lounge do Orpheus",
    "lounge.tagline":
      "Bem-vindo de volta. Retome uma noite antiga abaixo ou inicie uma nova.",
    "lounge.start": "Iniciar sessão",
    "lounge.starting": "Iniciando…",
    "lounge.backToSession": "Voltar para a sessão #{id}",
    "lounge.open": "Abrir",
    "lounge.opening": "Abrindo…",
    "lounge.empty": "Nenhuma sessão ainda — inicie a primeira.",
    "lounge.songOne": "música",
    "lounge.songMany": "músicas",
    "lounge.sungOne": "cantada",
    "lounge.sungMany": "cantadas",
    "lounge.guestOne": "convidado",
    "lounge.guestMany": "convidados",
    "lounge.noScores": "Sem pontuações ainda",
    "lounge.eyebrow": "Anfitrião do karaokê",
    "lounge.recent": "Noites recentes",
    "lounge.glance": "Visão geral",
    "lounge.acrossNights": "Nas noites abaixo",
    "lounge.nights": "Noites",
    "lounge.songsLabel": "Músicas",
    "lounge.sungLabel": "Cantadas",
    "lounge.guestsLabel": "Convidados",
    "lounge.topSingers": "Melhores vozes",

    "search.placeholder": "Buscar uma música…",
    "search.searching": "buscando…",
    "search.search": "Buscar",
    "search.prompt": "Digite uma música e aperte Enter para buscar no YouTube.",
    "search.error":
      "Não foi possível buscar. Verifique sua conexão (e se o yt-dlp está disponível) e tente novamente.",
    "search.noResults": "Nenhum resultado para “{query}”.",
    "search.karaoke": "Karaokê",
    "search.add": "Adicionar",
    "search.adding": "Adicionando…",
    "search.addError": "Não foi possível adicionar a música.",
    "search.pickTitle": "Quem canta?",
    "search.pickSearch": "Buscar convidados ou digite um novo nome…",
    "search.pickNew": "Adicionar “{name}” como novo convidado",
    "search.pickSolo": "Cantando sozinho — ninguém escolhido",
    "search.pickEmpty": "Nenhum convidado ainda",

    "queue.title": "Fila",
    "queue.count": "{count} músicas",
    "queue.empty": "A fila está vazia. Busque e adicione uma música.",
    "queue.upNext": "A seguir",
    "queue.remove": "Remover",
    "queue.moveUp": "Mover para cima",
    "queue.moveDown": "Mover para baixo",
    "queue.points": "{score} pts",
    "status.queued": "na fila",
    "status.playing": "tocando",
    "status.done": "concluída",
    "status.skipped": "pulada",

    "settings.title": "Configurações",
    "settings.gap": "Intervalo entre músicas (segundos)",
    "settings.countdown": "Contagem para a próxima (segundos)",
    "settings.countdownWarn":
      "A contagem é maior que o intervalo — será limitada a {gap}s.",
    "settings.preload": "Músicas a pré-carregar",
    "settings.endTrim": "Corte final (segundos)",
    "settings.endTrimHint":
      "Encerra cada música estes segundos antes para pular o silêncio final. 0 = desligado.",
    "settings.displayMode": "Modo de exibição",
    "settings.display.auto": "Automático",
    "settings.display.single": "Uma tela",
    "settings.display.dual": "Duas telas",
    "settings.appIcon": "Ícone do app",
    "settings.icon.classic": "Clássico",
    "settings.icon.alternate": "Alternativo",
    "settings.language": "Idioma",
    "settings.reset": "Restaurar padrões",
    "settings.cancel": "Cancelar",
    "settings.save": "Salvar",
    "settings.section.playback": "Reprodução",
    "settings.section.microphone": "Microfone",
    "settings.section.scoring": "Pontuação",
    "settings.section.appearance": "Aparência",
    "settings.section.status": "Status",
    "status.connection": "Conexão",
    "status.online": "Online",
    "status.offline": "Offline",
    "status.checking": "Verificando…",
    "status.backend": "URL do backend",
    "status.backendPicker": "Backend (dev)",
    "status.prod": "Produção",
    "status.local": "Local",
    "status.database": "Banco de dados",
    "status.mode": "Modo",
    "status.serverVersion": "Versão do servidor",
    "status.session": "Sessão ativa",
    "status.none": "Nenhuma",
    "status.refresh": "Atualizar",
    "scoring.hint":
      "Ajuste como as apresentações são pontuadas. Vale para a próxima música.",
    "scoring.weightPitch": "Peso da afinação",
    "scoring.weightEnergy": "Peso da energia",
    "scoring.weightTiming": "Peso do ritmo",
    "scoring.pitchTolerance": "Tolerância de afinação (cents)",
    "scoring.pitchLeniency": "Leniência de afinação",
    "scoring.voicedTarget": "Meta de atividade vocal ({percent}%)",
    "scoring.allowedSilence": "Silêncio permitido ({percent}%)",
    "scoring.reset": "Restaurar pontuação",
    "scoring.group.weights": "Pesos",
    "scoring.group.weightsNote":
      "Equilíbrio dos três componentes (normalizado automaticamente).",
    "scoring.group.pitch": "Afinação",
    "scoring.group.energy": "Energia",
    "scoring.group.timing": "Ritmo",
    "scoring.weightPitchDesc": "Quanto a precisão da afinação pesa na nota.",
    "scoring.weightEnergyDesc": "Quanto cantar com presença vocal pesa.",
    "scoring.weightTimingDesc":
      "Quanto cantar de forma contínua e constante pesa.",
    "scoring.pitchToleranceDesc":
      "Variação (em cents) ignorada antes de penalizar — maior é mais tolerante.",
    "scoring.pitchLeniencyDesc":
      "Quão suavemente o desvio além da tolerância é penalizado — maior é mais suave.",
    "scoring.voicedTargetDesc":
      "Quanto da música você deve cantar para ganhar a energia total.",
    "scoring.allowedSilenceDesc":
      "Maior pausa (em % da música) permitida antes de o ritmo cair.",
    "notice.dualUnavailable":
      "Duas telas está selecionado, mas apenas um monitor foi detectado — reproduzindo nesta janela.",
    "notice.dismiss": "Dispensar",

    "mic.title": "Microfone",
    "mic.systemDefault": "Padrão do sistema",
    "mic.allow": "Permitir o microfone para listar dispositivos",
    "mic.monitor": "Ouvir meu microfone (retorno)",
    "mic.volume": "Volume do retorno — {percent}%",
    "mic.test": "▶ Testar microfone",
    "mic.stopTest": "■ Parar teste",
    "mic.label": "Microfone {n}",
    "mic.feedbackWarn": "Você deve se ouvir. Use fones para evitar microfonia.",

    "play.idleTitle": "Nada tocando",
    "play.idleHint": "Adicione músicas em Gerenciar para começar.",
    "play.retry": "Tentar de novo",
    "play.skip": "Pular",
    "play.start": "Começar a tocar",
    "error.embedTitle": "Este vídeo não pode ser incorporado",
    "error.embedHint":
      "Quem enviou desativou a reprodução em outros sites. Pule-o ou escolha outra versão em Gerenciar.",
    "error.unavailableTitle": "Vídeo indisponível",
    "error.unavailableHint":
      "Pode ter sido removido, tornado privado ou bloqueado na sua região.",
    "error.invalidTitle": "Vídeo inválido",
    "error.invalidHint":
      "O link do vídeo parece inválido — tente outro resultado.",
    "error.startHint":
      "O player não pôde iniciar. Verifique sua conexão e tente de novo.",
    "error.genericTitle": "Não foi possível reproduzir este vídeo",
    "error.genericHint":
      "Pode estar indisponível ou bloqueado para incorporação.",

    "transport.play": "Tocar",
    "transport.start": "Iniciar",
    "transport.pause": "Pausar",
    "transport.restart": "Reiniciar",
    "transport.stop": "Parar",
    "transport.skip": "Pular",

    "score.scoring": "Pontuando…",
    "score.calculating": "Calculando sua pontuação",
    "score.noMic": "Sem microfone — sem pontuação",
    "score.pitch": "Afinação",
    "score.energy": "Energia",
    "score.timing": "Ritmo",
    "score.rating.perfect": "PERFEITO!",
    "score.rating.amazing": "Incrível!",
    "score.rating.great": "Ótimo!",
    "score.rating.good": "Bom",
    "score.rating.ok": "Nada mal",
    "score.rating.practice": "Continue praticando",

    "presenter.nowPlaying": "Tocando agora",
    "presenter.idle": "Parado",
    "presenter.upNext": "A seguir: {title}",
    "presenter.endOfQueue": "fim da fila",

    "countdown.upNext": "A seguir",
    "countdown.seconds": "{seconds}s",

    "leaderboard.title": "Ranking",
    "leaderboard.empty": "Ainda não há pontuações nesta sessão.",
    "leaderboard.singer": "Cantor",
    "leaderboard.songs": "Músicas",
    "leaderboard.avg": "Média",
    "leaderboard.close": "Fechar",
    "leaderboard.songOne": "música",
    "leaderboard.songMany": "músicas",
    "leaderboard.total": "total",
    "score.points": "pontos",
    "countdown.finishing": "Finalizando",
    "countdown.endTitle": "Fim da fila",
    "presenter.statusNextIn": "Próxima em {seconds}s",
    "presenter.statusPaused": "Pausado",
    "presenter.statusPlaying": "Tocando",
    "presenter.upNextLabel": "A seguir:",
    "presenter.queueEmpty": "Fila vazia",
    "strip.now": "Agora",
  },
};

export function normalizeLocale(value: string | undefined): Locale {
  return value === "pt-BR" ? "pt-BR" : "en";
}

export function translate(locale: Locale, key: string, vars?: Vars): string {
  const table = dictionaries[locale] ?? dictionaries.en;
  let str = table[key] ?? dictionaries.en[key] ?? key;
  if (vars) {
    for (const [k, v] of Object.entries(vars)) {
      str = str.split(`{${k}}`).join(String(v));
    }
  }
  return str;
}

const LocaleContext = createContext<Locale>("en");

export function I18nProvider({
  locale,
  children,
}: {
  locale: Locale;
  children: ReactNode;
}) {
  return (
    <LocaleContext.Provider value={locale}>{children}</LocaleContext.Provider>
  );
}

export type TFunc = (key: string, vars?: Vars) => string;

export function useT(): TFunc {
  const locale = useContext(LocaleContext);
  return (key, vars) => translate(locale, key, vars);
}

export function useLocale(): Locale {
  return useContext(LocaleContext);
}
