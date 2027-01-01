import { Terminal } from "./vendor/xterm/xterm.mjs";
import { FitAddon } from "./vendor/xterm/addon-fit.mjs";

const SOLUTION_WAIT = 25; // minutes
const main = document.getElementById("main");

// The token arrives in the link that oncall prints. localStorage belongs to this port only.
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
    throw new Error("oncall is not running. Start it again with ./start.sh");
  }
  const data = await response.json();
  if (!response.ok) throw new Error(data.error);
  return data;
}

// Creates an element. Children are nodes or plain text, never HTML.
function el(tag, props = {}, ...children) {
  const node = document.createElement(tag);
  for (const [key, value] of Object.entries(props)) {
    if (key.startsWith("on")) node.addEventListener(key.slice(2), value);
    else if (key in node) node[key] = value;
    else node.setAttribute(key, value);
  }
  node.append(...children.filter((child) => child != null));
  return node;
}

// For HTML the server rendered from a challenge's Markdown. The server leaves out raw HTML.
function prose(html) {
  const node = el("div", { className: "prose" });
  node.innerHTML = html;
  for (const link of node.querySelectorAll("a")) {
    link.target = "_blank";
    link.rel = "noreferrer";
  }
  return node;
}

const count = (n, word) => `${n} ${word}${n === 1 ? "" : "s"}`;
const capital = (text) => text[0].toUpperCase() + text.slice(1);

function resultText(r) {
  const help = r.sawSolution ? "with the solution" : r.hints ? `with ${count(r.hints, "hint")}` : "without hints";
  return `${r.minutes < 1 ? "under a minute" : count(r.minutes, "minute")}, ${help}`;
}

/* Home */

function home({ challenges, active }) {
  document.title = "First On Call";
  const unsolved = challenges.filter((c) => !c.result);
  const queue = active ? challenges.filter((c) => c.id === active) : unsolved;
  let shown = 0;

  const pager = el("section", { className: "pager", ariaLabel: "Next page" });
  const draw = () => {
    const c = queue[shown];
    const lcd = el("div", { className: "lcd" },
      el("small", {}, el("span", {}, active ? "Still open" : c ? "New page" : "No open pages")),
      el("p", {}, c ? c.page : "All quiet. Every system is up."));
    const keys = el("div", { className: "keys" });
    if (c) {
      keys.append(el("a", { className: "button primary", href: `#/${c.id}` }, active ? "Go back to it" : "Take this page"));
      if (queue.length > 1) {
        keys.append(el("button", { onclick: () => { shown = (shown + 1) % queue.length; draw(); pager.querySelector("button").focus(); } }, "Show another"));
      }
    }
    pager.replaceChildren(lcd, ...(c ? [keys] : []));
  };
  draw();

  const topics = [...new Set(challenges.map((c) => c.topic))].sort();
  main.replaceChildren(el("div", { className: "home" }, pager, ...topics.map((topic) =>
    el("section", { className: "topic" }, el("h2", {}, capital(topic)),
      el("ul", {}, ...challenges.filter((c) => c.topic === topic).map((c) =>
        el("li", {}, el("a", { className: "row", href: `#/${c.id}` },
          el("span", { className: "title" }, el("strong", {}, c.title), el("span", {}, c.page)),
          el("span", {}, `${capital(c.difficulty)}, ${c.minutes} min`),
          c.id === active ? el("strong", {}, "Open now")
            : c.result ? el("span", { className: "fixed" }, "Fixed") : el("span", {}, "Not fixed yet")))))))));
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
    this.observer = new ResizeObserver(() => this.current?.fit.fit());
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

  connect(shell) {
    const { term } = shell;
    shell.ended = false;
    const url = `ws://${location.host}/api/terminal?cols=${term.cols}&rows=${term.rows}`;
    const socket = shell.socket = new WebSocket(url, ["oncall", token]);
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
    if (shell.term.element) {
      shell.fit.fit();
      shell.term.focus();
    }
  }

  close() {
    const closing = this.list;
    this.list = [];
    this.observer.disconnect();
    for (const s of closing) {
      s.socket?.close();
      s.term.dispose();
    }
  }
}

/* Incident */

let leave = () => {};

