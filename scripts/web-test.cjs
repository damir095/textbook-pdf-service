const test = require("node:test");
const assert = require("node:assert/strict");
const vm = require("node:vm");
const fs = require("node:fs");
const path = require("node:path");

const script = fs.readFileSync(path.join(__dirname, "../web/app.js"), "utf8");

test("PDF result compares both versions and exports all pages in order", async () => {
  const elements = new Map();
  let download;
  let blob;
  const pages = Array.from({length: 9}, (_, i) => ({
    number: i + 1, source: i ? "ocr" : "layer", cleaned: true,
    rawText: "Raw page " + (i + 1),
    cleanText: i === 0 ? "Clean,\nfirst" : "Clean page " + (i + 1),
  }));
  function el(id) {
    if (!elements.has(id)) elements.set(id, {setAttribute() {}});
    return elements.get(id);
  }
  const context = vm.createContext({
    Blob, location: {hash: ""}, clearTimeout() {}, setTimeout() {},
    document: {
      getElementById: el,
      createElement: () => ({click() { download = this.download; }}),
    },
    URL: {
      createObjectURL(data) { if (data instanceof Blob) blob = data; return "blob:test"; },
      revokeObjectURL() {},
    },
    fetch: async route => ({
      ok: true,
      blob: async () => new Blob(["%PDF-1.7"], {type: "application/pdf"}),
      json: async () => {
        const match = route.match(/text\?first=(\d+)&last=(\d+)/);
        return match ? {pages: pages.slice(Number(match[1]) - 1, Number(match[2]))}
          : {status: "done", pagesTotal: 9, pagesReady: 9};
      },
    }),
  });
  vm.runInContext(script, context);
  await vm.runInContext("openBook('id', {})", context);
  assert.equal(el("viewer").hidden, false);
  assert.equal(el("upload-panel").hidden, true);
  assert.equal(el("text").textContent, "Clean, first");
  assert.match(el("source").textContent, /source layer|\u0441\u043b\u043e\u0439/iu);
  el("raw").onclick();
  assert.equal(el("text").textContent, "Raw page 1");
  el("number").value = 2;
  el("number").onchange();
  await new Promise(resolve => setImmediate(resolve));
  assert.equal(el("text").textContent, "Raw page 2");
  assert.match(el("source").textContent, /OCR/);
  assert.equal(el("export").disabled, false);
  await el("export").onclick();
  assert.equal(download, "textbook-id.txt");
  assert.equal(await blob.text(), pages.map(p => p.cleanText).join("\n\n\f\n\n"));
  assert.equal(el("export-pdf").disabled, false);
  await el("export-pdf").onclick();
  assert.equal(download, "textbook-id-searchable.pdf");
  assert.equal(blob.type, "application/pdf");
  el("upload-tab").onclick();
  assert.equal(el("viewer").hidden, true);
});

