// Theme picker. Loaded in the head without defer, so a saved choice is
// applied before the page is drawn and there's no flash of the wrong
// colours.
//
// "Match my system" saves nothing and removes data-theme, so schemes.css
// follows the visitor's system setting through prefers-color-scheme.
// "Light" or "Dark" sets data-theme on the html element and remembers it
// in this browser's localStorage.
"use strict";

(function () {
  const key = "theme";
  const root = document.documentElement;
  const known = ["light", "dark"];

  function saved() {
    try {
      const v = localStorage.getItem(key);
      return known.includes(v) ? v : "";
    } catch (e) {
      return "";
    }
  }

  function apply(choice) {
    if (known.includes(choice)) {
      root.setAttribute("data-theme", choice);
    } else {
      root.removeAttribute("data-theme");
    }
  }

  function store(choice) {
    try {
      if (known.includes(choice)) {
        localStorage.setItem(key, choice);
      } else {
        localStorage.removeItem(key);
      }
    } catch (e) {
      // Storage blocked: the choice lasts until the page is left.
    }
  }

  apply(saved());

  document.addEventListener("DOMContentLoaded", function () {
    const picker = document.getElementById("theme_picker");
    const select = document.getElementById("theme_select");
    if (!picker || !select) {
      return;
    }
    select.value = saved() || "system";
    select.addEventListener("change", function () {
      apply(select.value);
      store(select.value);
    });
    picker.hidden = false;
  });
})();
