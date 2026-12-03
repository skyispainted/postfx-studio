// Video import and background removal for PostFX Studio.
//
// Loaded after app.js and shares its globals (state, pool, $, el, ...).
// Everything runs in the browser: the video is decoded by the browser's own
// <video> element and sampled frame by frame onto a canvas; matting runs in
// the wasm workers (engine/matte.go).
"use strict";

// ---- shared helpers ------------------------------------------------------------

const VIDEO_RE = /\.(mp4|m4v|webm|mov|mkv|ogv)$/i;
const isVideoFile = (f) => !!f && ((f.type || "").startsWith("video/") || VIDEO_RE.test(f.name || ""));
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const clampN = (v, lo, hi) => Math.min(hi, Math.max(lo, v));
const num = (id) => Number($(id).value);

function once(target, ev, ms, errMsg) {
  return new Promise((res, rej) => {
    let timer = 0;
    const off = () => {
      clearTimeout(timer);
      target.removeEventListener(ev, ok);
      target.removeEventListener("error", bad);
    };
    const ok = () => { off(); res(); };
    const bad = () => { off(); rej(new Error(errMsg || "视频读取出错")); };
    target.addEventListener(ev, ok);
    target.addEventListener("error", bad);
    if (ms) timer = setTimeout(() => { off(); rej(new Error(errMsg || "视频读取超时")); }, ms);
  });
}

function fmtBytes(b) {
  if (b >= 1 << 30) return (b / (1 << 30)).toFixed(1) + " GB";
  if (b >= 1 << 20) return Math.round(b / (1 << 20)) + " MB";
  return Math.round(b / 1024) + " KB";
}

const fmtNum = (v, d = 2) => String(Math.round(v * 10 ** d) / 10 ** d);

// ---- video probing --------------------------------------------------------------

const COMMON_FPS = [12, 15, 23.976, 24, 25, 29.97, 30, 48, 50, 59.94, 60, 120];

// Browsers do not expose a video's frame rate.  Play a moment muted and
// read the media time of each presented frame (requestVideoFrameCallback);
// dropped frames only make gaps longer, so a low percentile of the gaps is
// the frame interval.
async function measureFps(v) {
  if (!("requestVideoFrameCallback" in v)) return 0;
  const times = [];
  await new Promise((res) => {
    let done = false;
    const finish = () => { if (!done) { done = true; res(); } };
    const cb = (_, meta) => {
      times.push(meta.mediaTime);
      if (times.length >= 24) finish(); else v.requestVideoFrameCallback(cb);
    };
    v.requestVideoFrameCallback(cb);
    v.play().catch(finish);
    setTimeout(finish, 2500);
  });
  v.pause();
  const gaps = [];
  for (let i = 1; i < times.length; i++) {
    const d = times[i] - times[i - 1];
    if (d > 1e-4) gaps.push(d);
  }
  if (gaps.length < 3) return 0;
  gaps.sort((a, b) => a - b);
  const fps = 1 / gaps[Math.floor(gaps.length * 0.25)];
  const near = COMMON_FPS.reduce((a, b) => (Math.abs(b - fps) < Math.abs(a - fps) ? b : a));
  return Math.abs(near - fps) / near < 0.03 ? near : Math.round(fps * 100) / 100;
}

async function probeVideo(file) {
  const v = document.createElement("video");
  v.muted = true;
  v.playsInline = true;
  v.preload = "auto";
  // in the layout (frames must be composited for requestVideoFrameCallback)
  // but invisible
  Object.assign(v.style, { position: "fixed", left: "0", top: "0", width: "2px", height: "2px",
    opacity: "0.01", pointerEvents: "none", zIndex: "-1" });
  document.body.append(v);
  const url = URL.createObjectURL(file);
  const dispose = () => { v.removeAttribute("src"); v.load(); v.remove(); URL.revokeObjectURL(url); };
  v.src = url;
  try {
    await once(v, "loadeddata", 20000,
      "浏览器无法解码这个视频（常见于 HEVC / ProRes 编码）。请先转成 H.264 MP4 或 WebM 再导入。");
  } catch (e) {
    dispose();
    throw e;
  }
  const info = { v, dispose, w: v.videoWidth, h: v.videoHeight, duration: v.duration, fps: 0 };
  if (!info.w || !info.h || !isFinite(info.duration)) {
    dispose();
    throw new Error("读不到视频的尺寸或时长");
  }
  info.fps = await measureFps(v);
  v.currentTime = 0;
  return info;
}

