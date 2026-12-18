// The "Show contact details" button. The server (contactd) hands out a
// signed challenge; this finds a nonce where SHA-256 of "salt:nonce"
// starts with the asked-for number of zero bits, sends it back, and shows
// the details it gets. Everything goes into the page with textContent, so
// nothing from the server is ever read as HTML.
//
// It runs on the page itself rather than in a Web Worker: the site's
// Trusted Types policy allows no script URLs to be made at run time, and
// crypto.subtle hashes off the main thread anyway.
"use strict";

(function () {
  const button = document.getElementById("contact_button");
  const status = document.getElementById("contact_status");
  const list = document.getElementById("contact_list");
  if (!button || !status || !list) {
    return;
  }
  if (!window.crypto || !crypto.subtle || !window.fetch) {
    status.textContent = "This browser can't do the check. Try a current browser.";
    return;
  }
  button.hidden = false;

  const encoder = new TextEncoder();

  function zeroBits(bytes) {
    let n = 0;
    for (const b of bytes) {
      if (b === 0) {
        n += 8;
        continue;
      }
      return n + Math.clz32(b) - 24;
    }
    return n;
  }

  // Hashes a batch of nonces at a time; crypto.subtle answers each one
  // asynchronously, so a batch keeps it busy.
  async function solve(c) {
    const batch = 256;
    for (let start = 0; start < 1e9; start += batch) {
      const tries = [];
      for (let n = start; n < start + batch; n++) {
        tries.push(crypto.subtle.digest("SHA-256", encoder.encode(c.salt + ":" + n)));
      }
      const sums = await Promise.all(tries);
      for (let i = 0; i < sums.length; i++) {
        if (zeroBits(new Uint8Array(sums[i])) >= c.difficulty) {
          return String(start + i);
        }
      }
    }
    throw new Error("no nonce found");
  }

  function href(item) {
    if (item.kind === "email" && /^[^\s@]+@[^\s@]+$/.test(item.value)) {
      return "mailto:" + item.value;
    }
    if (item.kind === "phone") {
      const digits = item.value.replace(/[^\d+]/g, "");
      if (/^\+?\d{3,15}$/.test(digits)) {
        return "tel:" + digits;
      }
    }
    return "";
  }

  function show(details) {
    list.replaceChildren();
    for (const item of details.items || []) {
      const row = document.createElement("div");
      row.className = "contact_item";
      const dt = document.createElement("dt");
      dt.textContent = String(item.label);
      const dd = document.createElement("dd");
      const link = href(item);
      if (link) {
        const a = document.createElement("a");
        a.setAttribute("href", link);
        a.textContent = String(item.value);
        dd.append(a);
      } else {
        dd.textContent = String(item.value);
      }
      row.append(dt, dd);
      list.append(row);
    }
    list.hidden = false;
  }

  // The button stays focusable while the check runs (aria-disabled rather
  // than disabled), so keyboard and screen reader focus never drops back to
  // the top of the page.
  let busy = false;

  async function reveal() {
    const r = await fetch("/api/challenge", { cache: "no-store" });
    if (!r.ok) {
      throw r;
    }
    const c = await r.json();
    const nonce = await solve(c);
    const answer = await fetch("/api/reveal", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ ...c, nonce: nonce }),
      cache: "no-store",
    });
    if (!answer.ok) {
      throw answer;
    }
    return answer.json();
  }

  button.addEventListener("click", async function () {
    if (busy) {
      return;
    }
    busy = true;
    button.setAttribute("aria-disabled", "true");
    status.textContent = "Checking. This takes a second or two.";
    try {
      let details;
      try {
        details = await reveal();
      } catch (e) {
        // A challenge can expire on a very slow device; one fresh try.
        if (e instanceof Response && e.status === 403) {
          details = await reveal();
        } else {
          throw e;
        }
      }
      show(details);
      status.textContent = "Contact details shown below.";
      // Focus moves to the details before the button goes away.
      list.focus();
      button.hidden = true;
    } catch (e) {
      busy = false;
      button.removeAttribute("aria-disabled");
      status.textContent = e instanceof Response && e.status === 429
        ? "Too many tries from your network. Wait a minute, then try again."
        : "The check didn't work this time. Try again in a moment.";
    }
  });
})();
