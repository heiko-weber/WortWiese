"use strict";

const search = document.querySelector("#search");
const wordList = document.querySelector("#word-list");
const listMessage = document.querySelector("#list-message");
const sourcePicker = document.querySelector("#source-picker");
const sourceSelect = document.querySelector("#source-select");
const sourceRefresh = document.querySelector("#source-refresh");
const sourceOpen = document.querySelector("#source-open");
const sourceMessage = document.querySelector("#source-message");
const count = document.querySelector("#selection-count");
const selectAll = document.querySelector("#select-all");
const clear = document.querySelector("#clear");
const editVocabulary = document.querySelector("#edit-vocabulary");
const lengthButtons = document.querySelectorAll("[data-word-length]");
const lengthMessage = document.querySelector("#length-message");
const generate = document.querySelector("#generate");
const download = document.querySelector("#download");
const preview = document.querySelector("#preview");
const previewEmpty = document.querySelector("#preview-empty");
const feedback = document.querySelector("#feedback");
const gridOptions = document.querySelector("#grid-options");
const spacingOptions = document.querySelector("#spacing-options");
const showWords = document.querySelector("#show-words");
const editorDialog = document.querySelector("#vocabulary-editor");
const editorForm = document.querySelector("#editor-form");
const editorFields = document.querySelector("#editor-fields");
const editorEntries = document.querySelector("#editor-entries");
const editorMessage = document.querySelector("#editor-message");
const editorAdd = document.querySelector("#editor-add");
const editorSave = document.querySelector("#editor-save");
const editorClose = document.querySelector("#editor-close");
const editorCancel = document.querySelector("#editor-cancel");

let entries = [];
const selected = new Set();
let pdfURL = null;
let pdfBlob = null;
const wordCollator = new Intl.Collator("de");
let request = null;
let seed = null;
let vocabularyRevision = "";
let editorRevision = "";
let draftEntries = [];
let editorDirty = false;
let editorSaving = false;
let activeSource = "";
let openedHandle = null;
let openedFile = null;

async function loadSources() {
  const response = await fetch("/api/vocabulary/sources");
  if (response.status === 404) return;
  if (!response.ok) throw new Error("Die Wortlisten konnten nicht geladen werden.");
  const sources = await response.json();
  if (sources.revision !== vocabularyRevision) throw new Error("Die Wortliste wurde geändert. Bitte die Seite neu laden.");
  const fragment = document.createDocumentFragment();
  if (sources.external_name) {
    const option = document.createElement("option");
    option.value = "__external__";
    option.textContent = `Datei: ${sources.external_name}`;
    fragment.append(option);
  }
  for (const name of sources.names) {
    const option = document.createElement("option");
    option.value = name;
    option.textContent = name;
    fragment.append(option);
  }
  sourceSelect.replaceChildren(fragment);
  activeSource = sources.active;
  sourceSelect.value = activeSource;
  sourcePicker.hidden = false;
}

sourceRefresh.addEventListener("click", async () => {
  sourceRefresh.disabled = true;
  try {
    await loadSources();
    sourceMessage.textContent = "Wortlisten aktualisiert.";
  } catch (error) {
    sourceMessage.textContent = error.message || "Die Wortlisten konnten nicht geladen werden.";
  } finally {
    sourceRefresh.disabled = false;
  }
});

sourceSelect.addEventListener("change", async () => {
  const name = sourceSelect.value;
  if (name === activeSource) return;
  sourceSelect.disabled = true;
  sourceRefresh.disabled = true;
  editVocabulary.disabled = true;
  sourceMessage.textContent = "Wortliste wird geladen …";
  try {
    const response = await fetch("/api/vocabulary/sources", {
      method: "PUT",
      headers: {"Content-Type": "application/json"},
      body: JSON.stringify({name, revision: vocabularyRevision}),
    });
    if (!response.ok) throw new Error((await response.text()).trim() || "Die Wortliste konnte nicht ausgewählt werden.");
    const snapshot = await response.json();
    entries = snapshot.entries;
    vocabularyRevision = snapshot.revision;
    activeSource = name;
    sourceSelect.querySelector('option[value="__external__"]')?.remove();
    openedHandle = null;
    openedFile = null;
    selected.clear();
    search.value = "";
    renderWords();
    updateSelection();
    sourceMessage.textContent = "Wortliste gewechselt. Bitte Wörter neu auswählen.";
  } catch (error) {
    sourceSelect.value = activeSource;
    sourceMessage.textContent = error.message || "Die Wortliste konnte nicht ausgewählt werden.";
  } finally {
    sourceSelect.disabled = false;
    sourceRefresh.disabled = false;
    editVocabulary.disabled = false;
  }
});

