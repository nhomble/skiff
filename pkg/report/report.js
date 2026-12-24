"use strict";
(() => {
  const $ = (id) => document.getElementById(id);
  const text = (el) => el.textContent.toLowerCase();
  const setHidden = (el, hidden) => { if (el.hidden !== hidden) el.hidden = hidden; };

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

  const actions = Array.from(document.querySelectorAll("[data-filter-action]"));
  const server = $("server");
  const changeCount = $("change-count");

  function apply() {
    const pressed = new Set(actions.filter((b) => b.getAttribute("aria-pressed") === "true").map((b) => b.dataset.filterAction));
    const kind = $("kind").value;
    const namespace = $("namespace").value;
    const name = $("name").value.trim().toLowerCase();
    const field = $("field").value.trim().toLowerCase();
    const showServer = Boolean(server && server.checked);
    const filtered = pressed.size > 0 || kind !== "*" || namespace !== "*" || name !== "" || field !== "";

    let shown = 0;
    let total = 0;
    for (const r of resources) {
      if (r.server && !showServer) continue;
      total++;
      let match = (pressed.size === 0 || pressed.has(r.action)) &&
        (kind === "*" || r.kind === kind) &&
        (namespace === "*" || r.namespace === namespace) &&
        r.name.includes(name);
      if (match) {
        let visible = 0;
        let matching = 0;
        for (const f of r.fields) {
          const hit = field === "" || f.text.includes(field);
          setHidden(f.el, !hit);
          if (f.server && !showServer) continue;
          visible++;
          if (hit) matching++;
        }
        match = field === "" || matching > 0;
        const label = (matching === visible ? "" : matching + " of ") + visible + (visible === 1 ? " field" : " fields");
        if (r.count.textContent !== label) r.count.textContent = label;
      }
      setHidden(r.el, !match);
      if (match) shown++;
    }

    document.body.classList.toggle("show-server", showServer);
    if (changeCount) {
      changeCount.textContent = Number(changeCount.dataset.base) + (showServer ? Number(changeCount.dataset.server) : 0);
    }
    $("count").textContent = shown === total
      ? total + (total === 1 ? " resource" : " resources")
      : shown + " of " + total + " resources";
    setHidden($("clear"), !filtered);
    setHidden($("empty"), !(filtered && shown === 0));
  }

  function setOpen(open) {
    for (const r of resources) {
      if (!r.el.hidden && !(r.server && !(server && server.checked))) r.el.open = open;
    }
  }

  const toolbar = $("toolbar");
  toolbar.addEventListener("submit", (e) => e.preventDefault());
  toolbar.addEventListener("input", apply);
  for (const b of actions) {
    b.addEventListener("click", () => {
      b.setAttribute("aria-pressed", String(b.getAttribute("aria-pressed") !== "true"));
      apply();
    });
  }
  $("clear").addEventListener("click", () => {
    for (const b of actions) b.setAttribute("aria-pressed", "false");
    $("kind").value = $("namespace").value = "*";
    $("name").value = $("field").value = "";
    apply();
    $("field").focus();
  });
  $("expand").addEventListener("click", () => setOpen(true));
  $("collapse").addEventListener("click", () => setOpen(false));

  toolbar.hidden = false;
  apply();
})();
