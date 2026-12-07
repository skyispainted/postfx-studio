// PostFX Studio front end.  All rendering happens in the wasm engine, run in
// a small pool of Web Workers; this file is UI, scheduling and file I/O.
"use strict";

const $ = (id) => document.getElementById(id);
const el = (tag, props = {}, ...kids) => {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(props)) {
    if (k === "class") e.className = v;
    else if (k.startsWith("on")) e.addEventListener(k.slice(2), v);
    else if (k in e) e[k] = v;
    else e.setAttribute(k, v);
  }
  for (const c of kids) if (c != null) e.append(c);
  return e;
};
const clone = (o) => JSON.parse(JSON.stringify(o));
const randSeed = () => Math.floor(Math.random() * 2_000_000_000);

// ---- small helpers ----------------------------------------------------------

// The engine's frame order: natural sort, like postfx_title.load.
function naturalKey(s) {
  return s.split(/(\d+)/).map((p, i) => (i % 2 ? Number(p) : p));
}
function naturalCompare(a, b) {
  const ka = naturalKey(a), kb = naturalKey(b);
  for (let i = 0; i < Math.min(ka.length, kb.length); i++) {
    if (ka[i] < kb[i]) return -1;
    if (ka[i] > kb[i]) return 1;
  }
  return ka.length - kb.length;
}
const isFrame = (name) => /\.png$/i.test(name) && !name.startsWith("_");
const safeName = (s) => (s || "未命名").replace(/[\\/:*?"<>|]/g, "_").trim() || "未命名";

function download(name, blob) {
  const a = el("a", { href: URL.createObjectURL(blob), download: name });
  document.body.append(a);
  a.click();
  setTimeout(() => { URL.revokeObjectURL(a.href); a.remove(); }, 1000);
}

// tiny IndexedDB key/value store (directory handles survive reloads)
const idb = (() => {
  let db;
  const open = () => db || (db = new Promise((res, rej) => {
    const r = indexedDB.open("postfx-studio", 1);
    r.onupgradeneeded = () => r.result.createObjectStore("kv");
    r.onsuccess = () => res(r.result);
    r.onerror = () => rej(r.error);
  }));
  const tx = async (mode, fn) => {
    const d = await open();
    return new Promise((res, rej) => {
      const t = d.transaction("kv", mode);
      const r = fn(t.objectStore("kv"));
      t.oncomplete = () => res(r && r.result);
      t.onerror = () => rej(t.error);
    });
  };
  return {
    get: (k) => tx("readonly", (s) => s.get(k)).catch(() => undefined),
    set: (k, v) => tx("readwrite", (s) => s.put(v, k)).catch(() => undefined),
  };
})();

// ZIP (stored, no compression) for browsers without directory write access
const crcTable = (() => {
  const t = new Uint32Array(256);
  for (let n = 0; n < 256; n++) {
    let c = n;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    t[n] = c >>> 0;
  }
  return t;
})();
function crc32(b) {
  let c = 0xffffffff;
  for (let i = 0; i < b.length; i++) c = crcTable[(c ^ b[i]) & 0xff] ^ (c >>> 8);
  return (c ^ 0xffffffff) >>> 0;
}
function makeZip(files) { // [{name, data: Uint8Array}]
  const enc = new TextEncoder();
  const parts = [], central = [];
  let off = 0;
  for (const f of files) {
    const name = enc.encode(f.name), crc = crc32(f.data), n = f.data.length;
    const h = new DataView(new ArrayBuffer(30));
    h.setUint32(0, 0x04034b50, true); h.setUint16(4, 20, true); h.setUint16(6, 0x0800, true);
    h.setUint32(14, crc, true); h.setUint32(18, n, true); h.setUint32(22, n, true);
    h.setUint16(26, name.length, true);
    parts.push(h, name, f.data);
    const c = new DataView(new ArrayBuffer(46));
    c.setUint32(0, 0x02014b50, true); c.setUint16(4, 20, true); c.setUint16(6, 20, true);
    c.setUint16(8, 0x0800, true); c.setUint32(16, crc, true); c.setUint32(20, n, true);
    c.setUint32(24, n, true); c.setUint16(28, name.length, true); c.setUint32(42, off, true);
    central.push(c, name);
    off += 30 + name.length + n;
  }
  const size = central.reduce((s, p) => s + p.byteLength, 0);
  const end = new DataView(new ArrayBuffer(22));
  end.setUint32(0, 0x06054b50, true); end.setUint16(8, files.length, true);
  end.setUint16(10, files.length, true); end.setUint32(12, size, true); end.setUint32(16, off, true);
  return new Blob([...parts, ...central, end], { type: "application/zip" });
}

// ---- worker pool ------------------------------------------------------------

class Pool {
  constructor(n) {
    const url = URL.createObjectURL(new Blob([window.POSTFX_WORKER_SOURCE], { type: "text/javascript" }));
    this.waiters = new Map();
    this.nextId = 1;
    this.workers = Array.from({ length: n }, () => {
      const s = { w: new Worker(url), busy: false, presetVer: null, seqVer: -1 };
      s.w.onmessage = (e) => this._msg(e.data);
      s.w.onerror = (e) => setStatus("worker 出错: " + (e.message || e), true);
      return s;
    });
  }
  _msg(d) {
    const w = this.waiters.get(d.id);
    if (!w) return;
    this.waiters.delete(d.id);
    d.type === "error" ? w.rej(new Error(d.error)) : w.res(d);
  }
  call(s, msg, transfer) {
    msg.id = this.nextId++;
    return new Promise((res, rej) => {
      this.waiters.set(msg.id, { res, rej });
      s.w.postMessage(msg, transfer || []);
    });
  }
  init() { return this.call(this.workers[0], { type: "init" }); }
  async load(seq) {
    for (const s of this.workers) s.seqVer = -1;
    const msg = seq.raw
      ? { type: "load", raw: true, names: seq.names, w: seq.w, h: seq.h, files: seq.frames }
      : { type: "load", names: seq.names, files: seq.files };
    const rs = await Promise.all(this.workers.map((s) =>
      this.call(s, { ...msg }).then((r) => {
        s.seqVer = seq.ver;
        s.presetVer = null;
        return r;
      })));
    return rs[0].info;
  }
  // Replace the frames effects render from (null = back to the loaded ones).
  async setFrames(frames, w, h) {
    const ver = state.seq.ver;
    for (const s of this.workers) { s.seqVer = -1; s.presetVer = null; }
    const rs = await Promise.all(this.workers.map((s) =>
      this.call(s, { type: "setFrames", frames, w, h }).then((r) => {
        s.seqVer = ver;
        s.presetVer = null;
        return r;
      })));
    return rs[0].info;
  }
  idle() { return this.workers.filter((s) => !s.busy && state.seq && s.seqVer === state.seq.ver); }
  run(s, job) {
    s.busy = true;
    const msg = { type: "job", kind: job.kind, i: job.i, preset: null, matte: job.matte || null };
    if ((job.kind === "render" || job.kind === "png") && s.presetVer !== job.ver) {
      msg.preset = job.json;
      s.presetVer = job.ver;
    }
    const t0 = performance.now();
    return this.call(s, msg).then((d) => { d.ms = performance.now() - t0; return d; })
      .catch((err) => { s.presetVer = null; throw err; })
      .finally(() => { s.busy = false; });
  }
}

// ---- state --------------------------------------------------------------------

const prefs = JSON.parse(localStorage.getItem("postfx.prefs") || "{}");
const savePrefs = () => localStorage.setItem("postfx.prefs", JSON.stringify(prefs));
const USER_KEY = "postfx.presets.v1";

const state = {
  layerTypes: [], builtins: [], user: JSON.parse(localStorage.getItem(USER_KEY) || "{}"),
  presetDir: null,
  preset: null, key: null, dirty: false, selected: "__preset",
  ver: 0, json: "", autoTint: null, lastError: "",
  seq: null, seqCounter: 0,
  frames: [], src: [], inflight: new Map(), srcWanted: false,
  cur: 0, playing: true, showSource: false, lastTick: 0, msAvg: 0,
  urgentQ: [], // one-off jobs (export, apply matte, eyedropper) run before previews
  mode: "fx",  // "fx" = effect layers, "matte" = background removal
  orig: [],    // loaded (unmatted) frames, for the matte view and the eyedropper
  matte: null, // set up by studio-media.js
};
let pool;

function setStatus(msg, isErr) {
  const s = $("status");
  s.textContent = msg;
  s.style.color = isErr ? "#e07070" : "";
}

function typeOf(t) { return state.layerTypes.find((x) => x.type === t); }

// ---- presets ------------------------------------------------------------------

function saveUser() { localStorage.setItem(USER_KEY, JSON.stringify(state.user)); }

function refreshPresetSelect() {
  const sel = $("presetSel");
  sel.innerHTML = "";
  const g1 = el("optgroup", { label: "内置" });
  for (const p of state.builtins) g1.append(el("option", { value: "b:" + p.name, textContent: p.name }));
  const g2 = el("optgroup", { label: "我的预设" });
  for (const n of Object.keys(state.user).sort(naturalCompare)) g2.append(el("option", { value: "u:" + n, textContent: n }));
  const g3 = el("optgroup", { label: "其他" });
  g3.append(el("option", { value: "new", textContent: "＋ 新建空白预设" }));
  sel.append(g1, g2, g3);
  if (state.key) sel.value = state.key;
  $("btnDelete").disabled = !(state.key || "").startsWith("u:");
}

function presetByKey(key) {
  if (key.startsWith("b:")) return state.builtins.find((p) => p.name === key.slice(2));
  if (key.startsWith("u:")) return state.user[key.slice(2)];
  return null;
}

function isBase(l) { return l && l.type === "base"; }

// The artwork is always present as the "base" layer.  Old presets get it
// inserted at the bottom so their effect order is unchanged.
function ensureBase(p) {
  if (!p || !Array.isArray(p.layers)) return;
  const base = p.layers.find(isBase);
  if (base) {
    p.layers = p.layers.filter((l) => l === base || !isBase(l));
    return;
  }
  p.layers.unshift({ id: "base", type: "base", name: "本体", enabled: true, params: {} });
}

function baseLayer(p = state.preset) {
  return p && p.layers ? p.layers.find(isBase) : null;
}

function loopRange() {
  const n = state.seq ? state.seq.n : 0;
  if (!n) return { start: 0, end: 0 };
  const b = baseLayer();
  if (!b) return { start: 0, end: n - 1 };
  const t = trackDefaults(b);
  return { start: Math.min(t.start, t.end), end: Math.max(t.start, t.end) };
}

function rangeIndices(r) {
  const out = [];
  for (let i = r.start; i <= r.end; i++) out.push(i);
  return out;
}

function applyLoopRange() {
  if (!state.seq) return;
  const r = loopRange();
  const slider = $("frameSlider");
  if (slider) {
    slider.min = r.start;
    slider.max = r.end;
  }
  if (state.cur < r.start || state.cur > r.end) {
    state.cur = r.start;
    draw();
  }
  updateSeqInfo();
}

function usePreset(key) {
  let p;
  if (key === "new") {
    p = { name: "未命名", seed: randSeed(), rng: "layer", edge: 0, tint: "auto", layers: [] };
    key = null;
  } else {
    p = presetByKey(key);
    if (!p) return;
    p = clone(p);
  }
  ensureBase(p);
  state.preset = p;
  state.key = key;
  const first = p.layers.find((l) => !isBase(l));
  state.selected = first ? first.id : p.layers[0].id;
  setDirty(key === null);
  if (key) { prefs.preset = key; savePrefs(); }
  refreshPresetSelect();
  renderLayerList();
  renderParams();
  renderTimeline();
  applyLoopRange();
  bump(false);
}

function setDirty(d) {
  state.dirty = d;
  $("dirtyMark").hidden = !d;
}

async function savePreset(asNew) {
  const p = state.preset;
  let name = p.name;
  if (asNew || !(state.key || "").startsWith("u:") || state.key !== "u:" + name) {
    const suggestion = state.key && state.key.startsWith("b:") ? p.name + "-改" : p.name;
    name = prompt("预设名称：", suggestion);
    if (!name) return;
    name = name.trim();
    if (state.builtins.some((b) => b.name === name)) { alert("不能和内置预设同名"); return; }
    if (state.user[name] && !confirm(`已有预设「${name}」，覆盖？`)) return;
  }
  if (state.key && state.key.startsWith("u:") && state.key !== "u:" + name && !asNew) delete state.user[state.key.slice(2)];
  p.name = name;
  state.user[name] = clone(p);
  saveUser();
  state.key = "u:" + name;
  prefs.preset = state.key; savePrefs();
  setDirty(false);
  refreshPresetSelect();
  renderParams();
  let where = "浏览器";
  if (state.presetDir) {
    try {
      await writeFile(state.presetDir, safeName(name) + ".json", JSON.stringify(p, null, 2) + "\n");
      where += " + " + state.presetDir.name + "/" + safeName(name) + ".json";
    } catch (e) { setStatus("写预设文件夹失败: " + e.message, true); return; }
  }
  setStatus(`已保存「${name}」到 ${where}`);
}

async function writeFile(dir, name, data) {
  const fh = await dir.getFileHandle(name, { create: true });
  const w = await fh.createWritable();
  await w.write(data);
  await w.close();
}

async function connectPresetDir(handle, interactive) {
  if (!handle) return;
  let perm = await handle.queryPermission({ mode: "readwrite" });
  if (perm !== "granted" && interactive) perm = await handle.requestPermission({ mode: "readwrite" });
  if (perm !== "granted") {
    $("btnPresetDir").textContent = "预设文件夹: " + handle.name + "（点击授权）";
    state.pendingPresetDir = handle;
    return;
  }
  state.presetDir = handle;
  state.pendingPresetDir = null;
  idb.set("presetDir", handle);
  let n = 0;
  for await (const [name, h] of handle.entries()) {
    if (h.kind !== "file" || !/\.json$/i.test(name)) continue;
    try {
      const p = JSON.parse(await (await h.getFile()).text());
      if (!p || !Array.isArray(p.layers)) continue;
      p.name = p.name || name.replace(/\.json$/i, "");
      if (state.builtins.some((b) => b.name === p.name)) continue;
      state.user[p.name] = p;
      n++;
    } catch { /* not a preset */ }
  }
  saveUser();
  refreshPresetSelect();
  $("btnPresetDir").textContent = "预设文件夹: " + handle.name;
  setStatus(`预设文件夹 ${handle.name}：读到 ${n} 个预设`);
}

// ---- layer list ---------------------------------------------------------------

function layerLabel(l) {
  if (isBase(l)) return l.name || "本体";
  const t = typeOf(l.type);
  return l.name || (t ? t.label : l.type) + (l.id !== l.type ? " " + l.id.replace(l.type, "") : "");
}

function renderLayerList() {
  const ul = $("layerList");
  ul.innerHTML = "";
  const p = state.preset;
  ul.append(el("li", {
    class: "settings" + (state.selected === "__preset" ? " sel" : ""),
    onclick: () => select("__preset"),
  }, el("span", { class: "grip", textContent: "⚙" }), el("span", { class: "lname", textContent: "预设设置" }),
  el("span", { class: "ltype", textContent: p.rng === "shared" ? "兼容旧版随机" : "" })));
  p.layers.forEach((l, idx) => {
    const li = el("li", {
      class: (state.selected === l.id ? "sel" : "") + (l.enabled === false ? " off" : ""),
      draggable: true,
      onclick: () => select(l.id),
      ondragstart: (e) => { e.dataTransfer.setData("text/x-layer", String(idx)); },
      ondragover: (e) => { e.preventDefault(); li.classList.add("drag-over"); },
      ondragleave: () => li.classList.remove("drag-over"),
      ondrop: (e) => {
        e.preventDefault();
        li.classList.remove("drag-over");
        const from = Number(e.dataTransfer.getData("text/x-layer"));
        if (Number.isNaN(from) || from === idx) return;
        const [m] = p.layers.splice(from, 1);
        p.layers.splice(from < idx ? idx - 1 : idx, 0, m);
        changed(true);
      },
    });
    const cb = el("input", { type: "checkbox", checked: l.enabled !== false, title: "开/关",
      onclick: (e) => e.stopPropagation(),
      onchange: () => { l.enabled = cb.checked; changed(true); } });
    li.append(el("span", { class: "grip", textContent: "⋮⋮" }), cb,
      el("span", { class: "lname", textContent: layerLabel(l) }),
      el("span", { class: "ltype", textContent: (isBase(l) || l.track) ? trackText(l) : l.type, title: trackText(l) }),
      el("button", { class: "del", textContent: "✕", title: "删除图层", hidden: isBase(l),
        onclick: (e) => {
          e.stopPropagation();
          if (isBase(l)) return;
          p.layers.splice(idx, 1);
          if (state.selected === l.id) state.selected = "__preset";
          changed(true);
        } }));
    ul.append(li);
  });
}

function select(id) {
  state.selected = id;
  renderLayerList();
  renderParams();
  renderTimeline();
}

// ---- loop timeline -------------------------------------------------------------

function trackDefaults(l) {
  const n = state.seq ? state.seq.n : 100;
  const t = l.track || {};
  return {
    start: Math.max(0, Math.min(n - 1, Math.round(t.start ?? 0))),
    end: Math.max(0, Math.min(n - 1, Math.round(t.end ?? n - 1))),
    fadeIn: Math.max(0, Math.round(t.fadeIn || 0)),
    fadeOut: Math.max(0, Math.round(t.fadeOut || 0)),
  };
}

function trackLength(start, end, n) {
  return (end - start + n) % n + 1;
}

// Keep a track frame-valid for the current sequence and drop an explicit
// full-loop/no-fade track so old presets keep their compact JSON.
function setTrack(l, patch, rebuild) {
  const n = state.seq ? state.seq.n : 100;
  const t = Object.assign(trackDefaults(l), patch);
  t.start = Math.max(0, Math.min(n - 1, Math.round(t.start)));
  t.end = Math.max(0, Math.min(n - 1, Math.round(t.end)));
  const len = trackLength(t.start, t.end, n);
  t.fadeIn = Math.max(0, Math.min(len - 1, Math.round(t.fadeIn || 0)));
  t.fadeOut = Math.max(0, Math.min(len - 1, Math.round(t.fadeOut || 0)));
  if (isBase(l)) {
    // The base layer defines the preview/export range; it may not wrap.
    if (t.end < t.start) t.end = t.start;
    t.fadeIn = 0;
    t.fadeOut = 0;
  }
  if (t.start === 0 && t.end === n - 1 && !t.fadeIn && !t.fadeOut) delete l.track;
  else l.track = t;
  if (rebuild) changed(true);
  else { changed(false); renderLayerList(); renderTimeline(); applyLoopRange(); }
}

function trackText(l) {
  const t = trackDefaults(l);
  if (!l.track) return "全轨";
  return `${t.start + 1}-${t.end + 1}帧 · 淡入${t.fadeIn}·淡出${t.fadeOut}`;
}

function renderTimeline() {
  const rows = $("tlRows"), ruler = $("tlRuler"), empty = $("tlEmpty");
  if (!rows || !ruler) return;
  const seq = state.seq;
  rows.innerHTML = "";
  ruler.innerHTML = "";
  empty.hidden = !!seq;
  if (!seq) return;
  const n = seq.n;
  for (let k = 0; k < 5; k++) {
    const f = k === 4 ? n - 1 : Math.round((n - 1) * k / 4);
    ruler.append(el("div", { className: "tl-tick", style: `left:${n <= 1 ? 0 : f / (n - 1) * 100}%`, textContent: String(f + 1) }));
  }
  state.preset.layers.forEach((l, idx) => {
    const t = trackDefaults(l);
    const row = el("div", {
      className: "tl-row" + (state.selected === l.id ? " sel" : "") + (l.enabled === false ? " off" : ""),
      draggable: true,
      ondragstart: (e) => e.dataTransfer.setData("text/x-tl-layer", String(idx)),
      ondragover: (e) => e.preventDefault(),
      ondrop: (e) => {
        e.preventDefault();
        const from = Number(e.dataTransfer.getData("text/x-tl-layer"));
        if (Number.isNaN(from) || from === idx) return;
        const [m] = state.preset.layers.splice(from, 1);
        state.preset.layers.splice(from < idx ? idx - 1 : idx, 0, m);
        changed(true);
      },
    });
    const lab = el("div", { className: "tl-label" });
    const cb = el("input", { type: "checkbox", checked: l.enabled !== false, title: "开/关",
      onclick: (e) => e.stopPropagation(),
      onchange: () => { l.enabled = cb.checked; changed(true); } });
    const name = el("span", { className: "tl-name", textContent: layerLabel(l), title: `${l.type}\n${trackText(l)}` });
    const del = el("button", { className: "tl-del", textContent: "✕", title: "删除图层", hidden: isBase(l),
      onclick: (e) => {
        e.stopPropagation();
        if (isBase(l)) return;
        state.preset.layers.splice(idx, 1);
        if (state.selected === l.id) state.selected = "__preset";
        changed(true);
      } });
    lab.append(el("span", { className: "tl-grip", textContent: "⋮⋮" }), cb, name, del);
    lab.onclick = (e) => { if (e.target !== cb && !e.target.closest(".tl-del")) select(l.id); };
    const lane = el("div", { className: "tl-lane" });
    const segs = t.start <= t.end ? [[t.start, t.end]] : [[t.start, n - 1], [0, t.end]];
    const wrap = t.start > t.end;
    for (const [a, b] of segs) {
      const block = el("div", { className: "tl-block" + (wrap ? " wrap" : "") + (l.enabled === false ? " off" : ""),
        style: `left:${a / n * 100}%;width:${(b - a + 1) / n * 100}%`,
        title: `${layerLabel(l)}\n${wrap ? "跨接缝：" : ""}${a + 1}-${b + 1} 帧` });
      if (!wrap) {
        const len = b - a;
        if (!isBase(l) && t.fadeIn > 0) block.append(el("i", { className: "tl-fade in", style: `width:${len ? Math.min(100, t.fadeIn / len * 100) : 0}%` }));
        if (!isBase(l) && t.fadeOut > 0) block.append(el("i", { className: "tl-fade out", style: `width:${len ? Math.min(100, t.fadeOut / len * 100) : 0}%` }));
        block.append(
          el("div", { className: "tl-handle start", title: "拖动入点", onmousedown: (e) => dragTrack(e, l, "start", lane, t) }),
          el("div", { className: "tl-handle end", title: "拖动出点", onmousedown: (e) => dragTrack(e, l, "end", lane, t) }));
        if (!isBase(l) && t.fadeIn > 0) block.append(el("div", { className: "tl-fade-mark", style: `left:${t.fadeIn / Math.max(1, len) * 100}%`, title: "拖动淡入", onmousedown: (e) => dragTrack(e, l, "fadeIn", lane, t) }));
        if (!isBase(l) && t.fadeOut > 0) block.append(el("div", { className: "tl-fade-mark", style: `left:${(len - t.fadeOut) / Math.max(1, len) * 100}%`, title: "拖动淡出", onmousedown: (e) => dragTrack(e, l, "fadeOut", lane, t) }));
      }
      block.addEventListener("mousedown", (e) => {
        if (e.button !== 0 || e.target.classList.contains("tl-handle") || e.target.classList.contains("tl-fade-mark")) return;
        e.preventDefault(); e.stopPropagation();
        const rect = lane.getBoundingClientRect();
        select(l.id);
        dragTrack(e, l, "move", lane, t, rect);
      });
      lane.append(block);
    }
    lane.addEventListener("pointerdown", (e) => {
      if (e.target.closest(".tl-block")) return;
      const r = lane.getBoundingClientRect();
      select(l.id);
      setPlaying(false);
      state.cur = Math.max(0, Math.min(n - 1, Math.round((e.clientX - r.left) / r.width * (n - 1))));
      draw();
    });
    row.append(lab, lane);
    rows.append(row);
  });

  // the add row lives at the bottom of the scrolling track list
  const add = el("div", { className: "tl-add-row" });
  const addLabel = el("span", { className: "tl-add-label", textContent: "＋ 添加图层" });
  const sel = el("select");
  for (const o of $("addType").options) sel.append(el("option", { value: o.value, textContent: o.textContent }));
  const btn = el("button", { textContent: "添加", onclick: () => addLayer(sel.value) });
  add.append(addLabel, sel, btn);
  rows.append(add);
  updateTimelinePlayhead();
}

function dragTrack(e, l, mode, lane, original, rect0) {
  e.preventDefault(); e.stopPropagation();
  const seq = state.seq;
  if (!seq) return;
  const n = seq.n;
  const rect = rect0 || lane.getBoundingClientRect();
  const frameAt = (ev) => Math.max(0, Math.min(n - 1, Math.round((ev.clientX - rect.left) / rect.width * (n - 1))));
  const grab = frameAt(e) - original.start;
  const start0 = original.start;
  const length0 = trackLength(original.start, original.end, n);
  const move = (ev) => {
    const f = frameAt(ev);
    const patch = Object.assign({}, original);
    if (mode === "start") patch.start = f;
    else if (mode === "end") patch.end = f;
    else if (mode === "fadeIn") patch.fadeIn = Math.max(0, f - start0);
    else if (mode === "fadeOut") patch.fadeOut = Math.max(0, original.end - f);
    else if (mode === "move") {
      const ns = Math.max(0, Math.min(n - 1, f - grab));
      patch.start = ns;
      if (isBase(l)) {
        const end = Math.min(n - 1, ns + length0 - 1);
        patch.start = Math.max(0, end - length0 + 1);
        patch.end = end;
      } else {
        patch.end = (ns + length0 - 1) % n;
      }
    }
    setTrack(l, patch, false);
    renderTimeline();
  };
  const up = () => {
    window.removeEventListener("pointermove", move);
    window.removeEventListener("pointerup", up);
    setPlaying(false);
    if (state.selected === l.id) renderParams();
  };
  window.addEventListener("pointermove", move);
  window.addEventListener("pointerup", up);
}

function updateTimelinePlayhead() {
  const ph = $("tlPlayhead");
  if (!ph || !state.seq) return;
  const scroll = $("tlScroll");
  const n = state.seq.n;
  const lane = $("tlRows").querySelector(".tl-lane");
  if (lane) {
    const sr = scroll.getBoundingClientRect();
    const r = lane.getBoundingClientRect();
    ph.style.left = (r.left - sr.left + (n <= 1 ? 0 : state.cur / (n - 1) * r.width)) + "px";
  } else {
    const width = Math.max(1, scroll.clientWidth - 134);
    ph.style.left = (120 + (n <= 1 ? 0 : state.cur / (n - 1) * width)) + "px";
  }
  ph.style.height = Math.max($("tlRows").scrollHeight + 20, 40) + "px";
}

function addLayer(type) {
  const t = typeOf(type);
  const p = state.preset;
  let id = type, n = 2;
  while (p.layers.some((l) => l.id === id)) id = type + n++;
  const params = {};
  for (const s of t.params) params[s.key] = s.default;
  if (type === "flare") {
    const sw = p.layers.find((l) => l.type === "sweep");
    params.follow = sw ? sw.id : "";
  }
  const l = { id, type, enabled: true, params };
  p.layers.push(l);
  state.selected = id;
  changed(true);
}

// ---- parameter panel ----------------------------------------------------------

function numberRow(label, spec, value, onChange, help) {
  const range = el("input", { type: "range", min: spec.min, max: spec.max, step: spec.step || 0.01, value });
  const num = el("input", { type: "number", min: spec.min, max: spec.max, step: spec.step || 0.01, value });
  const set = (v, from) => {
    if (from !== range) range.value = v;
    if (from !== num) num.value = v;
    onChange(Number(v));
  };
  range.addEventListener("input", () => set(range.value, range));
  num.addEventListener("change", () => {
    let v = Number(num.value);
    if (Number.isNaN(v)) return;
    if (spec.max > spec.min) v = Math.min(spec.max, Math.max(spec.min, v));
    if (spec.type === "int") v = Math.round(v);
    set(v, null);
  });
  const lab = el("label", { textContent: label, title: (help ? help + "\n" : "") + (spec.default !== undefined ? "双击恢复默认 " + spec.default : "") });
  if (spec.default !== undefined) lab.addEventListener("dblclick", () => set(spec.default, null));
  const rows = [el("div", { class: "row" }, lab, range, num)];
  if (help) rows.push(el("div", { class: "row wide" }, el("span"), el("div", { class: "help", textContent: help })));
  return rows;
}

function colorRow(label, value, onChange, allowAuto = true) {
  const sel = el("select");
  if (allowAuto) {
    sel.append(el("option", { value: "tint", textContent: "主题色" }), el("option", { value: "hi", textContent: "高光色" }));
  }
  sel.append(el("option", { value: "custom", textContent: "自定义" }));
  const pick = el("input", { type: "color" });
  const isHex = /^#[0-9a-f]{6}$/i.test(value);
  sel.value = isHex ? "custom" : value;
  pick.value = isHex ? value : "#ffffff";
  pick.hidden = sel.value !== "custom";
  sel.addEventListener("change", () => {
    pick.hidden = sel.value !== "custom";
    onChange(sel.value === "custom" ? pick.value : sel.value);
  });
  pick.addEventListener("input", () => onChange(pick.value));
  return [el("div", { class: "row wide" }, el("label", { textContent: label }), el("div", { class: "colorbox" }, sel, pick))];
}

function renderParams() {
  const box = $("params");
  box.innerHTML = "";
  const p = state.preset;
  if (state.selected === "__preset") {
    $("paramTitle").textContent = "预设设置";
    $("paramHelp").textContent = "";
    const nameIn = el("input", { type: "text", value: p.name || "" });
    nameIn.addEventListener("change", () => { p.name = nameIn.value.trim() || "未命名"; changed(false); });
    box.append(el("div", { class: "row wide" }, el("label", { textContent: "名称" }), nameIn));
    const noteIn = el("input", { type: "text", value: p.note || "" });
    noteIn.addEventListener("change", () => { p.note = noteIn.value; changed(false); });
    box.append(el("div", { class: "row wide" }, el("label", { textContent: "备注" }), noteIn));

    const rng = el("select");
    rng.append(el("option", { value: "layer", textContent: "每层独立（推荐）" }), el("option", { value: "shared", textContent: "共享（兼容 postfx_title.py）" }));
    rng.value = p.rng === "shared" ? "shared" : "layer";
    rng.addEventListener("change", () => {
      p.rng = rng.value;
      if (p.rng === "layer") for (const l of p.layers) if (l.seed == null) l.seed = randSeed();
      changed(true);
    });
    box.append(el("div", { class: "row wide" }, el("label", { textContent: "随机方式", title: "共享：所有图层共用一个随机序列，增删图层会打乱其它图层的粒子；内置档位为了和旧版逐像素一致用这个" }), rng));

    const seedIn = el("input", { type: "number", value: p.seed, step: 1 });
    seedIn.addEventListener("change", () => { p.seed = Math.trunc(Number(seedIn.value) || 0); changed(true); });
    const dice = el("button", { textContent: "🎲", title: "换一组随机",
      onclick: () => {
        if (p.rng === "shared") p.seed = randSeed();
        else for (const l of p.layers) l.seed = randSeed();
        changed(true);
      } });
    box.append(el("div", { class: "row" }, el("label", { textContent: "随机种子" }), seedIn, dice));

    box.append(...numberRow("边缘渐隐", { type: "int", min: 0, max: 60, step: 1, default: 0 }, p.edge ?? 0,
      (v) => { p.edge = v; changed(false); }, "加的光在画布边缘这么多像素内淡到 0，避免光芒被切断"));

    const auto = el("input", { type: "checkbox", checked: !p.tint || p.tint === "auto" });
    const pick = el("input", { type: "color", value: /^#/.test(p.tint || "") ? p.tint : state.autoTint || "#ffffff" });
    pick.disabled = auto.checked;
    auto.addEventListener("change", () => {
      pick.disabled = auto.checked;
      p.tint = auto.checked ? "auto" : pick.value;
      changed(false);
    });
    pick.addEventListener("input", () => { p.tint = pick.value; changed(false); });
    box.append(el("div", { class: "row wide" }, el("label", { textContent: "主题色", title: "外发光、光尘等用的颜色；自动 = 从序列里取" }),
      el("div", { class: "colorbox" }, el("label", {}, auto, " 自动"), pick,
        el("span", { class: "muted small", textContent: state.autoTint ? "自动取色 " + state.autoTint : "" }))));
    return;
  }
  const l = p.layers.find((x) => x.id === state.selected);
  if (!l) { state.selected = "__preset"; renderParams(); return; }
  const t = isBase(l) ? { label: "本体", help: "原始序列图层。拖动它改变与特效的前后层级；入点/出点同时决定循环预览和导出的帧范围。", params: [] } : typeOf(l.type);
  $("paramTitle").textContent = isBase(l) ? "本体" : layerLabel(l) + "（" + l.type + "）";
  $("paramHelp").textContent = t.help || "";
  const nameIn = el("input", { type: "text", value: l.name || "", placeholder: t.label });
  nameIn.addEventListener("change", () => { l.name = nameIn.value.trim() || undefined; changed(false); renderLayerList(); });
  box.append(el("div", { class: "row wide" }, el("label", { textContent: "显示名" }), nameIn));

  // The base layer defines the loop/export range.
  const N = state.seq ? state.seq.n : 100;
  if (isBase(l)) {
    const tr = trackDefaults(l);
    box.append(el("div", { className: "panel-title small", textContent: "范围（帧）" }));
    box.append(el("div", { class: "row wide" }, el("span"), el("div", { class: "help", textContent: "预览会在这个范围内循环，导出也只写这个范围。拖动时间线上的本体块可调整。" })));
    box.append(...numberRow("入点", { type: "int", min: 1, max: N, step: 1, default: 1 }, tr.start + 1,
      (v) => setTrack(l, { start: Math.round(v) - 1 }, false), "从这个帧开始循环和导出"));
    box.append(...numberRow("出点", { type: "int", min: 1, max: N, step: 1, default: N }, tr.end + 1,
      (v) => setTrack(l, { end: Math.round(v) - 1 }, false), "到这个帧结束循环和导出（包含）"));
    box.append(el("div", { class: "row wide" }, el("span"),
      el("button", { textContent: "恢复整段", title: "恢复为整段序列", onclick: () => { delete l.track; changed(true); } })));
    return;
  }

  // timeline track: frame numbers are shown 1-based, stored 0-based
  const tr = trackDefaults(l);
  const len = trackLength(tr.start, tr.end, N);
  box.append(el("div", { className: "panel-title small", textContent: "轨道（帧）" }));
  box.append(...numberRow("入点", { type: "int", min: 1, max: N, step: 1, default: 1 }, tr.start + 1,
    (v) => setTrack(l, { start: Math.round(v) - 1 }, false), "从第几帧开始出现"));
  box.append(...numberRow("出点", { type: "int", min: 1, max: N, step: 1, default: N }, tr.end + 1,
    (v) => setTrack(l, { end: Math.round(v) - 1 }, false), "到第几帧消失（包含这一帧）"));
  box.append(...numberRow("淡入", { type: "int", min: 0, max: Math.max(1, len - 1), step: 1, default: 0 }, tr.fadeIn,
    (v) => setTrack(l, { fadeIn: Math.round(v) }, false), "从入点开始渐入的帧数"));
  box.append(...numberRow("淡出", { type: "int", min: 0, max: Math.max(1, len - 1), step: 1, default: 0 }, tr.fadeOut,
    (v) => setTrack(l, { fadeOut: Math.round(v) }, false), "到出点之前渐出的帧数"));
  if (tr.start > tr.end) {
    box.append(el("div", { class: "row wide" }, el("span"), el("div", { class: "help", textContent: "跨接缝轨道：时间线上显示为两段，接缝处继续播放，不中断。" })));
  }
  box.append(el("div", { class: "row wide" }, el("span"),
    el("button", { textContent: "恢复整圈", title: "删除轨道裁剪和淡入淡出", onclick: () => {
      delete l.track;
      changed(true);
    } })));
  for (const s of t.params) {
    const v = l.params[s.key] ?? s.default;
    const set = (x) => { l.params[s.key] = x; changed(false); };
    if (s.type === "float" || s.type === "int") box.append(...numberRow(s.label, s, v, set, s.help));
    else if (s.type === "color") box.append(...colorRow(s.label, v, set));
    else if (s.type === "layer") {
      const sel = el("select");
      sel.append(el("option", { value: "", textContent: "（不跟随）" }));
      for (const o of p.layers.filter((x) => x.type === s.of)) sel.append(el("option", { value: o.id, textContent: layerLabel(o) + " · " + o.id }));
      sel.value = p.layers.some((x) => x.id === v && x.type === s.of) ? v : "";
      sel.addEventListener("change", () => set(sel.value));
      box.append(el("div", { class: "row wide" }, el("label", { textContent: s.label, title: s.help || "" }), sel));
    }
  }
  if (p.rng !== "shared") {
    const seedIn = el("input", { type: "number", value: l.seed ?? "", step: 1, placeholder: "自动" });
    seedIn.addEventListener("change", () => { l.seed = seedIn.value === "" ? undefined : Math.trunc(Number(seedIn.value)); changed(false); });
    const dice = el("button", { textContent: "🎲", title: "这一层换一组随机", onclick: () => { l.seed = randSeed(); seedIn.value = l.seed; changed(false); } });
    box.append(el("div", { class: "row" }, el("label", { textContent: "随机种子" }), seedIn, dice));
  }
}

// every edit lands here
let bumpQueued = false;
function changed(relist) {
  setDirty(true);
  if (relist) { renderLayerList(); renderParams(); }
  renderTimeline();
  applyLoopRange();
  if (!bumpQueued) {
    bumpQueued = true;
    requestAnimationFrame(() => { bumpQueued = false; bump(true); });
  }
}

function bump() {
  state.ver++;
  state.json = JSON.stringify(state.preset);
  state.inflight.clear();
  pump();
  progress();
}

// ---- scheduling & preview -------------------------------------------------------

function nextJob() {
  if (state.urgentQ.length) return state.urgentQ.shift();
  const seq = state.seq;
  if (!seq) return null;
  if (state.mode === "matte") return nextMatteJob();
  if (state.srcWanted) {
    for (let i = 0; i < seq.n; i++) {
      if (!state.src[i] && state.inflight.get("s" + i) === undefined) {
        state.inflight.set("s" + i, 0);
        return { kind: "source", i, done: (d) => { state.src[i] = new ImageData(new Uint8ClampedArray(d.buf), seq.w, seq.h); if (i === state.cur) draw(); } };
      }
    }
  }
  const range = loopRange();
  const count = range.end - range.start + 1;
  for (let k = 0; k < count; k++) {
    const i = range.start + ((state.cur - range.start + k) % count);
    const f = state.frames[i];
    if ((f && f.ver === state.ver) || state.inflight.get(i) === state.ver) continue;
    const ver = state.ver;
    state.inflight.set(i, ver);
    return {
      kind: "render", i, ver, json: state.json,
      done: (d) => {
        if (state.inflight.get(i) === ver) state.inflight.delete(i);
        if (d.tint && ver === state.ver && state.autoTint !== d.tint) {
          state.autoTint = d.tint;
          if (state.selected === "__preset") renderParams();
        }
        if (!state.frames[i] || state.frames[i].ver <= ver) {
          state.frames[i] = { ver, img: new ImageData(new Uint8ClampedArray(d.buf), seq.w, seq.h) };
          if (i === state.cur) draw();
        }
        state.msAvg = state.msAvg ? state.msAvg * 0.9 + d.ms * 0.1 : d.ms;
        progress();
      },
      fail: (err) => {
        state.inflight.delete(i);
        if (ver === state.ver) { state.lastError = err.message; setStatus("预设错误: " + err.message, true); }
      },
    };
  }
  return null;
}

function pump() {
  if (!pool) return;
  for (const s of pool.idle()) {
    const job = nextJob();
    if (!job) break;
    const seqVer = state.seq.ver;
    pool.run(s, job)
      .then((d) => { if (state.seq && state.seq.ver === seqVer) job.done(d); })
      .catch((err) => (job.fail ? job.fail(err) : setStatus(err.message, true)))
      .finally(pump);
  }
}

function progress() {
  const seq = state.seq;
  if (!seq) return;
  const ids = rangeIndices(loopRange());
  const total = ids.length;
  const ok = ids.reduce((n, i) => n + (state.frames[i] && state.frames[i].ver === state.ver ? 1 : 0), 0);
  if (state.mode === "fx" && ok < total && !state.lastError) Activity.set("render", `渲染特效预览 ${ok}/${total}`, ok / total);
  else Activity.done("render");
  if (state.exporting) return;
  if (ok === total) state.lastError = "";
  if (state.lastError) return;
  setStatus(ok === total ? `就绪 · ${seq.n} 帧 · 约 ${state.msAvg.toFixed(0)} ms/帧`
    : `渲染中 ${ok}/${total}`);
}

const canvas = $("view");
const ctx2d = canvas.getContext("2d");

function draw() {
  const seq = state.seq;
  if (!seq) return;
  let f;
  if (state.mode === "matte") f = matteImage(state.cur);
  else f = state.showSource ? state.src[state.cur] : state.frames[state.cur] && state.frames[state.cur].img;
  if (f) ctx2d.putImageData(f, 0, 0);
  $("frameSlider").value = state.cur;
  $("frameLabel").textContent = `${state.cur + 1}/${seq.n}`;
  updateTimelinePlayhead();
}

function tick(now) {
  requestAnimationFrame(tick);
  const seq = state.seq;
  if (!seq || !state.playing) return;
  const dt = 1000 / Math.max(1, Number($("fps").value) || 15);
  if (now - state.lastTick < dt) return;
  state.lastTick = now - Math.min((now - state.lastTick) - dt, dt);
  const r = loopRange();
  if (state.cur < r.start || state.cur > r.end) state.cur = r.start;
  state.cur = state.cur >= r.end ? r.start : state.cur + 1;
  draw();
}

function setPlaying(p) {
  state.playing = p;
  $("btnPlay").textContent = p ? "⏸" : "▶";
}

function applyView() {
  const z = Number($("zoom").value);
  if (state.seq) {
    canvas.style.width = state.seq.w * z + "px";
    canvas.style.height = state.seq.h * z + "px";
  }
  canvas.classList.toggle("smooth", $("smooth").checked);
  const bg = $("bg").value;
  const layer = $("bgLayer");
  layer.className = "bg-" + bg;
  layer.style.backgroundImage = bg === "image" && state.bgUrl ? `url("${state.bgUrl}")` : "";
  Object.assign(prefs, { zoom: $("zoom").value, smooth: $("smooth").checked, bg: bg === "image" ? "navy" : bg, fps: $("fps").value });
  savePrefs();
}

function applyPaneSizes() {
  const left = $("left"), tl = $("timeline");
  if (!left || !tl) return;
  const maxLeft = Math.max(220, Math.min(640, window.innerWidth - 380));
  const lw = Math.max(220, Math.min(maxLeft, Number(prefs.leftWidth) || 340));
  left.style.width = lw + "px";
  const maxH = Math.max(80, Math.min(window.innerHeight * 0.55, window.innerHeight - 260));
  const th = Math.max(80, Math.min(maxH, Number(prefs.timelineHeight) || 188));
  tl.style.height = th + "px";
  updateTimelinePlayhead();
  refreshScrollbars();
}

function wireSplitters() {
  let drag = null;
  const start = (e, kind) => {
    e.preventDefault();
    const l = $("left").getBoundingClientRect(), t = $("timeline").getBoundingClientRect();
    drag = { kind, x: e.clientX, y: e.clientY, left: l.width, top: t.height };
    document.body.style.cursor = kind === "left" ? "col-resize" : "row-resize";
    document.body.style.userSelect = "none";
  };
  $("splitLeft").addEventListener("pointerdown", (e) => start(e, "left"));
  $("splitTimeline").addEventListener("pointerdown", (e) => start(e, "timeline"));
  window.addEventListener("pointermove", (e) => {
    if (!drag) return;
    if (drag.kind === "left") {
      const max = Math.max(220, Math.min(640, window.innerWidth - 380));
      prefs.leftWidth = Math.max(220, Math.min(max, drag.left + e.clientX - drag.x));
    } else {
      const max = Math.max(80, Math.min(window.innerHeight * 0.55, window.innerHeight - 260));
      prefs.timelineHeight = Math.max(80, Math.min(max, drag.top - (e.clientY - drag.y)));
    }
    applyPaneSizes();
    savePrefs();
  });
  const end = () => {
    if (!drag) return;
    drag = null;
    document.body.style.cursor = "";
    document.body.style.userSelect = "";
    applyView();
    renderTimeline();
  };
  window.addEventListener("pointerup", end);
  window.addEventListener("pointercancel", end);
  window.addEventListener("resize", applyPaneSizes);
}

function zoomBy(dir) {
  const values = [1, 1.5, 2, 3, 4, 6, 8];
  const cur = Number($("zoom").value) || 2;
  let i = values.indexOf(cur);
  if (i < 0) i = values.findIndex((v) => v >= cur);
  i = Math.max(0, Math.min(values.length - 1, i + (dir > 0 ? 1 : -1)));
  $("zoom").value = String(values[i]);
  applyView();
}

function setCompare(on) {
  state.showSource = on;
  $("btnCompare").classList.toggle("on", on);
  if (on && !state.srcWanted) { state.srcWanted = true; pump(); }
  draw();
}

// ---- opening sequences ------------------------------------------------------------

async function loadSeq(seq) {
  if (!seq.names.length) { setStatus("这个文件夹里没有序列帧 PNG", true); return; }
  if (state.exporting) { setStatus(`正在${state.exporting}，完成后再打开新序列`, true); return; }
  state.dirtyVideo = false;
  setStatus(`载入 ${seq.names.length} 帧…`);
  Activity.set("load", `载入 ${seq.name} · ${seq.names.length} 帧`, null, { prio: 5 });
  seq.ver = ++state.seqCounter;
  try {
    const info = await pool.load(seq);
    state.seq = Object.assign(seq, info);
  } catch (e) {
    setStatus("载入失败: " + e.message, true);
    return;
  } finally {
    Activity.done("load");
  }
  state.frames = [];
  state.src = [];
  state.orig = [];
  state.srcWanted = state.showSource;
  state.cur = 0;
  resetMatte();
  state.autoTint = state.seq.tint;
  canvas.width = state.seq.w;
  canvas.height = state.seq.h;
  ctx2d.clearRect(0, 0, canvas.width, canvas.height);
  $("hint").hidden = true;
  $("frameSlider").max = state.seq.n - 1;
  if (seq.fps) $("fps").value = Math.round(seq.fps * 100) / 100;
  updateSeqInfo();
  updateTabs();
  applyView();
  renderTimeline();
  if (state.selected === "__preset") renderParams();
  applyLoopRange();
  bump();
}

async function openDirHandle(dir) {
  const files = [];
  for await (const [name, h] of dir.entries()) if (h.kind === "file" && isFrame(name)) files.push(h);
  files.sort((a, b) => naturalCompare(a.name, b.name));
  const bufs = await Promise.all(files.map(async (h) => (await h.getFile()).arrayBuffer()));
  await loadSeq({ name: dir.name, dir, names: files.map((h) => h.name), files: bufs });
  idb.set("lastDir", dir);
  $("btnReopen").hidden = true;
}

async function openFiles(fileList, name) {
  const fs = [...fileList].filter((f) => isFrame(f.name)).sort((a, b) => naturalCompare(a.name, b.name));
  const bufs = await Promise.all(fs.map((f) => f.arrayBuffer()));
  await loadSeq({ name, dir: null, names: fs.map((f) => f.name), files: bufs });
}

async function pickDir() {
  if (!window.showDirectoryPicker) { $("dirFallback").click(); return; }
  try {
    const opts = { id: "postfx-seq", mode: "read" };
    const last = await idb.get("lastDir");
    if (last) opts.startIn = last;
    await openDirHandle(await window.showDirectoryPicker(opts));
  } catch (e) {
    if (e.name !== "AbortError") setStatus("打开失败: " + e.message, true);
  }
}

// ---- export -------------------------------------------------------------------------

// Run one job per frame at high priority; resolves with the result buffers.
function collect(kind, extra, label, range = null) {
  const seq = state.seq;
  const ids = range ? rangeIndices(range) : Array.from({ length: seq.n }, (_, i) => i);
  const total = ids.length;
  const out = new Array(seq.n);
  let done = 0;
  return new Promise((resolve, reject) => {
    for (const i of ids) {
      state.urgentQ.push({
        kind, i, ...extra,
        done: (d) => {
          out[i] = d.buf;
          done++;
          Activity.set("job", `${label} ${done}/${total}`, done / total, { prio: 10 });
          setStatus(`${label} ${done}/${total}`);
          if (done === total) { Activity.done("job"); resolve(out); }
        },
        fail: (err) => { state.urgentQ.length = 0; Activity.done("job"); reject(err); },
      });
    }
    Activity.set("job", `${label} 0/${total}`, 0, { prio: 10 });
    pump();
  });
}

// Write a set of files to <sequence folder>/<dirName>/, or download a zip.
async function saveSet(dirName, files) {
  const seq = state.seq;
  let target = null;
  if (seq.dir) {
    try {
      if ((await seq.dir.requestPermission({ mode: "readwrite" })) === "granted") {
        target = await seq.dir.getDirectoryHandle(dirName, { create: true });
        let n = 0;
        for await (const _ of target.keys()) n++; // eslint-disable-line no-unused-vars
        if (n && !confirm(`${seq.name}/${dirName}/ 里已有 ${n} 个文件，覆盖同名文件？\n（只动这个导出目录，原图不受影响）`)) return false;
      }
    } catch (e) {
      setStatus("没有写权限，改为下载 zip: " + e.message, true);
      target = null;
    }
  }
  if (target) {
    let k = 0;
    for (const f of files) {
      Activity.set("write", `写入 ${dirName}/ ${++k}/${files.length}`, k / files.length, { prio: 10 });
      await writeFile(target, f.name, f.data);
    }
    Activity.done("write");
    setStatus(`已导出 ${files.length} 个文件 → ${seq.name}/${dirName}/`);
  } else {
    download(`${safeName(seq.name)}_${dirName}.zip`, makeZip(files.map((f) => ({ name: `${dirName}/${f.name}`, data: f.data }))));
    setStatus(`已打包 ${files.length} 个文件为 zip`);
  }
  return true;
}

// Long jobs (export, apply matte) run in the background; the page stays
// usable.  `what` names the job so a second request can say what is running.
function setBusy(what) {
  state.exporting = what || false;
}

async function exportFrames() {
  const seq = state.seq;
  if (!seq) { setStatus("先打开一个序列", true); return; }
  if (state.exporting) { setStatus(`正在${state.exporting}，请稍候`, true); return; }
  const dirName = "postfx_" + safeName(state.preset.name);
  setBusy("导出特效帧");
  try {
    const range = loopRange();
    const bufs = await collect("png", { ver: "export" + Date.now(), json: JSON.stringify(state.preset) }, "导出", range);
    const files = rangeIndices(range).map((i) => ({ name: seq.names[i], data: new Uint8Array(bufs[i]) }));
    files.push({ name: "_preset.json", data: new TextEncoder().encode(JSON.stringify(state.preset, null, 2) + "\n") });
    if (await saveSet(dirName, files)) state.dirtyVideo = false;
  } catch (e) {
    setStatus("导出失败: " + e.message, true);
  } finally {
    setBusy(false);
    pump();
  }
}

function updateSeqInfo() {
  const seq = state.seq;
  if (!seq) return;
  const tags = [];
  if (seq.video) tags.push(`视频 ${seq.fps ? seq.fps.toFixed(2).replace(/\.?0+$/, "") + " fps" : ""}`.trim());
  if (state.matte && state.matte.applied) tags.push("已抠图");
  const r = loopRange();
  if (r.start !== 0 || r.end !== seq.n - 1) tags.push(`范围 ${r.start + 1}-${r.end + 1}`);
  if (!seq.dir) tags.push("导出为 zip");
  $("seqInfo").textContent = `${seq.name} · ${seq.w}×${seq.h} · ${seq.n} 帧${tags.length ? " · " + tags.join(" · ") : ""}`;
  $("seqInfo").title = seq.names.join("\n");
}

// ---- wiring ---------------------------------------------------------------------------

function wire() {
  $("btnOpen").onclick = pickDir;
  $("dirFallback").onchange = (e) => {
    const all = [...e.target.files];
    if (!all.length) return;
    const top = all.filter((f) => (f.webkitRelativePath || f.name).split("/").length <= 2);
    openFiles(top, (all[0].webkitRelativePath || "").split("/")[0] || "序列");
    e.target.value = "";
  };
  $("presetSel").onchange = (e) => {
    if (state.dirty && !confirm("当前预设有未保存的修改，放弃？")) { refreshPresetSelect(); return; }
    usePreset(e.target.value);
  };
  $("btnPresetSettings").onclick = () => select("__preset");
  $("btnPresetMore").onclick = () => {
    const box = $("presetMore");
    box.hidden = !box.hidden;
    $("btnPresetMore").setAttribute("aria-expanded", box.hidden ? "false" : "true");
    refreshScrollbars();
  };
  $("btnSave").onclick = () => savePreset(false);
  $("btnSaveAs").onclick = () => savePreset(true);
  $("btnDelete").onclick = () => {
    if (!(state.key || "").startsWith("u:")) return;
    const n = state.key.slice(2);
    if (!confirm(`删除预设「${n}」？${state.presetDir ? "\n（预设文件夹里的 JSON 不会删）" : ""}`)) return;
    delete state.user[n];
    saveUser();
    usePreset("b:" + state.builtins[0].name);
  };
  $("btnExportJson").onclick = () => download(safeName(state.preset.name) + ".json",
    new Blob([JSON.stringify(state.preset, null, 2) + "\n"], { type: "application/json" }));
  $("btnImport").onclick = () => $("fileImport").click();
  $("fileImport").onchange = async (e) => {
    const f = e.target.files[0];
    e.target.value = "";
    if (!f) return;
    try {
      const p = JSON.parse(await f.text());
      if (!p || !Array.isArray(p.layers)) throw new Error("不是预设文件（缺 layers）");
      let name = (p.name || f.name.replace(/\.json$/i, "")).trim();
      if (state.builtins.some((b) => b.name === name)) name += "-导入";
      if (state.user[name] && !confirm(`已有预设「${name}」，覆盖？`)) return;
      p.name = name;
      state.user[name] = p;
      saveUser();
      usePreset("u:" + name);
    } catch (err) { setStatus("导入失败: " + err.message, true); }
  };
  $("btnPresetDir").onclick = async () => {
    if (state.pendingPresetDir) return connectPresetDir(state.pendingPresetDir, true);
    if (!window.showDirectoryPicker) { alert("这个浏览器不支持文件夹访问，请用 Chrome 或 Edge"); return; }
    try { await connectPresetDir(await window.showDirectoryPicker({ id: "postfx-presets", mode: "readwrite" }), true); }
    catch (e) { if (e.name !== "AbortError") setStatus(e.message, true); }
  };
  $("btnExport").onclick = () => (state.mode === "matte" ? exportMatte() : exportFrames());
  $("viewport").addEventListener("wheel", (e) => {
    if (!state.seq) return;
    e.preventDefault();
    zoomBy(e.deltaY < 0 ? 1 : -1);
  }, { passive: false });
  $("btnAdd").onclick = () => addLayer($("addType").value);
  $("btnPlay").onclick = () => setPlaying(!state.playing);
  $("frameSlider").oninput = (e) => { setPlaying(false); state.cur = Number(e.target.value); draw(); pump(); };
  for (const id of ["zoom", "smooth", "fps"]) $(id).onchange = applyView;
  $("bg").onchange = () => {
    if ($("bg").value === "image" && !state.bgUrl) { $("fileBg").click(); return; }
    applyView();
  };
  $("fileBg").onchange = (e) => {
    const f = e.target.files[0];
    if (f) { state.bgUrl = URL.createObjectURL(f); $("bg").value = "image"; }
    else if (!state.bgUrl) $("bg").value = prefs.bg || "navy";
    applyView();
  };
  const cmp = $("btnCompare");
  cmp.onmousedown = () => setCompare(true);
  cmp.onmouseup = cmp.onmouseleave = () => state.showSource && setCompare(false);
  document.addEventListener("keydown", (e) => {
    if (e.target.matches("input, select, textarea") || $("videoDlg").open) return;
    if (e.code === "Space") { e.preventDefault(); setPlaying(!state.playing); }
    else if (e.code === "ArrowRight" || e.code === "ArrowLeft") {
      if (!state.seq) return;
      setPlaying(false);
      state.cur = (state.cur + (e.code === "ArrowRight" ? 1 : state.seq.n - 1)) % state.seq.n;
      draw();
    } else if (e.code === "KeyC" && !e.repeat) setCompare(true);
  });
  document.addEventListener("keyup", (e) => { if (e.code === "KeyC" && state.showSource) setCompare(false); });
  window.addEventListener("beforeunload", (e) => {
    if (state.dirty || state.dirtyVideo) { e.preventDefault(); e.returnValue = ""; }
  });

  const vp = $("viewport");
  vp.addEventListener("dragover", (e) => { if (e.dataTransfer.types.includes("Files")) { e.preventDefault(); vp.classList.add("drop"); } });
  vp.addEventListener("dragleave", () => vp.classList.remove("drop"));
  vp.addEventListener("drop", async (e) => {
    e.preventDefault();
    vp.classList.remove("drop");
    const video = [...e.dataTransfer.files].find(isVideoFile);
    if (video) { openVideo(video); return; }
    const items = [...e.dataTransfer.items].filter((it) => it.kind === "file");
    if (items.length === 1 && items[0].getAsFileSystemHandle) {
      const h = await items[0].getAsFileSystemHandle();
      if (h && h.kind === "directory") { openDirHandle(h); return; }
    }
    openFiles(e.dataTransfer.files, "拖入的文件");
  });
}

async function main() {
  if (!window.POSTFX_WORKER_SOURCE) {
    setStatus("缺少 engine.js：先运行 build.sh", true);
    return;
  }
  $("zoom").value = prefs.zoom || "2";
  $("smooth").checked = !!prefs.smooth;
  $("bg").value = prefs.bg || "navy";
  $("fps").value = prefs.fps || "15";
  const n = Math.max(1, Math.min(6, (navigator.hardwareConcurrency || 4) - 1));
  overlayScroll($("left"));
  overlayScroll($("tlScroll"));
  Activity.set("init", "启动渲染引擎…", null, { prio: 5 });
  pool = new Pool(n);
  const init = await pool.init();
  Activity.done("init");
  state.layerTypes = init.layerTypes;
  state.builtins = init.builtins;
  const groups = new Map();
  for (const t of state.layerTypes) {
    const g = t.group || "其它";
    if (!groups.has(g)) groups.set(g, el("optgroup", { label: g }));
    groups.get(g).append(el("option", { value: t.type, textContent: t.label + " · " + t.type }));
  }
  for (const g of groups.values()) $("addType").append(g);
  wire();
  wireMedia();
  wireSplitters();
  applyPaneSizes();
  applyView();
  setMode("fx");
  const key = prefs.preset && presetByKey(prefs.preset) ? prefs.preset : "b:档位4";
  usePreset(key);
  setStatus(`引擎就绪（${n} 个 worker）`);
  requestAnimationFrame(tick);

  const last = await idb.get("lastDir");
  if (last) {
    const b = $("btnReopen");
    b.textContent = "重新打开 " + last.name;
    b.hidden = false;
    b.onclick = async () => {
      try {
        if ((await last.requestPermission({ mode: "read" })) === "granted") await openDirHandle(last);
      } catch (e) { setStatus("打不开上次的文件夹: " + e.message, true); }
    };
  }
  const pd = await idb.get("presetDir");
  if (pd) connectPresetDir(pd, false).catch(() => {});
}

main().catch((e) => setStatus("启动失败: " + e.message, true));
