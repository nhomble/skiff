"use strict";
// Runs in <head> so that a saved theme applies before the first paint.
(() => {
  const root = document.documentElement;
  const key = "skiff-theme";
  // Storage can be unavailable, for example in a sandboxed CI artifact viewer.
  const load = () => { try { return localStorage.getItem(key); } catch { return null; } };
  const save = (theme) => { try { localStorage.setItem(key, theme); } catch { /* not remembered */ } };

  const saved = load();
  if (saved === "light" || saved === "dark") root.dataset.theme = saved;

  document.addEventListener("DOMContentLoaded", () => {
    const control = document.getElementById("theme");
    const current = root.dataset.theme || "auto";
    for (const input of control.querySelectorAll("input")) input.checked = input.value === current;
    control.addEventListener("change", (e) => {
      if (e.target.value === "auto") delete root.dataset.theme;
      else root.dataset.theme = e.target.value;
      save(e.target.value);
    });
    control.hidden = false;
  });
})();