sourceOpen.addEventListener("click", async () => {
  if (typeof window.showOpenFilePicker !== "function") {
    sourceMessage.textContent = "Dieser Browser unterstützt den Dateidialog nicht. Bitte Chrome oder Edge verwenden.";
    return;
  }
  sourceOpen.disabled = true;
  sourceSelect.disabled = true;
  sourceRefresh.disabled = true;
  editVocabulary.disabled = true;
  try {
    const [handle] = await window.showOpenFilePicker({
      multiple: false,
      types: [{description: "Wortlisten", accept: {"text/csv": [".csv"], "application/json": [".json"]}}],
    });
    const file = await handle.getFile();
    if (file.size > 1 << 20) throw new Error("Die Wortliste ist größer als 1 MB.");
    const query = new URLSearchParams({name: file.name, revision: vocabularyRevision});
    const response = await fetch(`/api/vocabulary/open?${query}`, {method: "POST", body: file});
    if (!response.ok) throw new Error((await response.text()).trim() || "Die Wortliste konnte nicht geöffnet werden.");
    const snapshot = await response.json();
    openedHandle = handle;
    openedFile = file;
    entries = snapshot.entries;
    vocabularyRevision = snapshot.revision;
    selected.clear();
    search.value = "";
    renderWords();
    updateSelection();
    await loadSources();
    sourceMessage.textContent = `Datei ${file.name} geöffnet.`;
  } catch (error) {
    if (error.name !== "AbortError") sourceMessage.textContent = error.message || "Die Wortliste konnte nicht geöffnet werden.";
  } finally {
    sourceOpen.disabled = false;
    sourceSelect.disabled = false;
    sourceRefresh.disabled = false;
    editVocabulary.disabled = false;
  }
});

function letterCount(word) {
  return (word.normalize("NFC").match(/\p{L}/gu) || []).length;
}

function wordsOfLength(length) {
  return entries.filter(entry => entry.kind === "word" && letterCount(entry.word) === length);
}

function invalidatePreview(resetSeed = true) {
  if (request) {
    request.abort();
    request = null;
  }
  if (pdfURL) URL.revokeObjectURL(pdfURL);
  pdfURL = null;
  pdfBlob = null;
  if (resetSeed) seed = null;
  preview.replaceChildren();
  preview.hidden = true;
  previewEmpty.hidden = false;
  download.hidden = true;
  generate.textContent = "Vorschau erstellen";
  generate.disabled = selected.size === 0;
  feedback.textContent = "";
}

function updateSelection() {
  count.textContent = `${selected.size} ausgewählt`;
  clear.disabled = selected.size === 0;
  lengthButtons.forEach(button => {
    const matches = wordsOfLength(Number(button.dataset.wordLength));
    const selectedCount = matches.filter(entry => selected.has(entry.id)).length;
    button.setAttribute("aria-pressed", selectedCount === 0 ? "false" :
      selectedCount === matches.length ? "true" : "mixed");
  });
  lengthMessage.textContent = "";
  invalidatePreview();
}