// ---- import dialog ----------------------------------------------------------------

let vctx = null; // { file, info, busy, cancel }

async function openVideo(file) {
  if (vctx && vctx.busy) { setStatus("正在导入另一个视频，完成或取消后再试", true); return; }
  if (state.exporting) { setStatus(`正在${state.exporting}，完成后再导入视频`, true); return; }
  if (state.dirtyVideo && !confirm("当前视频序列还没导出，换一个视频会丢掉它，继续？")) return;
  setStatus(`读取视频信息：${file.name}…`);
  Activity.set("probe", `读取视频信息：${file.name}`, null, { prio: 5 });
  let info;
  try {
    info = await probeVideo(file);
  } catch (e) {
    setStatus(e.message, true);
    alert(e.message);
    return;
  } finally {
    Activity.done("probe");
  }
  if (vctx) vctx.info.dispose();
  vctx = { file, info, busy: false, cancel: false };
  const srcFps = info.fps;
  $("vStart").value = 0;
  $("vEnd").value = fmtNum(info.duration, 3);
  $("vStart").max = $("vEnd").max = fmtNum(info.duration, 3);
  $("vFps").value = prefs.vFps || (srcFps && srcFps < 15 ? srcFps : 15);
  $("vMax").value = prefs.vMax || 100;
  $("vScale").value = prefs.vScale || suggestScale(info.w, info.h);
  $("vMatte").checked = prefs.vMatte !== false;
  const total = srcFps ? Math.round(info.duration * srcFps) : 0;
  $("vInfo").innerHTML = "";
  $("vInfo").append(
    el("div", { textContent: file.name, className: "vname" }),
    el("div", { className: "mono", textContent:
      `${info.w}×${info.h} · ${fmtNum(info.duration)} 秒 · ` +
      (srcFps ? `约 ${fmtNum(srcFps, 3)} fps · 共约 ${total} 帧` : "帧率未知") +
      ` · ${fmtBytes(file.size)}` }));
  $("vGo").disabled = false;
  updateVideoPlan();
  $("videoDlg").showModal();
  setStatus("");
}

// Long side ~440 px: the size titles end up at in game; good preview speed.
function suggestScale(w, h) {
  const s = 440 / Math.max(w, h);
  return s >= 1 ? 1 : Math.round(s * 100) / 100;
}

function videoPlan() {
  const I = vctx.info;
  const start = clampN(num("vStart") || 0, 0, I.duration);
  const end = clampN(num("vEnd") || I.duration, start, I.duration);
  const range = Math.max(0, end - start);
  let fps = num("vFps") || 15;
  const maxN = Math.max(2, Math.round(num("vMax") || 100));
  // frames at start + i/fps, rounded like ffmpeg's fps filter, all before `end`
  let n = Math.max(1, Math.round(range * fps));
  while (n > 1 && (n - 1) / fps >= range) n--;
  let lowered = false;
  if (n > maxN && range > 0) { fps = maxN / range; n = maxN; lowered = true; }
  const scale = clampN(num("vScale") || 1, 0.01, 1);
  const w = Math.max(1, Math.round(I.w * scale));
  const h = Math.max(1, Math.round(I.h * scale));
  return { start, end, range, fps, n, lowered, scale, w, h };
}

// Measured: a typical 5-layer preset costs ~25 ms per 40 k px per frame, per
// worker.  Each worker keeps two copies of the frames (loaded + matted), the
// page keeps up to four preview caches.
function costOf(plan) {
  const px = plan.w * plan.h;
  const workers = pool ? pool.workers.length : 4;
  return {
    px,
    ms: Math.max(1, Math.round(px / 40000 * 25)),
    mem: plan.n * px * 4 * (2 * workers + 4),
  };
}

