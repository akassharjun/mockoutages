import { Terminal } from "./vendor/xterm/xterm.mjs";
import { FitAddon } from "./vendor/xterm/addon-fit.mjs";
import { capital, clock, count, el, prose } from "./dom.js";
import { home } from "./home.js";
import { report } from "./report.js";

const SOLUTION_WAIT = 25; // minutes
const main = document.getElementById("main");

// The token arrives in the link that start.sh prints. localStorage belongs to this port only.
const given = location.hash.match(/^#token=(\w+)$/);
if (given) {
  localStorage.setItem("token", given[1]);
  history.replaceState(null, "", "#/");
}
const token = localStorage.getItem("token") ?? "";

async function api(method, path, body) {
  let response;
  try {
    response = await fetch(`/api/${path}`, {
      method,
      headers: { Authorization: `Bearer ${token}` },
      body: body && JSON.stringify(body),
    });
  } catch {
    throw new Error("Mock Outages is not running. Start it again with ./start.sh");
  }
  const data = await response.json();
  if (!response.ok) throw new Error(data.error);
  return data;
}

/* Shells */

const theme = {
  background: "#131a2c", foreground: "#dfe6f2", cursor: "#b9c88e", selectionBackground: "#3c4c74",
  black: "#1f2942", red: "#ff8fa3", green: "#8fd6ae", yellow: "#ecd08a", blue: "#9db2ff", magenta: "#d8a6f0",
  cyan: "#86d3e0", white: "#dfe6f2", brightBlack: "#7c8aa8", brightRed: "#ffb0be", brightGreen: "#b2e6c8",
  brightYellow: "#f5e1ae", brightBlue: "#c0ceff", brightMagenta: "#e8c8f8", brightCyan: "#b0e6ef", brightWhite: "#ffffff",
};

class Shells {
  constructor() {
    this.list = [];
    this.made = 0;
    this.tabs = el("div", { className: "tabs", role: "tablist" });
    this.area = el("div", { className: "shells" });
    this.node = el("section", { className: "screen", ariaLabel: "Shells" }, this.tabs, this.area);
    this.observer = new ResizeObserver(() => this.current?.fit?.fit());
    this.observer.observe(this.area);
  }

  open() {
    const term = new Terminal({
      theme, fontSize: 14, fontFamily: getComputedStyle(document.body).getPropertyValue("--mono"),
      cursorBlink: true, scrollback: 5000,
      linkHandler: { activate() {} }, // output comes from a challenge, so its links do nothing
    });
    const fit = new FitAddon();
    term.loadAddon(fit);
    const shell = { term, fit, name: `Shell ${++this.made}`, box: el("div") };
    this.list.push(shell);
    this.area.append(shell.box);
    this.show(shell);
    term.open(shell.box);
    fit.fit();
    const send = (data) => shell.socket.readyState === WebSocket.OPEN && shell.socket.send(data);
    const bytes = new TextEncoder();
    term.onData((data) => {
      if (shell.ended) data === "\r" && this.connect(shell);
      else send(bytes.encode(data));
    });
    term.onBinary((data) => send(Uint8Array.from(data, (c) => c.charCodeAt(0))));
    term.onResize(({ cols, rows }) => send(JSON.stringify({ cols, rows })));
    this.connect(shell);
  }

  // The report opens as the first tab, beside the shells.
  openReport(node) {
    this.list = this.list.filter((pane) => pane.term);
    this.area.querySelector(".report")?.parentElement.remove();
    const pane = { name: "Report", box: el("div", { className: "paper" }, node) };
    this.list.unshift(pane);
    this.area.append(pane.box);
    this.show(pane);
    node.scrollIntoView(); // on a phone it is below the task
  }

  connect(shell) {
    const { term } = shell;
    shell.ended = false;
    const url = `ws://${location.host}/api/terminal?cols=${term.cols}&rows=${term.rows}`;
    const socket = shell.socket = new WebSocket(url, ["mockoutages", token]);
    socket.binaryType = "arraybuffer";
    socket.onmessage = ({ data }) => term.write(new Uint8Array(data));
    socket.onclose = () => {
      if (!this.list.includes(shell)) return;
      shell.ended = true;
      term.write("\r\n\x1b[2mThis shell has ended. Press Enter to open it again.\x1b[0m\r\n");
    };
    term.focus();
  }

  show(shell) {
    this.current = shell;
    for (const s of this.list) s.box.hidden = s !== shell;
    this.tabs.replaceChildren(
      ...this.list.map((s) => el("button", { role: "tab", ariaSelected: String(s === shell), onclick: () => this.show(s) }, s.name)),
      el("button", { title: "Open another shell", ariaLabel: "Open another shell", onclick: () => this.open() }, "+"));
    if (shell.term?.element) {
      shell.fit.fit();
      shell.term.focus();
    }
  }

  // Puts text at the prompt, as a paste. The learner presses Enter.
  type(text) {
    const shell = this.current?.term ? this.current : this.list.find((pane) => pane.term);
    if (!shell) return;
    if (shell !== this.current) this.show(shell);
    shell.term.paste(text);
    shell.term.focus();
  }

  close() {
    const closing = this.list;
    this.list = [];
    this.observer.disconnect();
    for (const s of closing) {
      s.socket?.close();
      s.term?.dispose();
    }
  }
}

/* Incident */

let leave = () => {};

function incident(id, data, active, challenges) {
  const c = data.challenge;
  document.title = `${c.title}, Mock Outages`;
  let shells, began = Date.now() - data.elapsed * 1000;
  const seconds = () => Math.max(0, (Date.now() - began) / 1000);
  const minutes = () => Math.floor(seconds() / 60);

  const time = el("span");
  const lcd = el("div", { className: "lcd" });
  const help = el("section", { className: "help" });
  let solution = "";
  const message = el("output");
  const check = el("button", { className: "primary" }, "Check my fix");
  const reset = el("button", {}, "Reset");
  const actions = el("div", { className: "actions" }, message, check, reset);
  const screen = el("div", { className: "screen" });
  const page = el("div", { className: "incident" },
    el("section", { className: "brief", ariaLabel: "Incident" },
      el("div", { className: "scroll" }, lcd,
        el("div", {}, el("h1", {}, c.title), el("p", { className: "meta" }, `${capital(c.topic)}, ${c.difficulty}, about ${c.minutes} minutes`)),
        prose(data.task), help),
      actions),
    screen);

  const tick = () => { time.textContent = data.running && !data.solved ? clock(seconds()) : c.result ? clock(c.result.seconds) : ""; };
  const timer = setInterval(tick, 1000);
  leave = () => { clearInterval(timer); shells?.close(); };

  // Runs work while its button is disabled, and shows what went wrong.
  const busy = async (button, label, work) => {
    const text = button.textContent;
    button.disabled = true;
    button.textContent = label;
    message.textContent = "";
    try {
      await work();
    } catch (error) {
      message.textContent = error.message;
      actions.hidden = false;
    } finally {
      button.disabled = false;
      if (button.textContent === label) button.textContent = text;
    }
  };

  const drawState = () => {
    lcd.replaceChildren(el("small", {}, el("span", {}, data.running && !data.solved ? "Open" : c.result ? "Resolved" : "New page"), time), el("p", {}, c.page));
    tick();
    check.hidden = !data.running || data.solved;
    reset.textContent = data.solved ? "Do it again" : "Reset";
    actions.hidden = !data.running;
    page.classList.toggle("running", data.running);
    help.hidden = !data.running || data.solved; // the report has the solution
    drawHelp();
  };

  // Help, from a nudge to the answer. Each step is one row, and the solution is the last one.
  const drawHelp = () => {
    const open = data.hints.length;
    const row = (name, state, ...content) => el("li", { className: state }, el("strong", {}, name), ...content);
    const hint = (i) => {
      if (i < open) return row(`Hint ${i + 1}`, "open", prose(data.hints[i]));
      if (i > open) return row(`Hint ${i + 1}`, "shut");
      const button = el("button", { onclick: () => busy(button, "Opening", async () => {
        data.hints = (await api("POST", `challenges/${id}/hint`)).hints;
        drawHelp();
      }) }, "Open");
      return row(`Hint ${i + 1}`, "next", button);
    };
    help.replaceChildren(el("h2", {}, "Stuck?"), el("ol", {}, ...Array.from({ length: data.hintCount }, (_, i) => hint(i)),
      solution ? row("Solution", "open", prose(solution)) : row("Solution", "next", solutionButton())));
  };

  const solutionButton = () => {
    const open = (button) => busy(button, "Opening", async () => {
      ({ solution } = await api("POST", `challenges/${id}/solution`));
      drawHelp();
    });
    const button = el("button", { onclick: () => {
      if (c.result || minutes() >= SOLUTION_WAIT) return open(button);
      const sure = el("button", { onclick: () => open(sure) }, "Open it anyway");
      button.replaceWith(sure, el("p", {}, `You're ${count(minutes(), "minute")} in. Most of the learning happens in the first ${SOLUTION_WAIT}.`));
      sure.focus();
    } }, "Open");
    return button;
  };

  const other = active && active !== id && challenges.find((o) => o.id === active);
  const warning = other ? `"${other.title}" is still open. Starting this one throws away that machine and your work on it.` : "";

  const showReport = () => {
    const next = challenges.find((o) => !o.result && o.id !== id);
    return report(c, { next, api, warning, again: data.running ? null : ({ target }) => busy(target, starting(), start) });
  };

  const openShells = () => {
    shells?.close();
    shells = new Shells();
    page.lastElementChild.replaceWith(shells.node);
    shells.open();
  };

  const starting = () => data.ready ? "Breaking it for you" : `Downloading ${capital(c.topic)}`;
  const start = async () => {
    await api("POST", `challenges/${id}/prepare`);
    if (!page.isConnected) return; // you went to another page during the download
    await api("POST", `challenges/${id}/start`);
    const fresh = await api("GET", `challenges/${id}`);
    if (data.solved) solution = ""; // a new try starts with the answer hidden
    Object.assign(data, fresh);
    began = Date.now() - data.elapsed * 1000;
    drawState();
    openShells();
  };

  check.onclick = () => busy(check, "Checking", async () => {
    const r = await api("POST", `challenges/${id}/check`);
    if (!r.solved) {
      message.textContent = r.message;
      return;
    }
    data.solved = true;
    c.result = r.result;
    challenges.find((o) => o.id === id).result = r.result;
    score(challenges);
    drawState();
    shells.openReport(showReport());
  });
  reset.onclick = () => busy(reset, "Resetting", start);

  main.replaceChildren(page);
  page.addEventListener("type-in-shell", ({ detail }) => shells?.type(detail));
  drawState();
  if (data.running) {
    openShells();
    if (data.solved) shells.openReport(showReport());
    return;
  }
  if (c.result) {
    screen.append(el("div", { className: "paper" }, showReport()));
    return;
  }
  const problem = el("p", { role: "alert" });
  const begin = el("button", { className: "primary", onclick: () => busy(begin, starting(), async () => {
    try { await start(); } catch (error) { problem.textContent = error.message; }
  }) }, "Start the incident");
  screen.append(el("div", { className: "wait" },
    el("p", {}, warning || "You get root on a throwaway machine with no network. Break whatever you like: Reset gives you a new one."),
    data.ready ? null : el("p", {}, `The first ${capital(c.topic)} incident downloads about 400 MB. After that it also works offline.`),
    begin, problem));
}

/* Pages */

function score(challenges) {
  const solved = challenges.filter((c) => c.result).length;
  document.getElementById("score").textContent = `${solved} of ${challenges.length} fixed`;
}

async function show() {
  leave();
  leave = () => {};
  const id = location.hash.replace(/^#\/?/, "");
  try {
    const state = await api("GET", "state");
    score(state.challenges);
    if (!id) return home(main, state);
    incident(id, await api("GET", `challenges/${encodeURIComponent(id)}`), state.active, state.challenges);
  } catch (error) {
    main.replaceChildren(el("div", { className: "home" }, el("h1", {}, "This page can't load"), el("p", {}, error.message)));
  }
}

addEventListener("hashchange", show);
show();
