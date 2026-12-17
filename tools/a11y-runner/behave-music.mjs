// Music on its player (design/components/media/enhance.js): talking
// before a song skipped with one press while listening.
import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { open, page } from "./harness.mjs";

// wav is silence, a recording the browser can play.
function wav(seconds) {
  const rate = 8000, n = rate * seconds, b = Buffer.alloc(44 + n);
  b.write("RIFF", 0); b.writeUInt32LE(36 + n, 4); b.write("WAVEfmt ", 8); b.writeUInt32LE(16, 16); b.writeUInt16LE(1, 20); b.writeUInt16LE(1, 22);
  b.writeUInt32LE(rate, 24); b.writeUInt32LE(rate, 28); b.writeUInt16LE(1, 32); b.writeUInt16LE(8, 34); b.write("data", 36); b.writeUInt32LE(n, 40);
  b.fill(128, 44);
  return b;
}
// The album example, its three tracks made sound this browser plays.
const album = readFileSync(fileURLToPath(new URL("../../design/components/media/examples/album.html", import.meta.url)), "utf8").replace(/audio\/flac/g, "audio/wav");
// What the server answers a save its script made: the outcome itself.
const outcome = (title, message, undo) => `<div class="sw-outcome" id="outcome" tabindex="-1" data-outcome="done"><div class="sw-alert sw-alert--success sw-alert--dismissible" data-component="alert" data-kind="success" role="status"><h2 class="sw-alert__title"><span class="sw-alert__icon" aria-hidden="true">✓</span><span class="sw-visually-hidden">Success: </span>${title}</h2><p class="sw-alert__message" data-prop="message">${message}</p><button type="button" class="sw-alert__close" data-dismiss aria-label="Close message"><span aria-hidden="true">×</span></button></div>${undo ? `<form method="post" action="${undo}" class="sw-outcome__undo"><input type="hidden" name="from" value="/"><button type="submit" class="sw-button sw-button--secondary sw-pressable" data-component="button">Undo<span class="sw-visually-hidden"> Low Tide</span></button></form>` : ""}</div>`;

export const cases = {
  "media: while music plays one press keeps this moment as where the track starts, said once with its Undo, and the music plays on": async (browser, check) => {
    const sound = (route) => route.fulfill({ contentType: "audio/wav", body: wav(30) });
    const sent = [];
    const tab = await open(browser, page(`<main id="main">${album}</main>`), {
      "/files/t1": sound, "/files/t2": sound, "/files/t3": sound,
      "/t/file/t2/props": (route, url, req) => { sent.push({ body: req.postData(), by: req.headers()["x-requested-with"] }); return route.fulfill({ contentType: "text/html", body: outcome("Changes saved", "Skip intro changed from 0 to 6.", "/activity/a1/undo") }); },
      "/activity/a1/undo": (route, url, req) => { sent.push({ undo: true, by: req.headers()["x-requested-with"] }); return route.fulfill({ contentType: "text/html", body: outcome("Undone", "You updated file Low Tide.") }); },
    });
    const keep = tab.getByRole("button", { name: /^Start here next time/ });
    const playing = () => tab.evaluate(() => !document.querySelector("audio").paused);
    check(await keep.count() === 0, "at rest the player offers no Start here next time");
    // Everything the player's status says, as it is said.
    await tab.evaluate(() => { window.said = []; const r = document.querySelector(".sw-media__trouble"); new MutationObserver(() => { const t = r.textContent.trim(); if (t && t !== window.said[window.said.length - 1]) window.said.push(t); }).observe(r, { childList: true, characterData: true, subtree: true }); });
    await tab.getByRole("button", { name: /^Play/ }).focus();
    await tab.keyboard.press("Enter");
    await tab.waitForFunction(() => !document.querySelector("audio").paused);
    await tab.waitForFunction(() => document.querySelector("audio").currentTime > 2.1, null, { timeout: 8000 }).catch(() => {});
    await keep.waitFor({ timeout: 5000 }).catch(() => {});
    check(await keep.count() === 1 && await keep.first().evaluate((b) => b.textContent) === "Start here next time, Low Tide", "once it plays past its start the bar has Start here next time, named with the track");
    // By keyboard: Tab from Play reaches it, and Enter presses it.
    for (let i = 0; i < 8 && !await keep.evaluate((b) => b === document.activeElement).catch(() => false); i++) await tab.keyboard.press("Tab");
    check(await keep.evaluate((b) => b === document.activeElement).catch(() => false), "Tab reaches it");
    await tab.keyboard.press("Enter");
    await tab.waitForFunction(() => window.said.length > 0, null, { timeout: 5000 }).catch(() => {});
    check(sent.length === 1 && /^prop-skip=[2-5]$/.test(sent[0].body) && sent[0].by === "sameway-mark", `the second it is at is saved as the track's skip, by the page itself: ${JSON.stringify(sent)}`);
    const at = sent.length ? sent[0].body.split("=")[1] : "";
    check(JSON.stringify(await tab.evaluate(() => window.said)) === JSON.stringify(["Changes saved. Skip intro changed from 0 to 6. Undo Low Tide"]), `the player says what changed once, with its Undo: ${JSON.stringify(await tab.evaluate(() => window.said))}`);
    check(await tab.evaluate(() => document.querySelector(".sw-media__trouble").getAttribute("role") === "status" && document.querySelectorAll("[role=status] [role=status], .sw-media__trouble [role=alert]").length === 0), "through its one polite status");
    check(await tab.evaluate(() => document.querySelector('.sw-media__track[aria-current] a').getAttribute("data-src")) === "/files/t2#t=" + at, "the track starts there the next time it comes round, with no reload");
    check(await playing() && await keep.evaluate((b) => b === document.activeElement), "the music plays on and focus stays on the button");
    // Undo, by keyboard, without leaving the page or stopping the music.
    const undo = tab.getByRole("button", { name: "Undo Low Tide" });
    await undo.focus();
    await tab.keyboard.press("Enter");
    await tab.waitForFunction(() => window.said.length > 1, null, { timeout: 5000 }).catch(() => {});
    check(sent.length === 2 && sent[1].undo && sent[1].by === "sameway-mark", `Undo is sent by the page itself: ${JSON.stringify(sent)}`);
    check((await tab.evaluate(() => window.said)).join("|") === "Changes saved. Skip intro changed from 0 to 6. Undo Low Tide|Undone. You updated file Low Tide.", `and said once: ${JSON.stringify(await tab.evaluate(() => window.said))}`);
    check(await tab.evaluate(() => document.querySelector('.sw-media__track[aria-current] a').getAttribute("data-src")) === "/files/t2", "the track starts where it did");
    check(await playing() && await keep.evaluate((b) => b === document.activeElement) && tab.url().endsWith("/"), "the music plays on, on the same page, focus on Start here next time");
    // Paused and left, the bar is bare again.
    await tab.getByRole("button", { name: /^Pause/ }).focus();
    await tab.keyboard.press("Enter");
    await tab.waitForFunction(() => document.querySelector("audio").paused);
    await tab.waitForTimeout(100);
    check(await keep.count() === 0, "paused, the button is gone");
    check(tab.errors.length === 0, `no script errors: ${tab.errors.join("; ")}`);
    await tab.close();
  },
};
