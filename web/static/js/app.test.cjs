"use strict";

const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");
const vm = require("node:vm");

function application() {
  const elements = new Map();
  const created = [];
  function element() {
    return {
      listeners: {},
      dataset: {},
      addEventListener(type, handler) { this.listeners[type] = handler; },
      replaceChildren() {},
      append() {},
      remove() { this.removed = true; },
      click() { this.clicked = true; },
    };
  }
  const document = {
    body: {append(node) { created.push(node); }},
    querySelector(selector) {
      if (!elements.has(selector)) elements.set(selector, element());
      return elements.get(selector);
    },
    querySelectorAll() { return []; },
    createElement() { return element(); },
    createDocumentFragment() { return element(); },
  };
  document.querySelector('input[name="mode"]:checked').value = "search";
  const context = vm.createContext({
    document,
    window: {},
    console: {error() {}},
    fetch: async () => ({status: 404, ok: true, json: async () => [], headers: new Headers()}),
    URL,
    URLSearchParams,
    Headers,
    AbortController,
  });
  const source = fs.readFileSync(path.join(__dirname, "app.js"), "utf8");
  vm.runInContext(source, context);
  return {context, elements, created};
}

for (const [mode, filename] of [
  ["search", "wortwiese-wortsuchblatt.pdf"],
  ["grid", "wortwiese-woertergitter.pdf"],
]) {
  test(`PDF download without a file picker: ${mode}`, async () => {
    const {context, elements, created} = application();
    elements.get('input[name="mode"]:checked').value = mode;
    vm.runInContext('pdfBlob = {}; pdfURL = "blob:current-pdf"', context);

    await elements.get("#download").listeners.click();

    assert.equal(created.length, 1);
    assert.equal(created[0].href, "blob:current-pdf");
    assert.equal(created[0].download, filename);
    assert.equal(created[0].clicked, true);
    assert.equal(created[0].removed, true);
  });
}

test("a failed PDF preview leaves the generated PDF available", async () => {
  const {context, elements} = application();
  await new Promise(resolve => setImmediate(resolve));
  context.fetch = async () => ({
    ok: true,
    headers: new Headers({"X-Wortwiese-Seed": "42"}),
    blob: async () => new Blob(["%PDF-1.7"], {type: "application/pdf"}),
  });
  vm.runInContext('selected.add("a"); renderPreview = async () => { throw new Error("render failed"); }', context);

  await elements.get("#generate").listeners.click();

  assert.equal(elements.get("#download").hidden, false);
  assert.match(elements.get("#feedback").textContent, /PDF kann trotzdem gespeichert werden/);
  vm.runInContext("invalidatePreview()", context);
});
