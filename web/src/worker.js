// PostFX render worker.  tools/bundle.js prepends Go's wasm_exec.js and the
// wasm module (base64, WASM_B64) and the page starts it from a Blob URL, so
// the whole studio also works when index.html is opened straight from disk.
"use strict";

function b64bytes(s) {
  const bin = atob(s);
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out;
}

const ready = (async () => {
  const go = new Go();
  const { instance } = await WebAssembly.instantiate(b64bytes(WASM_B64), go.importObject);
  go.run(instance); // registers globalThis.postfx, then parks in select{}
})();

let size = 0;

function result(json) {
  const r = JSON.parse(json);
  if (r && r.error) throw new Error(r.error);
  return r;
}

self.onmessage = async (e) => {
  const m = e.data;
  try {
    await ready;
    switch (m.type) {
      case "init":
        self.postMessage({ type: "init", id: m.id,
          layerTypes: JSON.parse(postfx.layerTypes()), builtins: JSON.parse(postfx.builtins()) });
        break;
      case "load": {
        const r = result(postfx.load(m.names, m.files.map((b) => new Uint8Array(b))));
        size = r.w * r.h * 4;
        self.postMessage({ type: "loaded", id: m.id, info: r });
        break;
      }
      case "job": {
        let tint = null;
        if (m.preset != null) tint = result(postfx.setPreset(m.preset)).tint;
        if (m.kind === "png") {
          const png = postfx.png(m.i);
          if (!png) throw new Error("PNG 编码失败");
          self.postMessage({ type: "done", id: m.id, i: m.i, tint, buf: png.buffer }, [png.buffer]);
        } else {
          const px = new Uint8Array(size);
          const err = m.kind === "source" ? postfx.source(m.i, px) : postfx.render(m.i, px);
          if (err) throw new Error(err);
          self.postMessage({ type: "done", id: m.id, i: m.i, tint, buf: px.buffer }, [px.buffer]);
        }
        break;
      }
    }
  } catch (err) {
    self.postMessage({ type: "error", id: m.id, error: String(err && err.message || err) });
  }
};
