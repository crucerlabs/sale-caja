import { commonProducts } from "./common.js";
import { attempt, call, toCents } from "./ui/sale.js";

const find = (selector) => document.querySelector(selector);
const panel = find("#starter");
const uploadForm = find("#upload");
/** Each common product on screen, with its checkbox and price. */
let rows = [];
let whenSaved = async () => {};
// A file this big is thousands of rows: more than a list takes at once.
const maxFileBytes = 200_000;

function element(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

function commonRow(item, owned) {
  const entry = element("li", "common-row");
  const pick = Object.assign(element("input"), { type: "checkbox", disabled: owned });
  const label = element("label", "check");
  label.append(pick, item.name);
  entry.append(label);
  if (owned) {
    entry.append(element("span", "muted", "Ya lo tienes"));
    return entry;
  }
  const weighed = item.kind === "weight";
  const price = Object.assign(element("input"), {
    type: "number",
    inputMode: "decimal",
    min: "0.01",
    step: "0.01",
    placeholder: "0.00",
  });
  price.setAttribute("aria-label", `Precio de ${item.name}${weighed ? " por kilo" : ""}`);
  // Typing a price is choosing the product; ticking it asks for its price.
  price.addEventListener("input", () => {
    pick.checked = price.value !== "";
    updateCount();
  });
  pick.addEventListener("change", () => {
    if (pick.checked) price.focus();
    updateCount();
  });
  const priced = element("span", "common-price");
  priced.append(price, element("span", "muted", weighed ? "/kg" : "c/u"));
  entry.append(priced);
  rows.push({ item, pick, price });
  return entry;
}

function groups(owned) {
  rows = [];
  return commonProducts.map(({ group, items }) => {
    const section = element("section", "common-group");
    const list = element("ul", "common-list");
    list.setAttribute("aria-label", group);
    list.append(...items.map((item) => commonRow(item, owned.has(item.name.toLowerCase()))));
    section.append(element("h3", "section-title", group), list);
    return section;
  });
}

function updateCount() {
  const chosen = rows.filter((row) => row.pick.checked).length;
  find("#common-save").textContent =
    chosen === 0 ? "Guardar" : `Guardar ${chosen} ${chosen === 1 ? "producto" : "productos"}`;
}

/** Opens the panel; owned are the products the store has, which are not offered again. */
export function openStarter(owned, onSaved) {
  whenSaved = onSaved;
  find("#common-list").replaceChildren(...groups(new Set(owned.map((p) => p.name.toLowerCase()))));
  uploadForm.reset();
  updateCount();
  find("#imported").hidden = true;
  panel.hidden = false;
  panel.scrollIntoView({ block: "start" });
}

export const closeStarter = () => {
  panel.hidden = true;
};

async function finish({ added, skipped }) {
  closeStarter();
  let message = `Agregamos ${added} ${added === 1 ? "producto" : "productos"}.`;
  if (skipped.length > 0) message += ` Ya tenías ${skipped.join(", ")}.`;
  find("#imported").textContent = message;
  find("#imported").hidden = false;
  await whenSaved();
}

async function saveCommon() {
  const chosen = rows.filter((row) => row.pick.checked);
  if (chosen.length === 0) throw new Error("Palomea los productos que vendes.");
  const missing = chosen.find((row) => !(Number(row.price.value) > 0));
  if (missing) {
    missing.price.focus();
    throw new Error(`Ponle precio a ${missing.item.name}.`);
  }
  const products = chosen.map(({ item, price }) => ({
    name: item.name,
    kind: item.kind,
    price_cents: toCents(price.value),
  }));
  await finish(await call("POST", "settings/products/batch", { products }));
}

/** Excel on Windows still saves CSV in its old encoding: read it as that when it is not UTF-8. */
async function readText(file) {
  const bytes = await file.arrayBuffer();
  try {
    return new TextDecoder("utf-8", { fatal: true }).decode(bytes);
  } catch {
    return new TextDecoder("windows-1252").decode(bytes);
  }
}

async function upload() {
  const [file] = uploadForm.elements.file.files;
  if (!file) throw new Error("Elige el archivo de tu lista.");
  if (file.size > maxFileBytes)
    throw new Error("El archivo es muy grande: sube hasta 500 productos a la vez.");
  await finish(await call("POST", "settings/products/import", { csv: await readText(file) }));
}

/** #problem sits at the top of the page: bring it into view when the panel below fails. */
async function attemptHere(action) {
  await attempt(action);
  if (!find("#problem").hidden) find("#problem").scrollIntoView({ block: "nearest" });
}

find("#common").addEventListener("submit", (event) => {
  event.preventDefault();
  attemptHere(saveCommon);
});
uploadForm.addEventListener("submit", (event) => {
  event.preventDefault();
  attemptHere(upload);
});
find("#starter-close").addEventListener("click", closeStarter);
