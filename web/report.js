import { clock, command, count, el, prose } from "./dom.js";

const happened = {
  step: (e) => e.text,
  hint: (e) => `Opened hint ${e.text}`,
  check: (e) => `Checked the fix. ${e.text}`,
  reset: () => "Reset the machine",
  solution: () => "Opened the solution",
};

// What a team writes after an outage: how long it took, what happened when, and what to do better.
export function report(c, { next, api, again, warning }) {
  const r = c.result;
  const failed = r.events.filter((e) => e.kind === "check").length;
  const help = [r.hints && count(r.hints, "hint"), failed && count(failed, "failed check"), r.sawSolution && "the solution"].filter(Boolean);
  const pace = r.seconds <= c.minutes * 60 ? `Inside the ${c.minutes} minutes we'd expect` : `We'd expect about ${c.minutes} minutes`;
  const tries = r.tries > 1 ? ` This was try ${r.tries}, and your best is ${clock(r.best)}.` : "";

  return el("article", { className: "report" },
    el("h1", {}, "Resolved in", el("span", {}, clock(r.seconds))),
    el("p", { className: "verdict" }, `${pace}, ${help.length ? `with ${new Intl.ListFormat("en").format(help)}` : "and without any help"}.${tries}`),
    el("div", { className: "columns" },
      el("section", {}, el("h2", {}, "What happened"),
        el("ol", { className: "log" },
          entry(0, `Paged: ${c.page}`, "paged"),
          ...r.events.map((e) => entry(e.second, happened[e.kind](e), e.kind)),
          entry(r.seconds, "Resolved", "resolved"))),
      el("section", {}, el("h2", {}, "What you skipped"), ...skipped(r))),
    cause(c, api),
    el("div", { className: "onward" },
      next ? el("a", { className: "button primary", href: `#/${next.id}` }, "Take the next page") : el("a", { className: "button primary", href: "#/" }, "See your route"),
      again && el("button", { onclick: again }, "Do it again"),
      again && warning ? el("p", { className: "quiet" }, warning) : null));
}

function entry(second, text, kind) {
  return el("li", { className: kind }, el("time", {}, clock(second)), el("span", {}, text));
}

function skipped(r) {
  const how = el("p", { className: "quiet" }, "This only looks at the commands you typed, so you may have found it another way.");
  if (!r.missed.length) return [el("p", {}, "Nothing. You took every step we look for.")];
  return [el("ul", { className: "missed" }, ...r.missed.map((m) => el("li", {}, m.text, command(m.command)))), how];
}

function cause(c, api) {
  const note = el("textarea", { id: "note", rows: 3, maxLength: 500, value: c.result.note ?? "" });
  const status = el("span", { role: "status" });
  const solution = el("div");
  const run = (work) => async ({ target }) => {
    target.disabled = true;
    try { await work(target); } catch (error) { status.textContent = error.message; } finally { target.disabled = false; }
  };
  return el("section", {},
    el("h2", {}, el("label", { htmlFor: "note" }, "What was the cause, in your own words?")), note,
    el("div", { className: "keys" },
      el("button", { onclick: run(async () => {
        await api("PUT", `challenges/${c.id}/note`, { note: note.value });
        c.result.note = note.value;
        status.textContent = "Saved";
      }) }, "Save the cause"),
      el("button", { onclick: run(async (button) => {
        solution.replaceChildren(prose((await api("POST", `challenges/${c.id}/solution`)).solution));
        button.remove();
      }) }, "Compare with the solution"),
      status),
    solution);
}
