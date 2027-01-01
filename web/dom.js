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
  return node;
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