function renderWords() {
  const query = search.value.trim().toLocaleLowerCase("de");
  const filtered = entries.filter(entry => entry.word.toLocaleLowerCase("de").includes(query))
    .sort((a, b) => letterCount(a.word) - letterCount(b.word) || wordCollator.compare(a.word, b.word));
  const fragment = document.createDocumentFragment();
  for (const entry of filtered) {
    const label = document.createElement("label");
    label.className = "word-option";
    const input = document.createElement("input");
    input.type = "checkbox";
    input.value = entry.id;
    input.checked = selected.has(entry.id);
    input.addEventListener("change", () => {
      if (input.checked) selected.add(entry.id);
      else selected.delete(entry.id);
      updateSelection();
    });
    const text = document.createElement("span");
    text.textContent = entry.word;
    label.append(input, text);
    fragment.append(label);
  }
  wordList.replaceChildren(fragment);
  listMessage.textContent = filtered.length === 0 ? "Keine passenden Wörter gefunden." : "";
}

search.addEventListener("input", renderWords);
selectAll.addEventListener("click", () => {
  for (const entry of entries) selected.add(entry.id);
  renderWords();
  updateSelection();
});
clear.addEventListener("click", () => {
  selected.clear();
  renderWords();
  updateSelection();
});

lengthButtons.forEach(button => {
  button.addEventListener("click", () => {
    const length = Number(button.dataset.wordLength);
    const matches = wordsOfLength(length);
    if (matches.length === 0) {
      lengthMessage.textContent = `Keine Wörter mit ${length} Buchstaben gefunden.`;
      return;
    }
    const remove = matches.every(entry => selected.has(entry.id));
    const before = selected.size;
    for (const entry of matches) {
      if (remove) selected.delete(entry.id);
      else selected.add(entry.id);
    }
    const changed = Math.abs(selected.size - before);
    renderWords();
    updateSelection();
    lengthMessage.textContent = `${changed} ${changed === 1 ? "Wort" : "Wörter"} ${remove ? "entfernt" : "hinzugefügt"}.`;
  });
});

document.querySelectorAll('input[name="letter-case"], input[name="word-case"], input[name="letter-spacing"], input[name="mode"], input[name="grid-size"], #show-words').forEach(input => {
  input.addEventListener("change", () => {
    const grid = document.querySelector('input[name="mode"]:checked').value === "grid";
    gridOptions.hidden = !grid;
    spacingOptions.hidden = grid;
    invalidatePreview(false);
  });
});

async function renderPreview(pdf) {
  const pdfjs = await import("/static/js/vendor/pdf.min.mjs");
  pdfjs.GlobalWorkerOptions.workerSrc = "/static/js/vendor/pdf.worker.min.mjs";
  const task = pdfjs.getDocument({data: await pdf.arrayBuffer(), isEvalSupported: false});
  try {
    const pdfDocument = await task.promise;
    const page = await pdfDocument.getPage(1);
    const viewport = page.getViewport({scale: 1.5});
    const canvas = document.createElement("canvas");
    canvas.width = Math.ceil(viewport.width);
    canvas.height = Math.ceil(viewport.height);
    const context = canvas.getContext("2d");
    if (!context) throw new Error("Die PDF-Vorschau wird von diesem Browser nicht unterstützt.");
    await page.render({canvasContext: context, viewport}).promise;
    return canvas;
  } finally {
    await task.destroy();
  }
}

