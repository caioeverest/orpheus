package embed

const embedHTML = `<!doctype html>
<html>
<head>
<meta charset="utf-8" />
<style>html,body{margin:0;height:100%;background:#000;overflow:hidden}#p{width:100%;height:100%}</style>
</head>
<body>
<div id="p"></div>
<script>
var params = new URLSearchParams(location.search);
var token = params.get("id") || "";
var mute = params.get("mute") === "1";
var player = null, ready = false, queue = [];

function send(name, data) {
  parent.postMessage({ orpheus: true, token: token, name: name, data: data }, "*");
}

function apply(m) {
  if (!ready || !player) { queue.push(m); return; }
  switch (m.action) {
    case "load": player.loadVideoById(m.videoId); break;
    case "cue": player.cueVideoById(m.videoId); break;
    case "play": player.playVideo(); break;
    case "pause": player.pauseVideo(); break;
    case "stop": player.seekTo(0, true); player.pauseVideo(); break;
    case "seek": player.seekTo(m.seconds || 0, true); break;
  }
}

window.addEventListener("message", function (e) {
  var m = e.data;
  if (!m || m.orpheus !== true || m.token !== token || !m.action) return;
  apply(m);
});

window.onYouTubeIframeAPIReady = function () {
  player = new YT.Player("p", {
    width: "100%",
    height: "100%",
    playerVars: {
      autoplay: 0, controls: 0, modestbranding: 1, rel: 0,
      playsinline: 1, fs: 0, iv_load_policy: 3, origin: location.origin
    },
    events: {
      onReady: function () {
        ready = true;
        if (mute) player.mute();
        send("ready");
        var q = queue; queue = []; q.forEach(apply);
        setInterval(function () {
          if (!player || !player.getCurrentTime) return;
          send("time", { current: player.getCurrentTime(), duration: player.getDuration() });
        }, 500);
      },
      onStateChange: function (ev) {
        send("state", ev.data);
        if (ev.data === 0) send("ended");
      },
      onError: function (ev) { send("error", ev.data); }
    }
  });
};

var tag = document.createElement("script");
tag.src = "https://www.youtube.com/iframe_api";
document.head.appendChild(tag);
</script>
</body>
</html>`