function updateVideoPlan() {
  if (!vctx) return;
  const I = vctx.info;
  const P = videoPlan();
  const C = costOf(P);
  if (document.activeElement !== $("vWidth")) $("vWidth").value = P.w;
  $("vSize").textContent = `→ ${P.w}×${P.h}`;
  const step = I.fps ? I.fps / P.fps : 0;
  $("vSummary").innerHTML = "";
  $("vSummary").append(
    el("div", {}, el("b", { textContent: `导入 ${P.n} 帧` }),
      ` · ${fmtNum(P.range)} 秒 · ${fmtNum(P.fps, 3)} fps` +
      (step ? `（约每 ${fmtNum(step, 1)} 个源帧取 1 帧）` : "")),
    el("div", { textContent: `输出 ${P.w}×${P.h} · 每帧特效约 ${C.ms} ms · 预计内存约 ${fmtBytes(C.mem)}` }));
  const warn = [];
  if (P.lowered) warn.push(["info", `按原帧率会超过 ${Math.round(num("vMax"))} 帧上限，已把帧率降到 ${fmtNum(P.fps, 3)} fps（时长不截断）。`]);
  if (step && step < 0.999) warn.push(["info", "抽帧帧率高于视频帧率，会出现重复帧。"]);
  const long = Math.max(P.w, P.h);
  if (long > 1280 || C.px > 1_000_000) {
    warn.push(["bad", `尺寸 ${P.w}×${P.h} 太大：每帧特效约 ${C.ms} ms，调参数和播放会明显卡顿。建议把长边缩到 600 以内（倍率 ${fmtNum(600 / Math.max(I.w, I.h))} 左右）。`]);
  } else if (long > 640 || C.px > 250_000) {
    warn.push(["warn", `尺寸偏大：每帧特效约 ${C.ms} ms，复杂预设下预览可能不流畅。`]);
  }
  if (C.mem > 2 * 2 ** 30) warn.push(["bad", `预计占用内存 ${fmtBytes(C.mem)}，浏览器标签页可能崩溃。请减小缩放倍率或帧数。`]);
  else if (C.mem > 800 * 2 ** 20) warn.push(["warn", `预计占用内存 ${fmtBytes(C.mem)}，内存小的电脑可能吃紧。`]);
  if (P.n > 300) warn.push(["warn", `${P.n} 帧较多，导入、抠图和导出都会慢一些。`]);
  if (P.range <= 0) warn.push(["bad", "结束时间必须大于起始时间。"]);
  $("vWarn").innerHTML = "";
  for (const [lvl, msg] of warn) $("vWarn").append(el("div", { className: "vwarn " + lvl, textContent: msg }));
  $("vGo").disabled = P.range <= 0 || vctx.busy;
  vctx.severe = warn.some(([lvl]) => lvl === "bad");
}

async function seekTo(v, t) {
  const painted = "requestVideoFrameCallback" in v
    ? new Promise((r) => v.requestVideoFrameCallback(() => r())) : null;
  const seeked = once(v, "seeked", 15000, "视频跳帧超时");
  v.currentTime = t;
  await seeked;
  // the frame is decoded at 'seeked'; waiting for it to be presented as well
  // guards against drawing the previous frame on some decoders
  if (painted) await Promise.race([painted, sleep(120)]);
}

async function runVideoImport() {
  const P = videoPlan();
  if (vctx.severe && !confirm("当前设置有红色警告，仍然导入？")) return;
  Object.assign(prefs, { vFps: num("vFps"), vMax: num("vMax"), vScale: num("vScale"), vMatte: $("vMatte").checked });
  savePrefs();
  const job = vctx;
  job.busy = true;
  job.cancel = false;
  const wantMatte = $("vMatte").checked;
  // the dialog only collects options: decoding runs in the background and
  // reports through the activity indicator, so the page stays usable
  $("videoDlg").close();
  const cancel = () => { job.cancel = true; };
  const { v } = job.info;
  const canvasV = document.createElement("canvas");
  canvasV.width = P.w;
  canvasV.height = P.h;
  const cx = canvasV.getContext("2d", { willReadFrequently: true });
  cx.imageSmoothingEnabled = true;
  cx.imageSmoothingQuality = "high";
  // land in the middle of a source frame, never on its boundary
  const half = job.info.fps ? 0.5 / job.info.fps : 0.001;
  const digits = Math.max(4, String(P.n).length);
  const frames = [];
  const names = [];
  const t0 = performance.now();
  const name = job.file.name;
  try {
    for (let i = 0; i < P.n; i++) {
      if (job.cancel) throw new Error("已取消导入");
      const t = Math.min(P.start + i / P.fps + half, job.info.duration - 1e-3);
      await seekTo(v, t);
      cx.clearRect(0, 0, P.w, P.h);
      cx.drawImage(v, 0, 0, P.w, P.h);
      frames.push(cx.getImageData(0, 0, P.w, P.h).data.buffer);
      names.push(`asset_${String(i + 1).padStart(digits, "0")}.png`);
      const left = (performance.now() - t0) / (i + 1) * (P.n - i - 1) / 1000;
      Activity.set("video", `导入视频 ${name} · ${i + 1}/${P.n} 帧 · 剩余约 ${Math.ceil(left)} 秒`, (i + 1) / P.n,
        { prio: 8, cancel });
    }
    Activity.done("video");
    if (job.cancel) throw new Error("已取消导入");
    const stem = name.replace(/\.[^.]+$/, "");
    await loadSeq({ name: stem, dir: null, raw: true, video: true, w: P.w, h: P.h, names, frames, fps: P.fps });
    if (state.seq && state.seq.name === stem) {
      state.seq.frames = null; // the workers hold them now
      state.dirtyVideo = true;
      setStatus(`已导入 ${P.n} 帧 ${P.w}×${P.h}`);
      if (wantMatte) setMode("matte");
    }
  } catch (e) {
    setStatus("视频导入失败: " + e.message, !/取消/.test(e.message));
  } finally {
    Activity.done("video");
    job.busy = false;
    job.info.dispose();
    if (vctx === job) vctx = null;
  }
}