generate.addEventListener("click", async () => {
  if (selected.size === 0) {
    feedback.textContent = "Bitte mindestens ein Wort auswählen.";
    return;
  }
  const reshuffle = pdfURL !== null;
  const letterCase = document.querySelector('input[name="letter-case"]:checked').value;
  const wordCase = document.querySelector('input[name="word-case"]:checked').value;
  const letterSpacing = document.querySelector('input[name="letter-spacing"]:checked').value;
  const mode = document.querySelector('input[name="mode"]:checked').value;
  const gridSize = document.querySelector('input[name="grid-size"]:checked').value;
  const options = {ids: [...selected], letter_case: letterCase, word_case: wordCase,
    letter_spacing: letterSpacing, mode, grid_size: gridSize, show_words: showWords.checked,
    revision: vocabularyRevision};
  invalidatePreview(false);
  const controller = new AbortController();
  request = controller;
  generate.disabled = true;
  feedback.textContent = "Dein Arbeitsblatt wird erstellt …";
  try {
    const response = await fetch("/api/preview", {
      method: "POST",
      headers: {"Content-Type": "application/json"},
      body: JSON.stringify(seed === null ? options : {...options, seed, reshuffle}),
      signal: controller.signal,
    });
    if (!response.ok) throw new Error((await response.text()).trim() || "Die Vorschau konnte nicht erstellt werden.");
    const pdf = await response.blob();
    if (request !== controller) return;
    const newSeed = response.headers.get("X-Wortwiese-Seed");
    if (newSeed === null) throw new Error("Die Übung konnte nicht gespeichert werden.");
    seed = newSeed;
    pdfBlob = pdf;
    pdfURL = URL.createObjectURL(pdf);
    download.hidden = false;
    generate.textContent = "Neu mischen";
    feedback.textContent = "Dein Arbeitsblatt ist fertig. Die Vorschau wird geladen …";
    try {
      const canvas = await renderPreview(pdf);
      if (request !== controller) return;
      preview.replaceChildren(canvas);
      preview.hidden = false;
      previewEmpty.hidden = true;
      feedback.textContent = "Dein Arbeitsblatt ist fertig.";
    } catch (error) {
      if (request !== controller) return;
      console.error("PDF-Vorschau darstellen:", error);
      feedback.textContent = "Die Vorschau konnte nicht angezeigt werden. Das PDF kann trotzdem gespeichert werden.";
    }
  } catch (error) {
    if (error.name !== "AbortError" && request === controller) {
      feedback.textContent = error.message || "Die Vorschau konnte nicht erstellt werden.";
    }
  } finally {
    if (request === controller) {
      request = null;
      generate.disabled = selected.size === 0;
    }
  }
});

async function savePDF(pdf, url, filename, message, isCurrent) {
  if (typeof window.showSaveFilePicker !== "function") {
    const link = document.createElement("a");
    link.href = url;
    link.download = filename;
    link.hidden = true;
    document.body.append(link);
    link.click();
    link.remove();
    message.textContent = "Der Browser übernimmt den PDF-Download.";
    return;
  }
  try {
    const handle = await window.showSaveFilePicker({
      suggestedName: filename,
      types: [{description: "PDF-Dokument", accept: {"application/pdf": [".pdf"]}}],
      excludeAcceptAllOption: true,
    });
    if (!isCurrent()) throw new Error("Die Vorschau wurde geändert. Bitte das aktuelle PDF speichern.");
    const writable = await handle.createWritable();
    try {
      await writable.write(pdf);
      await writable.close();
    } catch (error) {
      try {
        await writable.abort();
      } catch (abortError) {
        throw new Error(`${error.message} Abbruch des Schreibvorgangs fehlgeschlagen: ${abortError.message}`);
      }
      throw error;
    }
    message.textContent = `PDF in ${handle.name} gespeichert.`;
  } catch (error) {
    message.textContent = error.name === "AbortError"
      ? "Speichern abgebrochen."
      : error.message || "Das PDF konnte nicht gespeichert werden.";
  }
}

download.addEventListener("click", async () => {
  if (!pdfBlob) return;
  const filename = document.querySelector('input[name="mode"]:checked').value === "grid"
    ? "wortwiese-woertergitter.pdf" : "wortwiese-wortsuchblatt.pdf";
  const pdf = pdfBlob;
  download.disabled = true;
  try {
    await savePDF(pdf, pdfURL, filename, feedback, () => pdfBlob === pdf);
  } finally {
    download.disabled = false;
  }
});

function markEditorDirty() {
  editorDirty = true;
  editorSave.disabled = false;
  editorMessage.textContent = "";
}

