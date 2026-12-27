"use strict";

const tabs = [...document.querySelectorAll('[role="tab"]')];
function selectTab(tab) {
  for (const item of tabs) {
    const active = item === tab;
    item.setAttribute("aria-selected", String(active));
    item.tabIndex = active ? 0 : -1;
    document.getElementById(item.getAttribute("aria-controls")).hidden = !active;
  }
}
tabs.forEach((tab, index) => {
  tab.addEventListener("click", () => selectTab(tab));
  tab.addEventListener("keydown", event => {
    let target;
    if (event.key === "ArrowRight") target = (index + 1) % tabs.length;
    else if (event.key === "ArrowLeft") target = (index + tabs.length - 1) % tabs.length;
    else if (event.key === "Home") target = 0;
    else if (event.key === "End") target = tabs.length - 1;
    else return;
    event.preventDefault();
    selectTab(tabs[target]);
    tabs[target].focus();
  });
});

const cardsForm = document.querySelector("#cards-form");
const cardsWords = document.querySelector("#cards-words");
const cardsFile = document.querySelector("#cards-file");
const cardsTextInput = document.querySelector("#cards-text-input");
const cardsCSVInput = document.querySelector("#cards-csv-input");
const cardsGenerate = document.querySelector("#cards-generate");
const cardsDownload = document.querySelector("#cards-download");
const cardsFeedback = document.querySelector("#cards-feedback");
const cardsPreview = document.querySelector("#cards-preview");
const cardsPreviewEmpty = document.querySelector("#cards-preview-empty");
let cardsRequest = null;
let cardsPDF = null;
let cardsURL = null;

function invalidateCards() {
  if (cardsRequest) {
    cardsRequest.abort();
    cardsRequest = null;
  }
  if (cardsURL) URL.revokeObjectURL(cardsURL);
  cardsURL = null;
  cardsPDF = null;
  cardsPreview.replaceChildren();
  cardsPreview.hidden = true;
  cardsPreviewEmpty.hidden = false;
  cardsDownload.hidden = true;
  cardsGenerate.disabled = false;
  cardsFeedback.textContent = "";
}

cardsForm.querySelectorAll("input, textarea").forEach(input => {
  input.addEventListener("input", invalidateCards);
  input.addEventListener("change", () => {
    const csv = document.querySelector('input[name="cards-source"]:checked').value === "csv";
    cardsTextInput.hidden = csv;
    cardsCSVInput.hidden = !csv;
    invalidateCards();
  });
});

cardsForm.addEventListener("submit", async event => {
  event.preventDefault();
  const csv = document.querySelector('input[name="cards-source"]:checked').value === "csv";
  let data;
  if (csv) {
    data = cardsFile.files[0];
    if (!data) {
      cardsFeedback.textContent = "Bitte eine CSV-Datei auswählen.";
      return;
    }
  } else {
    const lines = cardsWords.value.split(/\r\n|\r|\n/);
    data = new Blob([lines.map(line => `"${line.replaceAll('"', '""')}"`).join("\n")], {type: "text/csv"});
  }
  if (data.size > 1 << 20) {
    cardsFeedback.textContent = "Die Eingabe ist größer als 1 MB.";
    return;
  }
  const options = new URLSearchParams({
    columns: document.querySelector("#cards-columns").value,
    rows: document.querySelector("#cards-rows").value,
    font_size: document.querySelector("#cards-font-size").value,
    min_font_size: document.querySelector("#cards-min-font-size").value,
    margin: document.querySelector("#cards-margin").value,
    line_width: document.querySelector("#cards-line-width").value,
  });
  invalidateCards();
  const controller = new AbortController();
  cardsRequest = controller;
  cardsGenerate.disabled = true;
  cardsFeedback.textContent = "Deine Wortkarten werden erstellt …";
  try {
    const response = await fetch(`/api/cards/preview?${options}`, {
      method: "POST",
      headers: {"Content-Type": "text/csv"},
      body: data,
      signal: controller.signal,
    });
    if (!response.ok) throw new Error((await response.text()).trim() || "Die Wortkarten konnten nicht erstellt werden.");
    const pdf = await response.blob();
    if (cardsRequest !== controller) return;
    cardsPDF = pdf;
    cardsURL = URL.createObjectURL(pdf);
    cardsDownload.hidden = false;
    cardsFeedback.textContent = "Deine Wortkarten sind fertig. Die Vorschau wird geladen …";
    try {
      const canvas = await renderPreview(pdf);
      if (cardsRequest !== controller) return;
      cardsPreview.replaceChildren(canvas);
      cardsPreview.hidden = false;
      cardsPreviewEmpty.hidden = true;
      cardsFeedback.textContent = "Deine Wortkarten sind fertig.";
    } catch (error) {
      if (cardsRequest !== controller) return;
      console.error("Wortkarten-Vorschau darstellen:", error);
      cardsFeedback.textContent = "Die Vorschau konnte nicht angezeigt werden. Das PDF kann trotzdem gespeichert werden.";
    }
  } catch (error) {
    if (error.name !== "AbortError" && cardsRequest === controller) {
      cardsFeedback.textContent = error.message || "Die Wortkarten konnten nicht erstellt werden.";
    }
  } finally {
    if (cardsRequest === controller) {
      cardsRequest = null;
      cardsGenerate.disabled = false;
    }
  }
});

cardsDownload.addEventListener("click", async () => {
  if (!cardsPDF) return;
  const pdf = cardsPDF;
  cardsDownload.disabled = true;
  try {
    await savePDF(pdf, cardsURL, "wortwiese-wortkarten.pdf", cardsFeedback, () => cardsPDF === pdf);
  } finally {
    cardsDownload.disabled = false;
  }
});