function wireVideoDialog() {
  for (const id of ["vStart", "vEnd", "vFps", "vMax", "vScale"]) $(id).addEventListener("input", updateVideoPlan);
  $("vWidth").addEventListener("input", () => {
    if (!vctx) return;
    const w = num("vWidth");
    if (w > 0) $("vScale").value = fmtNum(clampN(w / vctx.info.w, 0.01, 1), 4);
    updateVideoPlan();
  });
  $("vWidth").addEventListener("change", updateVideoPlan);
  for (const b of document.querySelectorAll("#videoDlg .chip")) {
    b.addEventListener("click", () => {
      if (b.dataset.scale) $("vScale").value = b.dataset.scale;
      if (b.dataset.fps) $("vFps").value = b.dataset.fps === "src" ? (vctx.info.fps || 30) : b.dataset.fps;
      updateVideoPlan();
    });
  }
  $("vGo").onclick = runVideoImport;
  $("vCancel").onclick = () => $("videoDlg").close();
  $("videoDlg").addEventListener("close", () => {
    if (vctx && !vctx.busy) { vctx.info.dispose(); vctx = null; }
  });
  $("btnVideo").onclick = () => $("fileVideo").click();
  $("fileVideo").onchange = (e) => {
    const f = e.target.files[0];
    e.target.value = "";
    if (f) openVideo(f);
  };
}

// ---- background removal -------------------------------------------------------------

const MATTE_DEFAULTS = {
  mode: "range", samples: [], protect: [], fuzz: 40, autoNoise: true, protectFuzz: 20,
  bias: 1.4, despill: true, subject: true, grow: 8, speck: 4, choke: 0, feather: 0, defringe: 1,
};

function resetMatte() {
  // v2: the default became colour range; earlier saved "unmix" prefs are dropped
  const keep = { ...prefs.matteV2 };
  delete keep.samples;
  delete keep.protect;
  const p = { ...clone(MATTE_DEFAULTS), ...keep };
  state.matte = { p, ver: 1, json: JSON.stringify(p), cache: { matte: [], mask: [] },
    view: "result", pick: "set", applied: false, appliedJson: null, info: null, ms: 0 };
  updateTabs();
  if (state.mode === "matte") renderMattePanel();
}

let matteQueued = false;
function matteChanged(rebuild) {
  const M = state.matte;
  M.ver++;
  M.json = JSON.stringify(M.p);
  const { samples, protect, ...rest } = M.p; // eslint-disable-line no-unused-vars
  prefs.matteV2 = rest;
  savePrefs();
  if (rebuild) renderMattePanel();
  updateMatteStatus();
  if (!matteQueued) {
    matteQueued = true;
    requestAnimationFrame(() => {
      matteQueued = false;
      for (const k of [...state.inflight.keys()]) if (typeof k === "string" && /^(matte|mask)/.test(k)) state.inflight.delete(k);
      pump();
    });
  }
}

const imgOf = (d) => new ImageData(new Uint8ClampedArray(d.buf), state.seq.w, state.seq.h);