function renderEditorEntries() {
  const fragment = document.createDocumentFragment();
  draftEntries.forEach((entry, index) => {
    const row = document.createElement("div");
    row.className = "editor-row";
    const word = document.createElement("input");
    word.type = "text";
    word.value = entry.word;
    word.required = true;
    word.placeholder = "Wort oder Ausdruck";
    word.setAttribute("aria-label", `Wort oder Ausdruck ${index + 1}`);
    const kind = document.createElement("select");
    kind.setAttribute("aria-label", `Art von Eintrag ${index + 1}`);
    for (const [value, label] of [["word", "Wort"], ["phrase", "Ausdruck"]]) {
      const option = document.createElement("option");
      option.value = value;
      option.textContent = label;
      kind.append(option);
    }
    kind.value = entry.kind;
    const remove = document.createElement("button");
    remove.type = "button";
    remove.className = "text-button editor-remove";
    remove.textContent = "Entfernen";
    remove.setAttribute("aria-label", `Eintrag ${index + 1} entfernen`);
    word.addEventListener("input", () => { entry.word = word.value; markEditorDirty(); });
    kind.addEventListener("change", () => { entry.kind = kind.value; markEditorDirty(); });
    remove.addEventListener("click", () => {
      draftEntries.splice(draftEntries.indexOf(entry), 1);
      renderEditorEntries();
      markEditorDirty();
    });
    row.append(word, kind, remove);
    fragment.append(row);
  });
  editorEntries.replaceChildren(fragment);
}

function closeEditor() {
  if (editorSaving) return;
  if (editorDirty && !window.confirm("Ungespeicherte Änderungen verwerfen?")) return;
  editorDialog.close();
}

editVocabulary.addEventListener("click", async () => {
  editVocabulary.disabled = true;
  try {
    const response = await fetch("/api/vocabulary/editor");
    if (!response.ok) throw new Error((await response.text()).trim() || "Der Editor konnte nicht geöffnet werden.");
    const snapshot = await response.json();
    if (snapshot.revision !== vocabularyRevision) throw new Error("Die Wortliste wurde geändert. Bitte die Seite neu laden.");
    draftEntries = snapshot.entries.map(entry => ({...entry}));
    editorRevision = snapshot.revision;
    editorSave.dataset.suggestedName = snapshot.copy_name;
    editorDirty = false;
    editorSave.disabled = true;
    editorMessage.textContent = "";
    renderEditorEntries();
    editorDialog.showModal();
  } catch (error) {
    feedback.textContent = error.message || "Der Editor konnte nicht geöffnet werden.";
  } finally {
    editVocabulary.disabled = false;
  }
});

editorAdd.addEventListener("click", () => {
  draftEntries.push({id: "", word: "", kind: "word"});
  renderEditorEntries();
  markEditorDirty();
  editorEntries.lastElementChild.querySelector("input").focus();
});
editorClose.addEventListener("click", closeEditor);
editorCancel.addEventListener("click", closeEditor);
editorDialog.addEventListener("cancel", event => { event.preventDefault(); closeEditor(); });

