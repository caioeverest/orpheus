(() => {
  const $ = (id) => document.getElementById(id);
  const icons = {
    dashboard: "M3 3h7v7H3z M14 3h7v7h-7z M3 14h7v7H3z M14 14h7v7h-7z",
    mic: "M15.5 6a3.5 3.5 0 0 0-7 0v6a3.5 3.5 0 0 0 7 0z M5 11v1a7 7 0 0 0 14 0v-1 M12 19v3",
    users:
      "M15 21v-2a5 5 0 0 0-5-5H7a5 5 0 0 0-5 5v2 M12.5 7a4 4 0 1 1-8 0 4 4 0 1 1 8 0 M16 3a4 4 0 0 1 0 8 M18 14q4 1 4 6",
    guests: "M16 7a4 4 0 1 1-8 0 4 4 0 1 1 8 0 M4 21a8 7 0 0 1 16 0",
    music:
      "M9 17V5l12-2v12 M9 17a3.5 3 0 1 1-7 0 3.5 3 0 1 1 7 0 M21 15a3.5 3 0 1 1-7 0 3.5 3 0 1 1 7 0",
    star: "M12 2l3.1 6.4 7.1 1-5.1 5 1.2 7-6.3-3.3-6.3 3.3 1.2-7-5.1-5 7.1-1z",
    refresh: "M21 10a9 9 0 1 0-2 8 M21 4v6h-6",
    arrow: "M4 12h16m-7-7 7 7-7 7",
    next: "m9 6 6 6-6 6",
    back: "M20 12H4m7 7-7-7 7-7",
    exit: "M10 4H4v16h6 M10 12h12m-5-5 5 5-5 5",
    plus: "M5 12h14M12 5v14",
    close: "m6 6 12 12M18 6 6 18",
  };
  function icon(name) {
    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("viewBox", "0 0 24 24");
    svg.setAttribute("aria-hidden", "true");
    const path = document.createElementNS(svg.namespaceURI, "path");
    path.setAttribute("d", icons[name]);
    svg.append(path);
    return svg;
  }
  for (const target of document.querySelectorAll("[data-icon]"))
    target.prepend(icon(target.dataset.icon));

  function node(tag, content, cls) {
    const el = document.createElement(tag);
    if (content != null) el.append(content);
    if (cls) el.className = cls;
    return el;
  }
  function button(label, onClick, cls) {
    const b = node("button", label, cls);
    b.type = "button";
    b.onclick = onClick;
    return b;
  }
  const number = (n) => n.toLocaleString("en-US");
  const date = (value) =>
    new Date(value).toLocaleString("en-US", {
      month: "short",
      day: "numeric",
      year: "numeric",
      hour: "numeric",
      minute: "2-digit",
    });
  const mean = (n, total) => (total ? (n / total).toFixed(1) : "—");
  const tokenKey = "orpheus.adminToken";
  let token = "",
    me,
    sessionID,
    view,
    timer,
    controller,
    stats,
    cursor,
    users = [],
    sessions = [];
  const dialog = document.querySelector("dialog");
  function saveToken(value) {
    token = value;
    try {
      if (value) localStorage.setItem(tokenKey, value);
      else localStorage.removeItem(tokenKey);
    } catch {}
  }
  async function api(path, { method = "GET", body, signal } = {}) {
    const headers = {};
    if (token) headers.Authorization = "Bearer " + token;
    if (body) headers["Content-Type"] = "application/json";
    const res = await fetch(path, {
      method,
      headers,
      body: JSON.stringify(body),
      signal,
    });
    if (res.status === 204) return;
    const data = await res.json().catch(() => null);
    if (!res.ok) {
      if (
        res.status === 401 &&
        token &&
        headers.Authorization === "Bearer " + token
      )
        signedOut("Your session expired. Sign in again.");
      throw new Error(
        data?.error || "Request failed (" + res.status + "). Try again.",
      );
    }
    if (!data) throw new Error("The server returned an unexpected response.");
    return data;
  }
  function post(path, body) {
    return api(path, { method: "POST", body });
  }

  function signedOut(message = "") {
    controller?.abort();
    clearTimeout(timer);
    dialog.close();
    me = null;
    saveToken("");
    $("app").hidden = true;
    $("auth").hidden = false;
    $("error").textContent = message;
    $("login-form").reset();
    $("search").value = "";
    users = [];
    sessions = [];
    stats = null;
    for (const id of [
      "accounts",
      "history",
      "queue",
      "guests",
      "scores",
      "recent",
      "details",
      "totals",
      "chart",
      "averages",
    ])
      $(id).replaceChildren();
    document.title = "Sign in · Hades";
    $("username").focus();
  }
  async function enter(user) {
    if (user.role !== "admin") {
      await post("/auth/logout").catch(() => {});
      signedOut("Only administrators can sign in here.");
      return;
    }
    me = user;
    $("auth").hidden = true;
    $("app").hidden = false;
    $("who").textContent = user.username;
    $("avatar").textContent = Array.from(user.username)[0].toUpperCase();
    $("login-form").reset();
    route();
  }
  $("login-form").onsubmit = async (e) => {
    e.preventDefault();
    const submit = e.submitter;
    submit.disabled = true;
    $("error").textContent = "";
    try {
      const data = await post("/auth/login", {
        username: $("username").value.trim(),
        password: $("password").value,
      });
      saveToken(data.token);
      await enter(data.user);
    } catch (err) {
      $("error").textContent = err.message;
    } finally {
      submit.disabled = false;
    }
  };
  $("logout").onclick = async () => {
    $("logout").disabled = true;
    try {
      await post("/auth/logout");
      signedOut();
    } catch {
      signedOut(
        "Signed out on this device. The server could not confirm revocation.",
      );
    } finally {
      $("logout").disabled = false;
    }
  };

  function table(id, labels, rows, empty) {
    const target = $(id);
    if (!rows.length) {
      target.replaceChildren(node("p", empty, "empty"));
      return;
    }
    const t = node("table");
    const head = t.createTHead().insertRow();
    for (const label of labels) head.append(node("th", label));
    const body = t.createTBody();
    for (const cells of rows) {
      const row = body.insertRow();
      cells.forEach((value, i) => {
        const cell = row.insertCell();
        cell.dataset.label = labels[i];
        cell.append(value ?? "—");
      });
    }
    target.replaceChildren(t);
  }
  function metric(name, value, hint, symbol) {
    const box = node("div", null, "metric");
    const title = node("span", icon(symbol));
    title.append(name);
    box.append(title, node("strong", number(value)), node("small", hint));
    return box;
  }
  function average(label, value, symbol) {
    const row = node("div", icon(symbol));
    row.append(node("span", label), node("strong", value));
    return row;
  }
  function overview(s) {
    stats = s;
    $("totals").replaceChildren(
      metric(
        "Sessions",
        s.sessions,
        number(s.activeSessions) + " active now",
        "mic",
      ),
      metric(
        "Songs sung",
        s.songsDone,
        number(s.songs) + " queued in total",
        "music",
      ),
      metric("Guests", s.guests, "Across all sessions", "guests"),
      metric(
        "Users",
        s.users,
        number(s.admins) + (s.admins === 1 ? " admin" : " admins"),
        "users",
      ),
    );
    $("averages").replaceChildren(
      average(
        "Song score",
        s.scoredSongs ? s.averageScore.toFixed(1) : "—",
        "star",
      ),
      average("Songs sung per session", mean(s.songsDone, s.sessions), "music"),
      average("Guests per session", mean(s.guests, s.sessions), "guests"),
    );
    chart();
  }
  function chart() {
    if (!stats) return;
    const days = stats.daily.slice(-Number($("range").value));
    const total = (key) => days.reduce((n, d) => n + d[key], 0);
    $("songs-total").textContent = number(total("songs"));
    $("sessions-total").textContent = number(total("sessions"));
    const plot = $("chart");
    plot.replaceChildren();
    const max = Math.max(...days.map((d) => Math.max(d.songs, d.sessions)), 0);
    if (!max) {
      plot.append(node("p", "No sessions or songs in this period.", "empty"));
      return;
    }
    const base = 10 ** Math.floor(Math.log10(max / 4));
    const step = Math.max(1, Math.ceil(max / 4 / base) * base);
    for (let i = 0; i <= 4; i++) {
      const line = node("div", node("span", number(step * i)), "gridline");
      line.style.bottom = i * 25 + "%";
      plot.append(line);
    }
    const columns = node("div", null, "columns");
    columns.onpointermove = (event) => {
      if (event.pointerType !== "touch") return;
      const { left, width } = columns.getBoundingClientRect();
      const index = Math.floor(((event.clientX - left) / width) * days.length);
      columns.children[index]?.focus({ preventScroll: true });
    };
    const skip = Math.ceil(
      days.length /
        (days.length === 7
          ? 7
          : window.matchMedia("(max-width:600px)").matches
            ? 4
            : 8),
    );
    days.forEach((d, i) => {
      const day = new Date(d.date + "T00:00:00Z");
      const label = day.toLocaleDateString("en-US", {
        timeZone: "UTC",
        month: "short",
        day: "numeric",
      });
      const col = node("button", null, "column");
      col.tabIndex = i === 0 ? 0 : -1;
      col.onfocus = () => {
        columns.querySelector('[tabindex="0"]').tabIndex = -1;
        col.tabIndex = 0;
      };
      col.setAttribute(
        "aria-label",
        label + ", songs sung: " + d.songs + ", sessions: " + d.sessions,
      );
      for (const count of [d.songs, d.sessions]) {
        const bar = node("i");
        bar.style.height = (count / (4 * step)) * 100 + "%";
        col.append(bar);
      }
      if (i % skip === 0) {
        const tick = node(
          "small",
          days.length === 7
            ? day.toLocaleDateString("en-US", {
                weekday: "short",
                timeZone: "UTC",
              })
            : label,
        );
        if (i === 0 && days.length > 7) tick.style.left = "0";
        col.append(tick);
      }
      const tip = node("span", node("b", label), "tip");
      tip.append(
        node("span", "Songs sung: " + number(d.songs)),
        node("span", "Sessions: " + number(d.sessions)),
      );
      if (i < days.length * 0.3) tip.style.left = "0";
      else if (i >= days.length * 0.7) tip.style.right = "0";
      col.append(tip);
      col.onclick = () => col.focus();
      col.onkeydown = (e) => {
        if (e.key === "Escape") col.blur();
        if (e.key === "ArrowLeft") col.previousElementSibling?.focus();
        if (e.key === "ArrowRight") col.nextElementSibling?.focus();
      };
      columns.append(col);
    });
    plot.append(columns);
  }
  $("range").onchange = chart;
  window.matchMedia("(max-width:600px)").addEventListener("change", chart);

  function status(active) {
    return node(
      "span",
      active ? "Active" : "Ended",
      active ? "badge live" : "badge",
    );
  }
  function sessionTable(target, items) {
    const summary = target === "recent";
    const cols = [
      "Session",
      "Host",
      "Started",
      "Guests",
      "Sung / queued",
      "Status",
      "",
    ];
    if (!summary) cols.splice(3, 0, "Ended");
    table(
      target,
      cols,
      items.map((s) => {
        const link = node("a", "#" + s.id);
        link.href = "#session/" + s.id;
        const cells = [
          link,
          s.owner || "—",
          date(s.startedAt),
          s.guestCount,
          s.doneCount + " / " + s.songCount,
          status(s.active),
          icon("next"),
        ];
        if (!summary) cells.splice(3, 0, s.endedAt ? date(s.endedAt) : "—");
        return cells;
      }),
      "No sessions yet. Start one in Orpheus to see it here.",
    );
  }
  async function loadSessions(signal, more) {
    const url = more
      ? "/sessions?cursor=" + encodeURIComponent(cursor)
      : "/sessions";
    const page = await api(url, { signal });
    if (signal.aborted) return;
    sessions = more ? sessions.concat(page.sessions) : page.sessions;
    cursor = page.nextCursor;
    sessionTable("history", sessions);
    $("more").hidden = !cursor;
  }
  async function loadSession(signal) {
    const base = "/sessions/" + sessionID;
    const [info, queue, ranking, guests] = await Promise.all(
      ["", "/queue", "/leaderboard", "/guests"].map((path) =>
        api(base + path, { signal }),
      ),
    );
    if (signal.aborted) return;
    const items = queue.items;
    const playing = items.find((i) => i.status === "playing");
    const owner = sessions.find((s) => s.id === info.id)?.owner;
    const details = [status(info.active)];
    if (owner) details.push(node("span", "Host · " + owner));
    details.push(
      node("span", "Started " + date(info.startedAt)),
      node(
        "span",
        items.filter((i) => i.status === "done").length +
          " of " +
          items.length +
          " sung",
      ),
    );
    if (info.endedAt) details.push(node("span", "Ended " + date(info.endedAt)));
    if (playing && info.active)
      details.push(
        node("strong", "Now playing · " + (playing.title || playing.videoId)),
      );
    $("details").replaceChildren(...details);
    $("end").hidden = !info.active;
    $("watch").textContent = info.active ? "Updates every 5 seconds" : "";
    table(
      "queue",
      ["#", "Song", "Singer", "Status", "Score"],
      items.map((i) => [
        i.position + 1,
        i.title || i.videoId,
        i.singerName || "—",
        node("span", i.status, i.status === "playing" ? "badge live" : "badge"),
        i.score,
      ]),
      "No songs in the queue.",
    );
    table(
      "scores",
      ["Singer", "Songs", "Average", "Total"],
      ranking.entries.map((e) => [
        e.singerName,
        e.songs,
        e.averageScore.toFixed(1),
        e.totalScore,
      ]),
      "Scores appear after a performance.",
    );
    table(
      "guests",
      ["Guest", "Joined", "Device ID"],
      guests.guests.map((g) => [g.name, date(g.createdAt), g.deviceUuid]),
      "No guests have joined.",
    );
    if (info.active) timer = setTimeout(pollSession, 5000);
  }

  function pollSession() {
    if (dialog.open || document.hidden) timer = setTimeout(pollSession, 5000);
    else refresh(true);
  }

  function field(label, name, type, value) {
    const control = type === "role" ? node("select") : node("input");
    control.name = name;
    control.required = true;
    if (type === "role") {
      control.append(new Option("User", "user"), new Option("Admin", "admin"));
      control.value = value || "user";
    } else if (type === "password") {
      control.type = type;
      control.minLength = 8;
      control.autocomplete = "new-password";
    } else {
      control.pattern = ".*\\S.*";
      control.autocomplete = "off";
    }
    const wrapper = node("label", label);
    wrapper.append(control);
    return wrapper;
  }
  function showDialog(title, fields, action, submit, danger = false) {
    $("dialog-title").textContent = title;
    $("dialog-error").textContent = "";
    $("fields").replaceChildren(...fields);
    $("save").hidden = !action;
    $("save").className = danger ? "danger" : "primary";
    $("save").textContent = action || "";
    $("cancel").textContent = action ? "Cancel" : "Done";
    if (!dialog.open) dialog.showModal();
    (dialog.querySelector("input,select") || $("cancel")).focus();
    $("dialog-form").onsubmit = async (event) => {
      event.preventDefault();
      if (!submit || $("save").disabled) return;
      const signal = controller.signal;
      $("dialog-error").textContent = "";
      $("save").disabled = true;
      $("cancel").disabled = true;
      $("close").disabled = true;
      try {
        const result = await submit(
          Object.fromEntries(new FormData(event.target)),
        );
        if (signal.aborted) return;
        if (result?.password) {
          const pass = node("code", result.password);
          showDialog("Temporary password", [
            node(
              "p",
              "Share this password securely. It will only appear once.",
            ),
            pass,
          ]);
        } else {
          dialog.close();
          $("notice").textContent =
            view === "session"
              ? "Session ended."
              : title === "Add user"
                ? "Account created."
                : "Account updated.";
        }
        refresh();
      } catch (err) {
        if (dialog.open) $("dialog-error").textContent = err.message;
      } finally {
        $("save").disabled = false;
        $("cancel").disabled = false;
        $("close").disabled = false;
      }
    };
  }
  $("cancel").onclick = $("close").onclick = () => dialog.close();
  dialog.oncancel = (e) => {
    if ($("save").disabled) e.preventDefault();
  };
  dialog.onclose = () => {
    if (!dialog.open) $("fields").replaceChildren();
  };
  function endSession() {
    const id = sessionID;
    showDialog(
      "End session #" + id + "?",
      [
        node(
          "p",
          "Guests will no longer be able to add songs. This cannot be undone.",
        ),
      ],
      "End session",
      () => post("/sessions/" + id + "/end"),
      true,
    );
  }
  $("end").onclick = endSession;
  $("add").onclick = () =>
    showDialog(
      "Add user",
      [
        field("Username", "username", "text"),
        field("Password (8 characters minimum)", "password", "password"),
        field("Role", "role", "role"),
      ],
      "Create account",
      async (data) => {
        await post("/admin/api/users", {
          ...data,
          username: data.username.trim(),
        });
        $("search").value = "";
      },
    );
  function manage(u) {
    const base = "/admin/api/users/" + u.id;
    const reset =
      "The current password will stop working. A password change will be required at next sign-in.";
    const force = u.mustChangePassword
      ? "Clear password change requirement"
      : "Require password change";
    const actions = [
      button("Change role", () =>
        showDialog(
          "Change role for " + u.username,
          [
            field("Role", "role", "role", u.role),
            node("p", "Admins can manage all accounts and sessions."),
          ],
          "Save role",
          (body) => api(base + "/role", { method: "PATCH", body }),
        ),
      ),
      button("Set new password", () =>
        showDialog(
          "Reset password for " + u.username,
          [
            node("p", reset),
            field(
              "New password (8 characters minimum)",
              "newPassword",
              "password",
            ),
          ],
          "Reset password",
          (data) => post(base + "/reset-password", data),
        ),
      ),
      button("Generate temporary password", () =>
        showDialog(
          "Temporary password for " + u.username,
          [node("p", reset)],
          "Generate password",
          () => post(base + "/temp-password"),
        ),
      ),
      button(force, () =>
        showDialog(
          force + "?",
          [
            node(
              "p",
              u.username +
                (u.mustChangePassword
                  ? " will be able to keep their current password."
                  : " will be asked to choose a new password at next sign-in."),
            ),
          ],
          "Confirm",
          () =>
            post(base + "/force-change", { required: !u.mustChangePassword }),
        ),
      ),
    ];
    if (u.id === me.id) {
      actions[0].disabled = true;
      actions.push(node("small", "Ask another admin to change your role."));
    }
    showDialog("Manage " + u.username, actions);
  }
  function renderUsers() {
    const search = $("search").value.trim().toLowerCase();
    const matches = users.filter((u) =>
      u.username.toLowerCase().includes(search),
    );
    $("user-count").textContent = "Accounts (" + matches.length + ")";
    table(
      "accounts",
      ["Username", "Role", "Created", "Password change", ""],
      matches.map((u) => {
        const action = button("Manage", () => manage(u));
        action.setAttribute("aria-label", "Manage " + u.username);
        return [
          u.username,
          u.role,
          date(u.createdAt),
          u.mustChangePassword ? "Required" : "Not required",
          action,
        ];
      }),
      "No accounts match your search.",
    );
  }
  $("search").oninput = renderUsers;
  const views = {
    dashboard: "Overview",
    sessions: "Sessions",
    users: "Users",
    session: "Session",
  };
  async function refresh(auto = false, more = false) {
    clearTimeout(timer);
    controller?.abort();
    controller = new AbortController();
    const { signal } = controller;
    $("failure").textContent = "";
    $("refresh").disabled = true;
    $("more").disabled = true;
    if (!auto) $("updated").textContent = "Updating…";
    try {
      if (view === "dashboard") {
        const [s, page] = await Promise.all([
          api("/admin/api/stats", { signal }),
          api("/sessions?limit=5", { signal }),
        ]);
        if (signal.aborted) return;
        overview(s);
        sessions = page.sessions.slice(0, 5);
        sessionTable("recent", sessions);
      } else if (view === "users") {
        const data = await api("/admin/api/users", { signal });
        if (signal.aborted) return;
        users = data.users;
        renderUsers();
      } else if (view === "sessions") await loadSessions(signal, more);
      else await loadSession(signal);
      if (!signal.aborted)
        $("updated").textContent =
          "Updated " +
          new Date().toLocaleTimeString("en-US", {
            hour: "numeric",
            minute: "2-digit",
          });
    } catch (err) {
      if (signal.aborted) return;
      $("failure").textContent = err.message + ". Use Refresh to try again.";
      $("updated").textContent = "Update failed";
      $("watch").textContent = "";
      if (auto) timer = setTimeout(pollSession, 5000);
    } finally {
      if (!signal.aborted) {
        $("refresh").disabled = false;
        $("more").disabled = false;
        $(view).hidden = false;
      }
    }
  }
  $("refresh").onclick = () => refresh();
  $("more").onclick = () => refresh(false, true);
  function route() {
    if (!me) return;
    dialog.close();
    const hash = location.hash.slice(1);
    sessionID = /^session\/([1-9]\d*)$/.exec(hash)?.[1];
    view = sessionID
      ? "session"
      : hash === "users" || hash === "sessions"
        ? hash
        : "dashboard";
    for (const key of Object.keys(views)) $(key).hidden = true;
    for (const a of document.querySelectorAll("nav a")) {
      if (a.hash === "#" + (sessionID ? "sessions" : view))
        a.setAttribute("aria-current", "page");
      else a.removeAttribute("aria-current");
    }
    $("back").hidden = !sessionID;
    $("add").hidden = view !== "users";
    $("end").hidden = true;
    $("title").textContent = views[view] + (sessionID ? " #" + sessionID : "");
    document.title = $("title").textContent + " · Hades";
    $("title").focus({ preventScroll: true });
    window.scrollTo(0, 0);
    $("notice").textContent = "";
    if (sessionID) {
      for (const id of ["queue", "details", "guests", "scores"])
        $(id).replaceChildren();
    }
    refresh();
  }
  window.addEventListener("hashchange", route);
  try {
    token = localStorage.getItem(tokenKey) || "";
  } catch {}
  if (token)
    api("/auth/me")
      .then((data) => enter(data.user))
      .catch((err) => {
        if (token) signedOut(err.message);
      });
  else signedOut();
})();