function nextMatteJob() {
  const seq = state.seq;
  const M = state.matte;
  // the unmatted current frame first: the eyedropper samples from it
  for (const i of [state.cur, ...(M.view === "orig" ? [...Array(seq.n).keys()] : [])]) {
    if (!state.orig[i] && !state.inflight.has("o" + i)) {
      state.inflight.set("o" + i, 1);
      return {
        kind: "orig", i,
        done: (d) => { state.orig[i] = imgOf(d); state.inflight.delete("o" + i); if (i === state.cur) draw(); },
        fail: () => state.inflight.delete("o" + i),
      };
    }
  }
  if (M.view === "orig") return null;
  const kind = M.view === "mask" ? "mask" : "matte";
  const cache = M.cache[kind];
  for (let k = 0; k < seq.n; k++) {
    const i = (state.cur + k) % seq.n;
    const key = kind + i;
    if ((cache[i] && cache[i].ver === M.ver) || state.inflight.get(key) === M.ver) continue;
    const ver = M.ver;
    state.inflight.set(key, ver);
    return {
      kind, i, matte: M.json,
      done: (d) => {
        if (state.inflight.get(key) === ver) state.inflight.delete(key);
        if (!cache[i] || cache[i].ver <= ver) {
          cache[i] = { ver, img: imgOf(d) };
          if (i === state.cur) draw();
        }
        if (ver === M.ver && i === state.cur && d.info) { M.info = d.info; updateMatteInfo(); }
        M.ms = M.ms ? M.ms * 0.9 + d.ms * 0.1 : d.ms;
        updateMatteStatus();
      },
      fail: (err) => {
        state.inflight.delete(key);
        if (ver === M.ver) setStatus("抠图参数错误: " + err.message, true);
      },
    };
  }
  return null;
}

function matteImage(i) {
  const M = state.matte;
  if (!M) return null;
  if (M.view === "orig") return state.orig[i];
  const c = M.cache[M.view === "mask" ? "mask" : "matte"][i];
  return c ? c.img : state.orig[i];
}

function updateMatteStatus() {
  const seq = state.seq;
  const M = state.matte;
  if (!seq || state.mode !== "matte" || M.view === "orig") { Activity.done("matte"); return; }
  const c = M.cache[M.view === "mask" ? "mask" : "matte"];
  const ok = c.filter((f) => f && f.ver === M.ver).length;
  if (ok < seq.n) Activity.set("matte", `计算${M.view === "mask" ? "蒙版" : "抠图"}预览 ${ok}/${seq.n}`, ok / seq.n);
  else Activity.done("matte");
  if (state.exporting) return;
  setStatus(ok === seq.n ? `抠图预览就绪 · ${seq.n} 帧 · 约 ${Math.round(M.ms)} ms/帧` : `抠图预览 ${ok}/${seq.n}`);
}

function updateMatteInfo() {
  const box = $("matteInfo");
  const M = state.matte;
  if (!box || !M.info) return;
  const auto = !M.p.samples.length;
  box.innerHTML = "";
  box.append(
    el("span", { className: "swatch small", style: `background:${M.info.bg}` }),
    `${auto ? "自动底色" : "底色"} ${M.info.bg} · 底噪 ${M.info.noise} · 本帧全透明 ${Math.round(M.info.clear * 100)}%`);
}

function fetchOrig(i) {
  if (state.orig[i]) return Promise.resolve(state.orig[i]);
  return new Promise((res, rej) => {
    state.urgentQ.push({ kind: "orig", i, done: (d) => { state.orig[i] = imgOf(d); res(state.orig[i]); }, fail: rej });
    pump();
  });
}

async function pickColor(e) {
  const seq = state.seq;
  if (!seq || state.mode !== "matte") return;
  const r = canvas.getBoundingClientRect();
  const x = Math.floor((e.clientX - r.left) / r.width * seq.w);
  const y = Math.floor((e.clientY - r.top) / r.height * seq.h);
  if (x < 0 || y < 0 || x >= seq.w || y >= seq.h) return;
  const img = await fetchOrig(state.cur);
  // 3x3 average, like Photoshop's "3 by 3 Average" sample size
  let sr = 0, sg = 0, sb = 0, n = 0;
  for (let yy = Math.max(0, y - 1); yy <= Math.min(seq.h - 1, y + 1); yy++) {
    for (let xx = Math.max(0, x - 1); xx <= Math.min(seq.w - 1, x + 1); xx++) {
      const k = 4 * (yy * seq.w + xx);
      sr += img.data[k]; sg += img.data[k + 1]; sb += img.data[k + 2]; n++;
    }
  }
  const hex = "#" + [sr, sg, sb].map((v) => Math.round(v / n).toString(16).padStart(2, "0")).join("");
  const M = state.matte;
  const mode = e.altKey ? "protect" : e.shiftKey ? "add" : M.pick;
  if (mode === "protect") {
    if (!M.p.protect.includes(hex)) M.p.protect = [...M.p.protect, hex].slice(-8);
  } else if (mode === "add") {
    if (!M.p.samples.includes(hex)) M.p.samples = [...M.p.samples, hex].slice(-8);
  } else {
    M.p.samples = [hex];
  }
  matteChanged(true);
}

