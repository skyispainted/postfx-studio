// Small UI helpers shared by app.js and studio-media.js:
//   overlayScroll(el)  a thin scrollbar drawn over the element, so it takes no
//                      layout space (the native one is hidden)
//   Activity           a non-blocking "what is running now" indicator
"use strict";

// ---- overlay scrollbars -----------------------------------------------------------

const overlayScrollers = [];

function overlayScroll(el) {
  if (!el || el._ovs) return el && el._ovs;
  el.classList.add("ovs");
  const bar = document.createElement("div");
  bar.className = "ovs-bar";
  const thumb = document.createElement("div");
  thumb.className = "ovs-thumb";
  bar.append(thumb);
  document.body.append(bar);

  let raf = 0, hideT = 0, hover = false, drag = null;
  const geo = () => {
    const ch = el.clientHeight, sh = el.scrollHeight;
    const th = Math.max(28, ch * ch / Math.max(sh, 1));
    return { ch, sh, th, max: Math.max(1, ch - th) };
  };
  const update = () => {
    raf = 0;
    const r = el.getBoundingClientRect();
    const g = geo();
    if (!el.isConnected || r.width === 0 || r.height === 0 || g.sh <= g.ch + 1) {
      bar.style.display = "none";
      return;
    }
    bar.style.display = "";
    bar.style.left = (r.right - 10) + "px";
    bar.style.top = r.top + "px";
    bar.style.height = r.height + "px";
    thumb.style.height = g.th + "px";
    thumb.style.transform = `translateY(${el.scrollTop / Math.max(1, g.sh - g.ch) * g.max}px)`;
  };
  const schedule = () => { if (!raf) raf = requestAnimationFrame(update); };
  const flash = () => {
    bar.classList.add("show");
    clearTimeout(hideT);
    hideT = setTimeout(() => { if (!hover && !drag) bar.classList.remove("show"); }, 900);
  };

  el.addEventListener("scroll", () => { schedule(); flash(); }, { passive: true });
  el.addEventListener("pointerenter", () => { hover = true; schedule(); bar.classList.add("show"); });
  el.addEventListener("pointerleave", () => { hover = false; flash(); });
  thumb.addEventListener("pointerenter", () => { hover = true; bar.classList.add("show"); });
  thumb.addEventListener("pointerleave", () => { hover = false; flash(); });
  thumb.addEventListener("pointerdown", (e) => {
    e.preventDefault();
    thumb.setPointerCapture(e.pointerId);
    drag = { y: e.clientY, top: el.scrollTop };
    bar.classList.add("drag");
  });
  thumb.addEventListener("pointermove", (e) => {
    if (!drag) return;
    const g = geo();
    el.scrollTop = drag.top + (e.clientY - drag.y) * (g.sh - g.ch) / g.max;
  });
  const end = () => { drag = null; bar.classList.remove("drag"); flash(); };
  thumb.addEventListener("pointerup", end);
  thumb.addEventListener("pointercancel", end);

  new ResizeObserver(schedule).observe(el);
  new MutationObserver(schedule).observe(el, { childList: true, subtree: true });
  window.addEventListener("resize", schedule);
  schedule();
  el._ovs = { update: schedule };
  overlayScrollers.push(el._ovs);
  return el._ovs;
}

function refreshScrollbars() {
  for (const s of overlayScrollers) s.update();
}

// ---- activity indicator -----------------------------------------------------------
//
// Activity.set(key, text, frac, {prio, cancel}) adds or updates a task;
// Activity.done(key) removes it.  The task with the highest priority (then
// the most recently started) is shown; short tasks under 250 ms never show,
// so dragging a slider does not make it flicker.  The indicator ignores the
// mouse except for its cancel button.

const Activity = (() => {
  const tasks = new Map();
  let box = null, timer = 0;
  const nodes = () => {
    if (box) return box;
    const el = document.getElementById("activity");
    if (!el) return null;
    box = { el, text: el.querySelector(".act-text"), bar: el.querySelector(".act-bar"),
      fill: el.querySelector(".act-bar i"), cancel: el.querySelector(".act-cancel") };
    return box;
  };
  function render() {
    timer = 0;
    const b = nodes();
    if (!b) return;
    if (!tasks.size) { b.el.hidden = true; return; }
    const list = [...tasks.values()].sort((x, y) => (y.prio - x.prio) || (y.t - x.t));
    const top = list[0];
    const age = performance.now() - top.t;
    if (b.el.hidden && age < 250) {
      timer = setTimeout(render, 260 - age);
      return;
    }
    b.el.hidden = false;
    b.text.textContent = top.text + (list.length > 1 ? `（另有 ${list.length - 1} 项）` : "");
    b.bar.classList.toggle("indet", top.frac == null);
    b.fill.style.width = top.frac == null ? "" : Math.round(Math.max(0, Math.min(1, top.frac)) * 100) + "%";
    b.cancel.hidden = !top.cancel;
    b.cancel.onclick = top.cancel || null;
  }
  const schedule = () => { if (!timer) timer = setTimeout(render, 0); };
  return {
    set(key, text, frac = null, opts = {}) {
      const old = tasks.get(key);
      tasks.set(key, { text, frac, prio: opts.prio || 0, cancel: opts.cancel || null, t: old ? old.t : performance.now() });
      schedule();
    },
    done(key) {
      if (tasks.delete(key)) schedule();
    },
    has: (key) => tasks.has(key),
  };
})();
