import { capital, clock, count, el, helpText } from "./dom.js";

// The route is one line through every outage. It is broken at each one until you fix it.
export function home(main, { challenges, active }) {
  document.title = "Mock Outages";
  const open = challenges.filter((c) => !c.result);
  const next = challenges.find((c) => c.id === active) ?? open[0];
  const levels = [...new Set(challenges.map((c) => c.difficulty))];
  main.replaceChildren(el("div", { className: "home" },
    el("div", { className: "side" }, pager(next?.id === active ? [next] : open, active), record(challenges)),
    el("div", { className: "route" },
      ...levels.map((level) => stage(level, challenges.filter((c) => c.difficulty === level), next, active)),
      el("p", { className: open.length ? "end" : "end fixed" },
        open.length ? `Fix all ${challenges.length} and this line runs unbroken from top to bottom.` : "Unbroken, from top to bottom. Every system is up."))));
}

function pager(queue, active) {
  let shown = 0;
  const node = el("section", { className: "pager", ariaLabel: "Next page" });
  const draw = () => {
    const c = queue[shown];
    const lcd = el("div", { className: "lcd" },
      el("small", {}, c?.id === active && active ? "Still open" : c ? "New page" : "No open pages"),
      el("p", {}, c ? c.page : "All quiet. Every system is up."));
    const keys = el("div", { className: "keys" });
    if (c) keys.append(el("a", { className: "button primary", href: `#/${c.id}` }, c.id === active ? "Go back to it" : "Take this page"));
    if (queue.length > 1) {
      keys.append(el("button", { onclick: () => { shown = (shown + 1) % queue.length; draw(); node.querySelector("button").focus(); } }, "Show another"));
    }
    node.replaceChildren(lcd, ...(c ? [keys] : []));
  };
  draw();
  return node;
}

function record(challenges) {
  const done = challenges.filter((c) => c.result).sort((a, b) => b.result.solvedAt.localeCompare(a.result.solvedAt));
  if (!done.length) {
    return el("section", { className: "record" }, el("p", {}, "Your times, and the steps you skipped, show up here after your first fix."));
  }
  const average = done.reduce((sum, c) => sum + c.result.seconds, 0) / done.length;
  const alone = done.filter((c) => !c.result.hints && !c.result.sawSolution).length;
  const skipped = done.flatMap((c) => c.result.missed.map((m) => ({ ...m, c })));
  const unique = skipped.filter((m, i) => skipped.findIndex((o) => o.text === m.text) === i).slice(0, 5);
  return el("section", { className: "record" },
    el("p", {}, `You take ${clock(average)} on average, and fixed ${alone} of ${done.length} without help.`),
    ...(unique.length ? [el("h2", {}, "Steps you skipped lately"),
      el("ul", {}, ...unique.map((m) => el("li", {}, m.text, el("a", { href: `#/${m.c.id}` }, m.c.title))))] : []));
}

function stage(level, challenges, next, active) {
  const fixed = challenges.filter((c) => c.result).length;
  return el("section", { className: "stage" },
    el("header", {}, el("h2", {}, capital(level)), el("span", {}, `${fixed} of ${challenges.length} fixed`)),
    el("ol", {}, ...challenges.map((c) => stop(c, c === next, c.id === active))));
}

function stop(c, isNext, isActive) {
  const r = c.result;
  const state = isActive ? "Open now" : isNext ? "Next" : r ? null : "Not fixed yet";
  return el("li", { className: `stop${r ? " fixed" : ""}${isNext ? " next" : ""}` },
    el("a", { href: `#/${c.id}` },
      el("span", { className: "what" },
        el("strong", {}, c.title), el("span", {}, c.page),
        el("span", {}, `${capital(c.topic)}, about ${c.minutes} min`)),
      el("span", { className: "how" },
        state && el("strong", {}, state),
        r && el("span", { className: "time" }, clock(r.seconds)),
        r && el("span", {}, helpText(r)),
        r?.missed.length ? el("span", {}, `skipped ${count(r.missed.length, "step")}`) : null)));
}