function swatchRow(label, list, onRemove, emptyText) {
  const row = el("div", { className: "swatches" }, el("span", { className: "swlabel", textContent: label }));
  if (!list.length) row.append(el("span", { className: "muted small", textContent: emptyText }));
  list.forEach((c, i) => {
    row.append(el("span", { className: "swchip", title: c },
      el("span", { className: "swatch", style: `background:${c}` }), el("span", { className: "mono small", textContent: c }),
      el("button", { className: "del", textContent: "✕", title: "移除", onclick: () => onRemove(i) })));
  });
  return row;
}

function segmented(options, value, onChange) {
  const box = el("div", { className: "seg" });
  for (const [v, label, title] of options) {
    box.append(el("button", { textContent: label, title: title || "", className: v === value ? "on" : "",
      onclick: () => onChange(v) }));
  }
  return box;
}

function checkRow(label, value, onChange, help) {
  const cb = el("input", { type: "checkbox", checked: !!value, onchange: () => onChange(cb.checked) });
  const rows = [el("div", { className: "row wide" }, el("label", { textContent: label, title: help || "" }),
    el("label", { className: "inline" }, cb, " 开启"))];
  if (help) rows.push(el("div", { className: "row wide" }, el("span"), el("div", { className: "help", textContent: help })));
  return rows;
}