function incident(id, data, active, challenges) {
  const c = data.challenge;
  document.title = `${c.title}, First On Call`;
  let shells, began = Date.now() - data.elapsed * 1000;
  const minutes = () => Math.floor((Date.now() - began) / 60000);

  const clock = el("span");
  const lcd = el("div", { className: "lcd" });
  const hints = el("section");
  const solution = el("section");
  const result = el("section", { className: "result" });
  const message = el("output");
  const check = el("button", { className: "primary" }, "Check my fix");
  const reset = el("button", {}, "Reset");
  const actions = el("div", { className: "actions" }, message, check, reset);
  const screen = el("div", { className: "screen" });
  const page = el("div", { className: "incident" },
    el("section", { className: "brief", ariaLabel: "Incident" },
      el("div", { className: "scroll" }, lcd,
        el("div", {}, el("h1", {}, c.title), el("p", { className: "meta" }, `${capital(c.topic)}, ${c.difficulty}, about ${c.minutes} minutes`)),
        result, prose(data.task), hints, solution),
      actions),
    screen);

  const tick = () => { clock.textContent = data.running && !data.solved ? `${minutes()} min` : ""; };
  const timer = setInterval(tick, 5000);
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
      button.textContent = text;
    }
  };

  const drawState = () => {
    lcd.replaceChildren(el("small", {}, el("span", {}, data.solved ? "Resolved" : data.running ? "Open" : "New page"), clock), el("p", {}, c.page));
    tick();
    check.hidden = reset.hidden = !data.running;
    actions.hidden = !data.running;
    hints.hidden = solution.hidden = !data.running && !c.result;
    drawHints();
  };

  const drawHints = () => {
    const left = data.hintCount - data.hints.length;
    hints.replaceChildren(
      el("h2", {}, "Hints"),
      data.hints.length ? el("ol", { className: "hints" }, ...data.hints.map((h) => el("li", {}, prose(h)))) : "",
      data.running && left > 0
        ? el("button", { onclick: async (e) => busy(e.target, "Fetching", async () => {
            data.hints = (await api("POST", `challenges/${id}/hint`)).hints;
            drawHints();
          }) }, data.hints.length ? `Give me another hint (${left} left)` : "Give me a hint")
        : data.hints.length ? "" : el("p", {}, "Start the incident to use its hints."));
  };

  const drawSolution = () => {
    const open = async () => {
      const { solution: html } = await api("POST", `challenges/${id}/solution`);
      solution.replaceChildren(el("h2", {}, "Solution"), prose(html));
    };
    const button = el("button", { className: "plain", onclick: () => {
      if (data.solved || c.result || minutes() >= SOLUTION_WAIT) return busy(button, "Fetching", open);
      solution.replaceChildren(
        el("p", {}, `You're ${count(minutes(), "minute")} in. Most of the learning happens in the first ${SOLUTION_WAIT}.`),
        el("button", { className: "plain", onclick: (e) => busy(e.target, "Fetching", open) }, "Show it anyway"));
    } }, "Show the solution");
    solution.replaceChildren(button);
  };

  const drawResult = (r) => {
    const note = el("textarea", { id: "note", rows: 3, maxLength: 500, value: r.note ?? "" });
    const saved = el("span", { role: "status" });
    const save = el("button", { onclick: () => busy(save, "Saving", async () => {
      await api("PUT", `challenges/${id}/note`, { note: note.value });
      saved.textContent = " Saved";
    }) }, "Save the cause");
    const next = challenges.find((o) => !o.result && o.id !== id);
    result.replaceChildren(
      el("h2", {}, "Fixed"), el("p", {}, `It took you ${resultText(r)}.`),
      el("label", { htmlFor: "note" }, "What was the cause, in your own words?"), note, save, saved,
      next ? el("p", {}, el("br"), el("a", { href: `#/${next.id}` }, `Next page: ${next.page}`)) : "");
  };

  const openShells = () => {
    shells?.close();
    shells = new Shells();
    page.lastElementChild.replaceWith(shells.node);
    shells.open();
  };

  const start = async () => {
    await api("POST", `challenges/${id}/start`);
    const fresh = await api("GET", `challenges/${id}`);
    Object.assign(data, fresh);
    began = Date.now() - data.elapsed * 1000;
    result.replaceChildren();
    drawState();
    drawSolution();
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
    drawSolution();
    drawResult(r.result);
    page.querySelector(".scroll").scrollTop = 0;
    result.scrollIntoView({ block: "nearest" });
  });
  reset.onclick = () => busy(reset, "Resetting", start);

  main.replaceChildren(page);
  drawState();
  drawSolution();
  if (data.solved) drawResult(c.result);
  if (data.running) {
    openShells();
    return;
  }
  const other = active && challenges.find((o) => o.id === active);
  const problem = el("p", { role: "alert" });
  const begin = el("button", { className: "primary", onclick: () => busy(begin, "Breaking it for you", async () => {
    try { await start(); } catch (error) { problem.textContent = error.message; }
  }) }, "Start the incident");
  screen.append(el("div", { className: "wait" },
    el("p", {}, other ? `"${other.title}" is still open. Starting this one throws away that machine and your work on it.`
      : "You get root on a throwaway machine with no network. Break whatever you like: Reset gives you a new one."),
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
    if (!id) return home(state);
    incident(id, await api("GET", `challenges/${encodeURIComponent(id)}`), state.active, state.challenges);
  } catch (error) {
    main.replaceChildren(el("div", { className: "home" }, el("h1", {}, "This page can't load"), el("p", {}, error.message)));
  }
}

addEventListener("hashchange", show);
show();