editorForm.addEventListener("submit", async event => {
  event.preventDefault();
  if (!editorDirty || editorSaving) return;
  if (draftEntries.length === 0 || draftEntries.some(entry => entry.word.trim() === "")) {
    editorMessage.textContent = "Bitte mindestens einen Eintrag und keine leeren Wörter eingeben.";
    return;
  }
  if (new Set(draftEntries.map(entry => entry.word)).size !== draftEntries.length) {
    editorMessage.textContent = "Jedes Wort darf nur einmal in der Liste stehen.";
    return;
  }
  editorSaving = true;
  editorFields.disabled = true;
  editorClose.disabled = true;
  editorCancel.disabled = true;
  editorSave.disabled = true;
  editorMessage.textContent = "Speicherort auswählen …";
  let fileSaved = false;
  try {
    if (typeof window.showSaveFilePicker !== "function") {
      throw new Error("Dieser Browser unterstützt den Speicherdialog nicht. Bitte Chrome oder Edge verwenden.");
    }
    const handle = await window.showSaveFilePicker({
      suggestedName: editorSave.dataset.suggestedName,
      types: [{description: "CSV-Wortliste", accept: {"text/csv": [".csv"]}}],
      excludeAcceptAllOption: true,
    });
    if (openedHandle && openedFile && await handle.isSameEntry(openedHandle)) {
      const currentFile = await handle.getFile();
      const currentBytes = new Uint8Array(await currentFile.arrayBuffer());
      const openedBytes = new Uint8Array(await openedFile.arrayBuffer());
      if (currentBytes.length !== openedBytes.length || currentBytes.some((value, index) => value !== openedBytes[index])) {
        throw new Error("Die Datei wurde außerhalb von WortWiese geändert. Bitte erneut öffnen oder unter einem anderen Namen speichern.");
      }
    }
    const response = await fetch("/api/vocabulary/prepare", {
      method: "POST",
      headers: {"Content-Type": "application/json"},
      body: JSON.stringify({revision: editorRevision, entries: draftEntries}),
    });
    if (!response.ok) throw new Error((await response.text()).trim() || "Die Wortliste konnte nicht gespeichert werden.");
    const csv = await response.blob();
    const writable = await handle.createWritable();
    try {
      await writable.write(csv);
      await writable.close();
    } catch (error) {
      try {
        await writable.abort();
      } catch (abortError) {
        throw new Error(`${error.message} Abbruch des Schreibvorgangs fehlgeschlagen: ${abortError.message}`);
      }
      throw error;
    }
    fileSaved = true;
    const savedFile = await handle.getFile();
    const query = new URLSearchParams({name: savedFile.name, revision: editorRevision});
    const activate = await fetch(`/api/vocabulary/open?${query}`, {method: "POST", body: savedFile});
    if (!activate.ok) throw new Error((await activate.text()).trim() || "Die gespeicherte Datei konnte nicht aktiviert werden.");
    const snapshot = await activate.json();
    openedHandle = handle;
    openedFile = savedFile;
    entries = snapshot.entries;
    vocabularyRevision = snapshot.revision;
    const validIDs = new Set(entries.map(entry => entry.id));
    for (const id of selected) if (!validIDs.has(id)) selected.delete(id);
    renderWords();
    updateSelection();
    editorDirty = false;
    editorDialog.close();
    feedback.textContent = `Wortliste in ${savedFile.name} gespeichert.`;
    try {
      await loadSources();
      sourceMessage.textContent = `Datei ${savedFile.name} geöffnet.`;
    } catch (error) {
      feedback.textContent += ` Die Listenauswahl konnte nicht aktualisiert werden: ${error.message}`;
    }
  } catch (error) {
    if (error.name === "AbortError" && !fileSaved) {
      editorMessage.textContent = "Speichern abgebrochen. Die Änderungen bleiben im Editor erhalten.";
    } else {
      editorMessage.textContent = fileSaved
        ? `Die Datei wurde gespeichert, aber nicht aktiviert: ${error.message}. Bitte die Datei erneut öffnen.`
        : error.message || "Die Wortliste konnte nicht gespeichert werden.";
    }
  } finally {
    editorSaving = false;
    editorFields.disabled = false;
    editorClose.disabled = false;
    editorCancel.disabled = false;
    editorSave.disabled = !editorDirty;
  }
});

async function loadWords() {
  try {
    const response = await fetch("/api/vocabulary/editor");
    if (response.status === 404) {
      const readOnly = await fetch("/api/vocabulary");
      if (!readOnly.ok) throw new Error("Die Wortliste konnte nicht geladen werden.");
      entries = await readOnly.json();
      vocabularyRevision = readOnly.headers.get("X-Wortwiese-Vocabulary-Revision") || "";
    } else {
      if (!response.ok) throw new Error("Die Wortliste konnte nicht geladen werden.");
      const snapshot = await response.json();
      entries = snapshot.entries;
      vocabularyRevision = snapshot.revision;
      editVocabulary.disabled = false;
    }
    if (!Array.isArray(entries)) throw new Error("Die Wortliste hat ein ungültiges Format.");
    selectAll.disabled = entries.length === 0;
    lengthButtons.forEach(button => { button.disabled = entries.length === 0; });
    renderWords();
    try {
      await loadSources();
    } catch (error) {
      sourcePicker.hidden = false;
      sourceMessage.textContent = error.message || "Die Wortlisten konnten nicht geladen werden.";
    }
  } catch (error) {
    listMessage.textContent = error.message || "Die Wortliste konnte nicht geladen werden.";
  }
}

loadWords();