function renderMattePanel() {
  const box = $("mattePanel");
  if (!box || !state.matte) return;
  const M = state.matte;
  const p = M.p;
  const set = (k, rebuild) => (v) => { p[k] = v; matteChanged(rebuild); };
  box.innerHTML = "";
  box.append(
    el("div", { className: "panel-title matte-head" }, "抠图设置",
      el("span", { className: "muted small", textContent: "按颜色选择 · 类似 PS 色彩范围" })),
    el("div", { className: "muted small", innerHTML:
      "在预览上<b>点击</b>取底色；<b>Shift+点击</b>加选底色；<b>Alt+点击</b>选要保留的颜色。没取色时自动用画面边框的颜色。" }),
    el("div", { className: "row wide" }, el("label", { textContent: "点击时" }),
      segmented([["set", "取底色"], ["add", "加选底色"], ["protect", "保留颜色"]], M.pick,
        (v) => { M.pick = v; renderMattePanel(); })),
    swatchRow("底色", p.samples, (i) => { p.samples.splice(i, 1); matteChanged(true); }, "自动（画面边框）"),
    swatchRow("保留", p.protect, (i) => { p.protect.splice(i, 1); matteChanged(true); }, "无"));

  const mode = el("select");
  mode.append(el("option", { value: "range", textContent: "色彩范围（默认，多种底色 / 渐变底）" }),
    el("option", { value: "unmix", textContent: "反混合（纯色绿幕，光晕更通透）" }));
  mode.value = p.mode;
  mode.onchange = () => {
    p.mode = mode.value;
    p.fuzz = p.mode === "range" ? 40 : 0;
    matteChanged(true);
  };
  box.append(el("div", { className: "row wide" }, el("label", { textContent: "方式" }), mode));

  if (p.mode === "unmix") {
    box.append(...numberRow("容差", { type: "float", min: 0, max: 120, step: 1, default: 0 }, p.fuzz, set("fuzz"),
      "在底色自身的噪声之上再放宽多少色阶。底色边缘有残留就加大"));
    box.append(...checkRow("自动底噪", p.autoNoise, set("autoNoise"), "按画面边框测出的底色波动自动加容差（压缩视频的绿幕会抖动几到几十个色阶）"));
    box.append(...numberRow("去色边", { type: "float", min: 0, max: 3, step: 0.1, default: 1 }, p.defringe ?? 1, set("defringe"),
      "去掉压缩视频在主体外侧留下的一圈弱色边：亮度没变化、只是颜色偏了的像素按底色处理。0 = 关闭；光晕被削弱时调小"));
  } else {
    box.append(...numberRow("颜色容差", { type: "float", min: 1, max: 150, step: 1, default: 40 }, p.fuzz, set("fuzz"),
      "与底色的色差（ΔE）小于它就去掉，越大去掉的颜色越多"));
  }
  if (p.protect.length) {
    box.append(...numberRow("保留色容差", { type: "float", min: 1, max: 100, step: 1, default: 20 }, p.protectFuzz, set("protectFuzz")));
  }
  box.append(...numberRow("半透明压暗", { type: "float", min: 0.5, max: 3, step: 0.05, default: 1.4 }, p.bias, set("bias"),
    "大于 1 时半透明部分更透明，消除半透明和全透明之间的台阶；1 = 不改"));
  box.append(...checkRow("去溢色", p.despill, set("despill"), "去掉边缘和光晕里底色的颜色（绿幕边上的绿边）"));
  box.append(...checkRow("只保留主体", p.subject, set("subject", true), "只保留和主体连在一起的区域（按全部帧合并计算），去掉画面里其它杂物"));
  if (p.subject) {
    box.append(...numberRow("主体外扩", { type: "int", min: 0, max: 60, step: 1, default: 8 }, p.grow, set("grow"),
      "主体区域向外放宽的像素，光晕被切掉时加大"));
  }
  box.append(...numberRow("去杂点", { type: "int", min: 0, max: 500, step: 1, default: 4 }, p.speck, set("speck"),
    "小于这么多像素的孤立斑点去掉"));
  box.append(...numberRow("收边", { type: "float", min: -4, max: 4, step: 0.5, default: 0 }, p.choke, set("choke"),
    "大于 0 向内收缩边缘，小于 0 向外扩"));
  box.append(...numberRow("羽化", { type: "float", min: 0, max: 4, step: 0.1, default: 0 }, p.feather, set("feather")));

  box.append(el("div", { className: "row wide" }, el("label", { textContent: "查看" }),
    segmented([["result", "结果"], ["mask", "蒙版"], ["orig", "原图"]], M.view, (v) => {
      M.view = v;
      for (const k of [...state.inflight.keys()]) if (typeof k === "string" && /^(matte|mask)/.test(k)) state.inflight.delete(k);
      updateBadge();
      renderMattePanel();
      draw();
      updateMatteStatus();
      pump();
    })));
  box.append(el("div", { id: "matteInfo", className: "matte-info small" }));
  updateMatteInfo();

  const actions = el("div", { className: "matte-actions" },
    el("button", { className: "primary", textContent: M.applied && M.appliedJson === M.json ? "已应用 ✓ 去加特效 ▸" : "应用到全部帧 ▸",
      title: "用当前参数抠全部帧，然后切到「特效」；特效从抠好的帧上渲染（原文件不动）", onclick: () => applyMatte(false) }),
    M.applied ? el("button", { textContent: "恢复原图", title: "特效改回从未抠图的帧渲染", onclick: restoreMatte }) : null,
    el("button", { textContent: "重置参数", onclick: () => {
      state.matte.p = clone(MATTE_DEFAULTS);
      matteChanged(true);
    } }));
  box.append(actions);
}

function clearFxCaches() {
  state.frames = [];
  state.src = [];
  state.srcWanted = state.showSource;
}

async function applyMatte(stay) {
  const seq = state.seq;
  const M = state.matte;
  if (!seq) return false;
  if (state.exporting) { setStatus(`正在${state.exporting}，请稍候`, true); return false; }
  if (M.applied && M.appliedJson === M.json) {
    if (!stay) setMode("fx");
    return true;
  }
  setBusy("抠图");
  try {
    const json = M.json;
    const bufs = await collect("matte", { matte: json }, "抠图");
    setStatus("把抠好的帧交给引擎…");
    Activity.set("job", "把抠好的帧交给特效引擎…", null, { prio: 10 });
    const info = await pool.setFrames(bufs, seq.w, seq.h);
    Activity.done("job");
    M.applied = true;
    M.appliedJson = json;
    state.autoTint = info.tint;
    clearFxCaches();
    updateSeqInfo();
    setStatus(`已抠图 ${seq.n} 帧`);
    updateTabs();
    if (!stay) setMode("fx");
    else renderMattePanel();
    bump();
    return true;
  } catch (e) {
    Activity.done("job");
    setStatus("抠图失败: " + e.message, true);
    return false;
  } finally {
    setBusy(false);
    pump();
  }
}

