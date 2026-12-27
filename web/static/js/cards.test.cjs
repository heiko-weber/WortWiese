"use strict";

const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");
const vm = require("node:vm");

function application() {
  const elements = new Map();
  function element() {
    return {
      listeners: {},
      value: "",
      files: [],
      addEventListener(type, handler) { this.listeners[type] = handler; },
      querySelectorAll() { return []; },
      replaceChildren(...children) { this.children = children; },
    };
  }
  const document = {
    querySelector(selector) {
      if (!elements.has(selector)) elements.set(selector, element());
      return elements.get(selector);
    },
    querySelectorAll() { return []; },
  };
  const defaults = {
    'input[name="cards-source"]:checked': "text",
    "#cards-columns": "4", "#cards-rows": "7", "#cards-font-size": "14",
    "#cards-min-font-size": "8", "#cards-margin": "5", "#cards-line-width": "0.4",
  };
  for (const [selector, value] of Object.entries(defaults)) document.querySelector(selector).value = value;
  const calls = [];
  const pdf = new Blob(["%PDF-1.7"], {type: "application/pdf"});
  const context = vm.createContext({
    document, URL, URLSearchParams, Blob, AbortController,
    console: {error() {}},
    fetch: async (url, options) => {
      calls.push({url, options});
      return {ok: true, blob: async () => pdf};
    },
    renderPreview: async () => ({rendered: true}),
    savePDF: async (...args) => { calls.push({saved: args}); },
  });
  vm.runInContext(fs.readFileSync(path.join(__dirname, "cards.js"), "utf8"), context);
  return {context, elements, calls, pdf};
}

test("card text and PDF preview use the independent input", async () => {
  const {context, elements, calls, pdf} = application();
  elements.get("#cards-words").value = 'Äpfel\nHund, Katze\n"Baum"';
  await elements.get("#cards-form").listeners.submit({preventDefault() {}});

  assert.match(calls[0].url, /^\/api\/cards\/preview\?/);
  assert.equal(await calls[0].options.body.text(), '"Äpfel"\n"Hund, Katze"\n"""Baum"""');
  assert.equal(elements.get("#cards-preview").hidden, false);
  assert.equal(elements.get("#cards-download").hidden, false);
  await elements.get("#cards-download").listeners.click();
  assert.equal(calls[1].saved[0], pdf);
  assert.equal(calls[1].saved[2], "wortwiese-wortkarten.pdf");
  vm.runInContext("invalidateCards()", context);
});

test("CSV selection sends the original file without rewriting it", async () => {
  const {context, elements, calls} = application();
  const file = new Blob(['"Haus, Baum",zusatz\n'], {type: "text/csv"});
  elements.get('input[name="cards-source"]:checked').value = "csv";
  elements.get("#cards-file").files = [file];
  await elements.get("#cards-form").listeners.submit({preventDefault() {}});
  assert.equal(calls[0].options.body, file);
  vm.runInContext("invalidateCards()", context);
});

test("changing input during rendering cannot restore an obsolete preview", async () => {
  const {context, elements} = application();
  let finish;
  context.renderPreview = () => new Promise(resolve => { finish = resolve; });
  elements.get("#cards-words").value = "Haus";
  const submitted = elements.get("#cards-form").listeners.submit({preventDefault() {}});
  await new Promise(resolve => setImmediate(resolve));
  assert.equal(typeof finish, "function");
  vm.runInContext("invalidateCards()", context);
  finish({rendered: true});
  await submitted;
  assert.equal(elements.get("#cards-preview").hidden, true);
  assert.equal(elements.get("#cards-download").hidden, true);
});
