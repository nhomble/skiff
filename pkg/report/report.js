"use strict";
(() => {
  const $ = (id) => document.getElementById(id);
  const text = (el) => el.textContent.toLowerCase();
  const setHidden = (el, hidden) => { if (el.hidden !== hidden) el.hidden = hidden; };

  const groups = ["action", "kind", "namespace"].map((key) => ({
    key,
    options: Array.from(document.querySelectorAll(`input[name="${key}"]`), (input) => ({
      input,
      label: input.closest(".option"),
      count: input.closest(".option").querySelector(".n"),
    })),
  }));

  const resources = Array.from(document.querySelectorAll(".resource"), (el) => ({
    el,
    action: el.dataset.action,
    kind: el.dataset.kind,
    namespace: el.dataset.namespace,
    name: el.dataset.name.toLowerCase(),
    server: el.classList.contains("server"),
    count: el.querySelector(".fields"),
    // Search paths and values only, not labels such as "order changed".
    fields: Array.from(el.querySelectorAll(".field"), (f) => ({
      el: f,
      server: f.classList.contains("server"),
      text: text(f.querySelector("code")) + "\n" +
        Array.from(f.querySelectorAll("pre, .text"), text).join("\n"),
    })),
  }));

  const filters = $("filters");
  const marks = $("strip").children; // one per resource, same order
  const server = $("server");
  const changeCount = $("change-count");

  function apply() {
    // Options within a group widen the result; groups narrow each other.
    for (const g of groups) {
      g.selected = new Set(g.options.filter((o) => o.input.checked).map((o) => o.input.value));
      g.counts = new Map();
    }
    const name = $("name").value.trim().toLowerCase();
    const field = $("field").value.trim().toLowerCase();
    const showServer = Boolean(server && server.checked);
    const active = groups.reduce((n, g) => n + g.selected.size, 0) + (name !== "") + (field !== "");

    let shown = 0;
    let total = 0;
    for (const [i, r] of resources.entries()) {
      if (r.server && !showServer) continue;
      total++;
      const hits = r.fields.map((f) => field === "" || f.text.includes(field));
      const visible = r.fields.filter((f) => showServer || !f.server).length;
      const matching = r.fields.filter((f, i) => hits[i] && (showServer || !f.server)).length;
      const searched = r.name.includes(name) && (field === "" || matching > 0);
      const missed = groups.filter((g) => g.selected.size > 0 && !g.selected.has(r[g.key]));
      const match = searched && missed.length === 0;

      // Each option counts what it would show given the other groups.
      if (searched) {
        for (const g of groups) {
          if (missed.length === 0 || (missed.length === 1 && missed[0] === g)) {
            g.counts.set(r[g.key], (g.counts.get(r[g.key]) || 0) + 1);
          }
        }
      }
      if (match) {
        r.fields.forEach((f, i) => setHidden(f.el, !hits[i]));
        const label = (matching === visible ? "" : matching + " of ") + visible + (visible === 1 ? " field" : " fields");
        if (r.count.textContent !== label) r.count.textContent = label;
      }
      setHidden(r.el, !match);
      marks[i].classList.toggle("off", !match);
      if (match) shown++;
    }

    for (const g of groups) {
      for (const o of g.options) {
        const n = g.counts.get(o.input.value) || 0;
        o.count.textContent = n;
        o.label.classList.toggle("none", n === 0);
      }
    }
    document.body.classList.toggle("show-server", showServer);
    if (changeCount) {
      changeCount.textContent = Number(changeCount.dataset.base) + (showServer ? Number(changeCount.dataset.server) : 0);
    }
    $("count").textContent = shown === total
      ? total + (total === 1 ? " resource" : " resources")
      : shown + " of " + total + " resources";
    $("toggle").textContent = active ? "Filters (" + active + ")" : "Filters";
    setHidden($("clear"), active === 0);
    setHidden($("empty"), !(active > 0 && shown === 0));
  }

  function setOpen(open) {
    for (const r of resources) {
      if (!r.el.hidden && !(r.server && !(server && server.checked))) r.el.open = open;
    }
  }

  filters.addEventListener("submit", (e) => e.preventDefault());
  filters.addEventListener("input", apply);
  $("clear").addEventListener("click", () => {
    for (const g of groups) for (const o of g.options) o.input.checked = false;
    $("name").value = $("field").value = "";
    apply();
    // The button hides itself, so keep keyboard focus nearby.
    $("expand").focus();
  });
  $("toggle").addEventListener("click", () => {
    $("toggle").setAttribute("aria-expanded", String(filters.classList.toggle("open")));
  });
  $("expand").addEventListener("click", () => setOpen(true));
  $("collapse").addEventListener("click", () => setOpen(false));

  filters.hidden = $("bar").hidden = $("toggle").hidden = false;
  apply();
})();