async function restoreMatte() {
  if (!state.seq) return;
  if (state.exporting) { setStatus(`正在${state.exporting}，请稍候`, true); return; }
  setBusy("恢复原图");
  Activity.set("job", "恢复未抠图的帧…", null, { prio: 10 });
  try {
    const info = await pool.setFrames(null);
    state.matte.applied = false;
    state.matte.appliedJson = null;
    state.autoTint = info.tint;
    clearFxCaches();
    updateSeqInfo();
    updateTabs();
    renderMattePanel();
    bump();
    setStatus("已恢复为未抠图的帧");
  } catch (e) {
    setStatus("恢复失败: " + e.message, true);
  } finally {
    Activity.done("job");
    setBusy(false);
    pump();
  }
}

async function exportMatte() {
  const seq = state.seq;
  if (!seq) { setStatus("先打开一个序列或视频", true); return; }
  if (state.exporting) { setStatus(`正在${state.exporting}，请稍候`, true); return; }
  if (!(await applyMatte(true))) return;
  setBusy("导出抠图帧");
  try {
    const bufs = await collect("curpng", {}, "编码");
    const files = seq.names.map((n, i) => ({ name: n, data: new Uint8Array(bufs[i]) }));
    files.push({ name: "_matte.json", data: new TextEncoder().encode(JSON.stringify(state.matte.p, null, 2) + "\n") });
    if (await saveSet("matte", files)) state.dirtyVideo = false;
  } catch (e) {
    setStatus("导出失败: " + e.message, true);
  } finally {
    setBusy(false);
    pump();
  }
}

function updateTabs() {
  const has = !!state.seq;
  const m = $("tabMatte");
  m.disabled = !has;
  m.title = has ? "按颜色去除背景" : "先打开序列或视频";
  m.querySelector(".tab-done").hidden = !(state.matte && state.matte.applied);
  for (const b of document.querySelectorAll("#modeTabs button")) {
    b.classList.toggle("on", b.dataset.mode === state.mode);
    b.setAttribute("aria-selected", b.dataset.mode === state.mode ? "true" : "false");
  }
}

function setMode(m) {
  if (m === "matte" && !state.seq) { setStatus("先打开序列或视频，再抠图", true); return; }
  state.mode = m;
  if (state.showSource) setCompare(false);
  document.body.classList.toggle("mode-matte", m === "matte");
  document.body.classList.toggle("mode-fx", m !== "matte");
  $("fxPanel").hidden = m === "matte";
  $("mattePanel").hidden = m !== "matte";
  canvas.classList.toggle("pick", m === "matte");
  const exp = $("btnExport");
  exp.textContent = m === "matte" ? "导出抠图帧" : "导出特效帧";
  exp.title = m === "matte"
    ? "把抠好的透明 PNG 写到 序列目录/matte/，或下载 zip"
    : "按当前预设渲染整段，写到 序列目录/postfx_<预设名>/";
  updateTabs();
  updateBadge();
  if (m === "matte") {
    Activity.done("render");
    renderMattePanel();
    updateMatteStatus();
  } else {
    Activity.done("matte");
    if (state.seq) progress();
    renderTimeline();
    applyPaneSizes();
  }
  refreshScrollbars();
  draw();
  pump();
}

function updateBadge() {
  const b = $("modeBadge");
  if (!state.seq) { b.textContent = ""; return; }
  if (state.mode === "matte") {
    const v = { result: "结果", mask: "蒙版", orig: "原图" }[state.matte.view] || "";
    b.textContent = `抠图 · ${v} · 点击取底色`;
  } else {
    b.textContent = state.matte && state.matte.applied ? "特效 · 基于抠图帧" : "特效";
  }
}

function wireMedia() {
  wireVideoDialog();
  for (const b of document.querySelectorAll("#modeTabs button")) b.onclick = () => setMode(b.dataset.mode);
  canvas.addEventListener("click", pickColor);
  // Alt+click would otherwise focus the browser menu bar on Windows
  canvas.addEventListener("mousedown", (e) => { if (state.mode === "matte" && e.altKey) e.preventDefault(); });
}
