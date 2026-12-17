// A recording's player, with its words in sight.
//
// The browser's own player is there without this script; it plays, but
// its controls differ from browser to browser, some cannot be reached by
// keyboard, and some are too faint to see. This puts a bar in its place:
// Play or Pause, Back 15 seconds, Forward 30 seconds, a speed, and a seek
// bar that says where it is in words. The transcript's times play from
// their line, and the line being heard is marked, never announced and
// never scrolled to. Nothing plays by itself, one recording pauses when
// another starts, and one this browser cannot play says so. An album's
// tracks play here one after another, once someone has started one, and
// while music plays one press keeps this moment as where the track starts.
(function () {
  "use strict";
  function clock(s) {
    s = Math.max(0, Math.floor(s || 0));
    var h = Math.floor(s / 3600), m = Math.floor(s / 60) % 60, x = s % 60;
    var mm = h ? String(m).padStart(2, "0") : String(m);
    return (h ? h + ":" : "") + mm + ":" + String(x).padStart(2, "0");
  }
  function words(s) {
    s = Math.max(0, Math.floor(s || 0));
    var h = Math.floor(s / 3600), m = Math.floor(s / 60) % 60, x = s % 60, out = [];
    if (h) out.push(h + (h === 1 ? " hour" : " hours"));
    if (m) out.push(m + (m === 1 ? " minute" : " minutes"));
    if (x || !out.length) out.push(x + (x === 1 ? " second" : " seconds"));
    return out.join(" ");
  }
  function button(label, hidden) {
    var b = document.createElement("button");
    b.type = "button";
    b.className = "sw-button sw-button--secondary sw-pressable";
    b.textContent = label;
    if (hidden) {
      var span = document.createElement("span");
      span.className = "sw-visually-hidden";
      span.textContent = hidden;
      b.appendChild(span);
    }
    return b;
  }
  function arm(fig) {
    if (fig._armed) return;
    var media = fig.querySelector("audio, video");
    if (!media) return;
    fig._armed = true;
    var title = (fig.querySelector(".sw-media__title") || {}).textContent || "the recording";
    var bar = document.createElement("div");
    bar.className = "sw-media__bar";
    var play = button("Play", " " + title);
    var back = button("Back 15 seconds");
    var fwd = button("Forward 30 seconds");
    var time = document.createElement("span");
    time.className = "sw-media__time";
    time.setAttribute("aria-hidden", "true");
    var seek = document.createElement("input");
    seek.type = "range";
    seek.className = "sw-media__seek";
    seek.min = "0";
    seek.step = "1";
    seek.value = "0";
    seek.setAttribute("aria-label", "Where in " + title);
    var speed = document.createElement("label");
    speed.className = "sw-media__speed";
    speed.textContent = "Speed ";
    var rate = document.createElement("select");
    [["0.75", "0.75 times"], ["1", "Normal"], ["1.25", "1.25 times"], ["1.5", "1.5 times"], ["2", "Twice"]].forEach(function (o) {
      var opt = document.createElement("option");
      opt.value = o[0];
      opt.textContent = o[1];
      if (o[0] === "1") opt.selected = true;
      rate.appendChild(opt);
    });
    speed.appendChild(rate);
    // There only while music plays, and while it has focus (offer).
    var keep = button("Start here next time", ", " + title);
    keep.hidden = true;
    bar.append(play, back, fwd, time, seek, speed, keep);
    // Empty until it cannot be played, or a track's start is kept: said once.
    var trouble = document.createElement("p");
    trouble.className = "sw-media__trouble";
    trouble.setAttribute("role", "status");
    media.removeAttribute("controls");
    // A recording that is only heard has nothing to see; a video stays.
    if (media.tagName === "AUDIO") media.hidden = true;
    media.insertAdjacentElement("afterend", bar);
    bar.insertAdjacentElement("afterend", trouble);

    var focused = false;
    function said() {
      var d = isFinite(media.duration) ? media.duration : 0;
      seek.setAttribute("aria-valuetext", words(media.currentTime) + (d ? " of " + words(d) : ""));
    }
    function show() {
      var d = isFinite(media.duration) ? media.duration : 0;
      time.textContent = clock(media.currentTime) + (d ? " / " + clock(d) : "");
      if (d) seek.max = String(Math.floor(d));
      // While it has focus the seek bar moves only when someone moves it:
      // a value that changes on every tick is read out on every tick.
      if (!focused) { seek.value = String(Math.floor(media.currentTime)); said(); }
      mark();
      offer();
    }
    function state() {
      play.firstChild.nodeValue = media.paused ? "Play" : "Pause";
      fig.setAttribute("data-state", media.paused ? "paused" : "playing");
    }
    var cues = Array.prototype.slice.call(fig.querySelectorAll(".sw-media__cue"));
    function mark() {
      var t = media.currentTime, now = null;
      cues.forEach(function (c) { if (parseFloat(c.getAttribute("data-start")) <= t + 0.05) now = c; });
      cues.forEach(function (c) {
        if (c === now && !media.paused) c.setAttribute("aria-current", "true");
        else c.removeAttribute("aria-current");
      });
    }
    function to(t) {
      var d = isFinite(media.duration) ? media.duration : Infinity;
      media.currentTime = Math.min(Math.max(0, t), d);
    }
    // Moved by keyboard: the bar and its words follow at once.
    function moved(t) {
      to(t);
      seek.value = String(Math.floor(media.currentTime));
      said();
    }
    function cannot() {
      bar.hidden = true;
      media.hidden = true;
      fig.removeAttribute("data-state");
      trouble.textContent = "This browser cannot play " + title + ". Download it to play it elsewhere.";
    }
    function start() {
      var p = media.play();
      if (p && p.catch) p.catch(function (e) { if (e && e.name === "NotSupportedError") cannot(); });
    }
    // A failed source says so on itself; the recording on its media element.
    media.addEventListener("error", cannot);
    var sources = media.querySelectorAll("source");
    if (sources.length) sources[sources.length - 1].addEventListener("error", cannot);
    // Asked a moment later: a player just put on the page has no source
    // yet for an instant, which is not one that failed.
    setTimeout(function () { if (media.error || media.networkState === 3) cannot(); }, 0);
    play.addEventListener("click", function () { if (media.paused) start(); else media.pause(); });
    back.addEventListener("click", function () { to(media.currentTime - 15); });
    fwd.addEventListener("click", function () { to(media.currentTime + 30); });
    rate.addEventListener("change", function () { media.playbackRate = parseFloat(rate.value) || 1; });
    seek.addEventListener("input", function () { to(parseFloat(seek.value) || 0); said(); });
    seek.addEventListener("focus", function () { focused = true; said(); });
    seek.addEventListener("blur", function () { focused = false; });
    seek.addEventListener("keydown", function (e) {
      var step = { ArrowLeft: -5, ArrowDown: -5, ArrowRight: 5, ArrowUp: 5, PageDown: -60, PageUp: 60 }[e.key];
      if (step) { e.preventDefault(); moved(media.currentTime + step); }
      else if (e.key === "Home") { e.preventDefault(); moved(0); }
      else if (e.key === "End" && isFinite(media.duration)) { e.preventDefault(); moved(media.duration); }
    });
    ["timeupdate", "loadedmetadata", "durationchange", "seeked"].forEach(function (ev) { media.addEventListener(ev, show); });
    ["play", "pause", "ended"].forEach(function (ev) { media.addEventListener(ev, function () { state(); mark(); offer(); }); });
    // One sound at a time: starting this one pauses any other on the page,
    // a recording or a video.
    media.addEventListener("play", function () {
      document.querySelectorAll("[data-component=media] audio, [data-component=media] video").forEach(function (a) { if (a !== media && !a.paused) a.pause(); });
    });
    fig.querySelectorAll(".sw-media__at").forEach(function (a) {
      a.addEventListener("click", function (e) {
        e.preventDefault();
        var c = a.closest(".sw-media__cue");
        to(parseFloat(c.getAttribute("data-start")) || 0);
        start();
      });
    });
    // An album's tracks play here: a press plays that one, and when one
    // ends the next does, the album someone pressed play on going on.
    var tracks = Array.prototype.slice.call(fig.querySelectorAll(".sw-media__track"));
    function track(li) {
      var a = li.querySelector("a"), src = a.getAttribute("data-src"), get = fig.querySelector(".sw-media__about a[download]");
      tracks.forEach(function (t) { if (t === li) t.setAttribute("aria-current", "true"); else t.removeAttribute("aria-current"); });
      title = a.textContent;
      fig.querySelector(".sw-media__title").textContent = title;
      play.lastChild.textContent = " " + title;
      keep.lastChild.textContent = ", " + title;
      trouble.textContent = ""; // what was said was about the last track
      seek.setAttribute("aria-label", "Where in " + title);
      if (get) { get.href = src.split("#")[0]; get.lastChild.textContent = " " + title; }
      cues.forEach(function (c) { c.removeAttribute("aria-current"); });
      cues = []; // the words under the player are the first track's
      media.src = src;
      media.load();
      start();
    }
    tracks.forEach(function (li) {
      li.querySelector("a").addEventListener("click", function (e) { e.preventDefault(); track(li); });
    });
    media.addEventListener("ended", function () {
      var i = tracks.findIndex(function (t) { return t.getAttribute("aria-current") === "true"; });
      if (i >= 0 && i + 1 < tracks.length) track(tracks[i + 1]);
    });
    // Talking before a song: a press keeps the second it is at as the
    // track's skip, saved as any field is, so it is in the activity. The
    // player says the outcome once, its Undo beside it, and plays on.
    function held() { // the track playing, or the player's own recording
      var li = tracks.find(function (t) { return t.getAttribute("aria-current") === "true"; });
      return li ? li.querySelector("a") : media;
    }
    function offer() {
      if (document.activeElement === keep) return;
      keep.hidden = !(held().getAttribute("data-skip-to") && !media.paused && media.currentTime >= 1);
    }
    keep.addEventListener("blur", function () { setTimeout(offer, 0); });
    function post(action, fields, then) {
      fetch(action, { method: "POST", body: new URLSearchParams(fields), credentials: "same-origin", headers: { "X-Requested-With": "sameway-mark" } })
        .then(function (r) { if (!r.ok) throw new Error(String(r.status)); return r.text(); })
        .then(function (html) {
          var t = document.createElement("template");
          t.innerHTML = html.trim();
          var undo = t.content.querySelector("form.sw-outcome__undo"), ok = !t.content.querySelector("[data-outcome=failed]");
          var words = ["title", "message"].map(function (k) { var x = t.content.querySelector(".sw-alert__" + k); return x ? x.lastChild.textContent.trim() : ""; }).filter(Boolean).join(". ");
          trouble.replaceChildren.apply(trouble, undo ? [words + " ", undo] : [words]);
          then(ok, undo);
        })
        .catch(function () { trouble.textContent = "That was not saved. Try again."; });
    }
    keep.addEventListener("click", function () {
      var a = held(), at = Math.floor(media.currentTime), was = a.getAttribute("data-src");
      if (at < 1) return;
      post(a.getAttribute("data-skip-to"), { "prop-skip": at }, function (ok, undo) {
        if (!ok) return;
        if (was !== null) a.setAttribute("data-src", was.split("#")[0] + "#t=" + at);
        if (!undo) return;
        undo.addEventListener("submit", function (e) {
          e.preventDefault();
          post(undo.action, new FormData(undo), function (ok) {
            if (ok && was !== null) a.setAttribute("data-src", was);
            offer();
            (keep.hidden ? play : keep).focus();
          });
        });
      });
    });
    // Opened at a line of the transcript (a meeting's decision links to
    // where it was said): the player is set there, to play from it.
    var at = fig.id && location.hash.indexOf("#" + fig.id + "-at-") === 0 ? parseFloat(location.hash.slice(fig.id.length + 5)) : NaN;
    if (!isNaN(at)) {
      if (media.readyState > 0) to(at);
      else media.addEventListener("loadedmetadata", function once() { media.removeEventListener("loadedmetadata", once); to(at); });
    }
    state();
    show();
  }
  function armMake(fig) {
    var form = fig.querySelector(".sw-media__make"), media = fig.querySelector("audio source, video source") || fig.querySelector("audio, video");
    if (!form || form._armed || !media) return;
    form._armed = true;
    var said = form.querySelector(".sw-media__making"), btn = form.querySelector("button");
    var src = media.getAttribute("src");
    // How the sound comes to be written down is the host's to say: there,
    // for a WAV; in chunks it copied out, each read here in turn; or whole.
    function go() {
      btn.setAttribute("aria-disabled", "true");
      said.textContent = "Reading the recording on this device.";
      var action = form.action;
      function failed() {
        btn.removeAttribute("aria-disabled");
        said.textContent = "This browser could not read the recording, so it was not written down.";
      }
      fetch(action.replace(/\/transcribe$/, "/sound"), { credentials: "same-origin" }).then(function (r) { return r.json(); }).then(function (plan) {
        if (plan.host) {
          return fetch(action, { method: "POST", credentials: "same-origin" }).then(function (r) { location.href = r.url; });
        }
        var chunks = plan.whole ? [{ url: src, start: 0 }] : plan.chunks, i = 0;
        function next() {
          if (i >= chunks.length) { location.reload(); return null; }
          var c = chunks[i];
          if (chunks.length > 1) said.textContent = "Reading part " + (i + 1) + " of " + chunks.length + ".";
          var to = action + (chunks.length > 1 ? "?part=" + i + "&of=" + chunks.length + "&start=" + c.start : "");
          return sw.speech.toWav(c.url).then(function (wav) {
            return fetch(to, { method: "POST", body: wav, headers: { "Content-Type": "audio/wav" }, credentials: "same-origin" });
          }).then(function (r) {
            if (!r.ok) throw new Error("refused");
            if (chunks.length === 1) { location.href = r.url; return null; }
            i++;
            return next();
          });
        }
        return next();
      }).catch(failed);
    }
    form.addEventListener("submit", function (e) {
      e.preventDefault();
      if (btn.getAttribute("aria-disabled") !== "true") go();
    });
    // Once per recording per visit, so a failure does not repeat itself.
    var key = "sw-media-auto:" + form.action;
    var tried = false;
    try { tried = sessionStorage.getItem(key) === "1"; sessionStorage.setItem(key, "1"); } catch (e) {}
    if (form.hasAttribute("data-auto") && !tried) go();
  }
  sw.arm("[data-component=media]", function (f) { arm(f); armMake(f); });
})();
