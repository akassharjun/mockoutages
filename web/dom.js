// Creates an element. Children are nodes or plain text, never HTML.
export function el(tag, props = {}, ...children) {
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
export function prose(html) {
  const node = el("div", { className: "prose" });
  node.innerHTML = html;
  for (const link of node.querySelectorAll("a")) {
    link.target = "_blank";
    link.rel = "noreferrer";
  }
  for (const pre of node.querySelectorAll("pre")) pre.replaceWith(block(pre.firstElementChild));
  for (const code of node.querySelectorAll("td > code:only-child")) {
    if (code.parentElement.textContent === code.textContent) code.replaceWith(command(code.textContent));
  }
  for (const code of node.querySelectorAll(":not(button) > code")) {
    code.replaceWith(copies(el("button", { className: "inline" }, el("code", {}, code.textContent)), code.textContent));
  }
  for (const p of node.querySelectorAll("p")) {
    if (p.firstChild?.nodeName === "STRONG" && p.firstChild.textContent === "Goal:") p.className = "goal";
  }
  return node;
}

// A code block becomes one row per command, with its comment below. Other code stays in one piece.
function block(code) {
  const text = code.textContent.trimEnd();
  const lines = text.split("\n");
  const language = code.className.replace("language-", "");
  if (!["", "sql"].includes(language) || lines.some((line) => /^\s|\\$/.test(line))) {
    return el("div", { className: "code" }, el("pre", {}, el("code", {}, text)),
      copies(el("button", { className: "copy" }, "Copy"), text));
  }
  return el("div", { className: "commands" }, ...lines.filter(Boolean).map((line) => {
    const [, typed, comment] = line.match(language ? /^(.*?)(?:\s+-- (.*))?$/ : /^(.*?)(?:\s+# (.*))?$/);
    return el("div", {}, command(typed), comment && el("p", {}, comment));
  }));
}

// A command or path: click it to copy it, or put it into the shell. Nothing runs until you press Enter.
export function command(text) {
  return el("div", { className: "command" },
    copies(el("button", { className: "text" }, el("code", {}, text)), text),
    el("button", { className: "type", title: "Put it in the shell", ariaLabel: `Put it in the shell: ${text}`, onclick: ({ target }) =>
      target.dispatchEvent(new CustomEvent("type-in-shell", { bubbles: true, detail: clean(text) })) }));
}

// Challenges come from strangers, so nothing invisible may reach the clipboard or the shell.
const clean = (text) => text.replace(/[^\P{C}\n]/gu, "");

function copies(button, text) {
  button.title = "Copy";
  button.addEventListener("click", async () => {
    let said = "Copied";
    try { await navigator.clipboard.writeText(clean(text)); } catch { said = "Could not copy"; }
    button.dataset.said = said;
    document.getElementById("live").textContent = said;
    setTimeout(() => { delete button.dataset.said; document.getElementById("live").textContent = ""; }, 1400);
  });
  return button;
}

export const count = (n, word) => `${n} ${word}${n === 1 ? "" : "s"}`;
export const capital = (text) => text[0].toUpperCase() + text.slice(1);

// 65 is 1:05, and 3665 is 1:01:05.
export function clock(seconds) {
  const two = (n) => String(n).padStart(2, "0");
  const [h, m, s] = [Math.floor(seconds / 3600), Math.floor(seconds / 60) % 60, Math.floor(seconds) % 60];
  return h ? `${h}:${two(m)}:${two(s)}` : `${m}:${two(s)}`;
}

export function helpText(r) {
  return r.sawSolution ? "with the solution" : r.hints ? count(r.hints, "hint") : "no hints";
}
