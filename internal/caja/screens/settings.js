import { closeStarter, openStarter } from "./starter.js";
import { attempt, call, pesos, ready, toCents } from "./ui/sale.js";

const find = (selector) => document.querySelector(selector);
const form = find("#product");
const { name, kind, price, cost, favorite, low, barcode } = form.elements;
const stockForm = find("#stock");
/** The product being edited, or null when adding a new one. */
let editing = null;
/** The product and what is being done to its stock: "receive" or "count". */
let stocking = null;
/** The catalog as last loaded. */
let catalog = [];

// Stock lives in pieces or grams; the owner writes kilos for what is sold by weight.
const byWeight = (product) => product.kind === "weight";
const toStock = (value, weighed) => Math.round(Number(value) * (weighed ? 1000 : 1));
const fromStock = (amount, weighed) => (weighed ? amount / 1000 : amount);
const stockText = (amount, weighed) =>
  weighed ? `${fromStock(amount, true).toLocaleString("es-MX")} kg` : `${amount}`;

function startEditing(product) {
  editing = product;
  name.value = product?.name ?? "";
  price.value = product ? (product.price_cents / 100).toFixed(2) : "";
  cost.value = product?.cost_cents == null ? "" : (product.cost_cents / 100).toFixed(2);
  favorite.checked = product?.favorite ?? false;
  kind.value = product?.kind ?? "unit";
  barcode.value = product?.barcode ?? "";
  low.value =
    product?.low_stock_at == null ? "" : fromStock(product.low_stock_at, byWeight(product));
  updatePriceLabel();
  find("#form-title").textContent = product ? "Cambiar producto" : "Nuevo producto";
  find("#saved").hidden = true;
  find("#imported").hidden = true;
  closeStarter();
  find("#new").hidden = true;
  form.hidden = false;
  form.scrollIntoView({ block: "start" });
  name.focus();
}

function closeForm() {
  editing = null;
  form.hidden = true;
  find("#new").hidden = false;
}

function updatePriceLabel() {
  const weighed = kind.value === "weight";
  find("#price-label").textContent = weighed
    ? "Precio por kilo, en pesos"
    : "Precio por pieza, en pesos";
  find("#cost-label").textContent = `Te cuesta ${weighed ? "el kilo" : "por pieza"}, en pesos`;
  find("#low-label").textContent = `Avísame cuando queden (${weighed ? "kg" : "piezas"})`;
  low.step = weighed ? "0.001" : "1";
  low.max = weighed ? "1000000" : "1000000000";
  find("#kind-warning").hidden = editing?.stock == null || editing.kind === kind.value;
}

function startStocking(product, action) {
  stocking = { product, action };
  const weighed = byWeight(product);
  const unit = weighed ? "kg" : "piezas";
  find("#stock-label").textContent =
    action === "receive" ? `¿Cuánto llegó? (${unit})` : `¿Cuánto hay? (${unit})`;
  const { amount } = stockForm.elements;
  amount.min = action === "receive" ? (weighed ? "0.001" : "1") : "0";
  amount.step = weighed ? "0.001" : "1";
  amount.inputMode = weighed ? "decimal" : "numeric";
  amount.max = weighed ? "1000000" : "1000000000";
  // A negative count is what needs counting again: start from an empty field.
  amount.value =
    action === "count" && product.stock != null && product.stock >= 0
      ? fromStock(product.stock, weighed)
      : "";
  find("#stop-counting").hidden = action !== "count" || product.stock == null;
  find("#saved").hidden = true;
  placeStockForm();
  stockForm.hidden = false;
  stockForm.scrollIntoView({ block: "nearest" });
  amount.focus();
}

/** The stock form opens right under its product's row, so the owner keeps their place in the list. */
function placeStockForm() {
  const row = stocking && find(`#catalog [data-id="${stocking.product.id}"]`);
  if (row) row.append(stockForm);
  else stopStocking();
}

function stopStocking() {
  stocking = null;
  stockForm.hidden = true;
  document.body.append(stockForm);
}

/** The badge on each row: what is left, running low, or "Revisar" when more was sold than counted. */
function stockBadge(product) {
  const weighed = byWeight(product);
  if (product.stock == null) return ["Sin contar", "quiet"];
  if (product.stock < 0) return ["Revisar", "bad"];
  const left = `Quedan ${stockText(product.stock, weighed)}`;
  return product.low ? [left, "low"] : [left, "good"];
}

function stockNote(product) {
  if (product.stock == null || product.stock >= 0) return "";
  return `Se vendieron ${stockText(-product.stock, byWeight(product))} más de lo contado. Cuéntalo otra vez.`;
}

const priceText = (product) =>
  `${pesos(product.price_cents)} ${byWeight(product) ? "el kilo" : "por pieza"}`;

/** What each piece or kilo leaves, when the owner said what it costs. */
function marginText(product) {
  if (product.cost_cents == null) return "";
  const margin = product.price_cents - product.cost_cents;
  const result = margin >= 0 ? `ganas ${pesos(margin)}` : `pierdes ${pesos(-margin)}`;
  return `Te cuesta ${pesos(product.cost_cents)} · ${result}`;
}

function element(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

function button(text, label, onClick) {
  const element = document.createElement("button");
  element.type = "button";
  element.textContent = text;
  element.setAttribute("aria-label", label);
  element.addEventListener("click", onClick);
  return element;
}

/** #problem sits above the list: bring it into view when an action down the list fails. */
async function attemptInList(action) {
  await attempt(action);
  if (!find("#problem").hidden) find("#problem").scrollIntoView({ block: "nearest" });
}

function catalogRow(product) {
  const item = element("li", "card product-row");
  item.dataset.id = product.id;
  const [badgeText, badgeKind] = stockBadge(product);
  const head = element("div", "row-head");
  const title = element("span", "row-name", product.name);
  if (product.favorite) title.prepend(element("span", "star", "★ "));
  head.append(title, element("span", `badge ${badgeKind}`, badgeText));
  const actions = element("div", "row-actions");
  actions.append(
    button("Recibí", `Recibí ${product.name}`, () => startStocking(product, "receive")),
    button("Contar", `Contar ${product.name}`, () => startStocking(product, "count")),
    button("Cambiar", `Cambiar ${product.name}`, () => startEditing(product)),
    removeButton(product),
  );
  item.append(head, element("p", "row-price muted", priceText(product)));
  const margin = marginText(product);
  if (margin) item.append(element("p", "row-margin muted", margin));
  const note = stockNote(product);
  if (note) item.append(element("p", "row-note", note));
  item.append(actions);
  return item;
}

function lowRow(product) {
  const item = document.createElement("li");
  const left =
    product.stock < 0 ? "Revisar" : `Quedan ${stockText(product.stock, byWeight(product))}`;
  const text = element("span", "", product.name);
  text.append(element("span", "muted", ` · ${left}`));
  const receive = button("Recibí", `Recibí ${product.name} (por acabarse)`, () => {
    startStocking(product, "receive");
  });
  item.append(text, receive);
  return item;
}

function renderCatalog(products) {
  find("#empty").hidden = products.length > 0;
  const counted = products.filter((p) => p.stock != null).length;
  find("#summary").textContent =
    products.length === 0
      ? ""
      : `${products.length} ${products.length === 1 ? "producto" : "productos"}, ${counted} con existencias`;
  find("#catalog").replaceChildren(...products.map(catalogRow));
  const running = products.filter((product) => product.low);
  find("#low-section").hidden = running.length === 0;
  find("#low-list").replaceChildren(...running.map(lowRow));
  if (stocking) {
    stocking.product = products.find((p) => p.id === stocking.product.id) ?? stocking.product;
    placeStockForm();
  }
}

/** Removing takes two taps: a slip of the thumb next to "Cambiar" would lose the product. */
function removeButton(product) {
  const label = `Quitar ${product.name}`;
  let timer;
  const element = button("Quitar", label, () => {
    if (!timer) {
      element.textContent = "¿Seguro?";
      element.setAttribute("aria-label", `¿Seguro? Toca otra vez para quitar ${product.name}`);
      timer = setTimeout(() => {
        timer = undefined;
        element.textContent = "Quitar";
        element.setAttribute("aria-label", label);
      }, 4_000);
      return;
    }
    clearTimeout(timer);
    attemptInList(() => removeProduct(product));
  });
  return element;
}

async function load() {
  find("#retry").hidden = false;
  const { products } = await call("GET", "settings/products");
  catalog = products;
  renderCatalog(products);
  if (form.hidden) find("#new").hidden = false;
  find("#many").hidden = false;
  find("#retry").hidden = true;
}

async function save() {
  find("#saved").hidden = true;
  const product = {
    name: name.value,
    price_cents: toCents(price.value),
    cost_cents: cost.value === "" ? null : toCents(cost.value),
    favorite: favorite.checked,
    kind: kind.value,
    barcode: barcode.value.trim(),
    low_stock_at: low.value === "" ? null : toStock(low.value, kind.value === "weight"),
  };
  if (editing) await call("PUT", `settings/products/${editing.id}`, product);
  else await call("POST", "settings/products", product);
  // An open stock form for this product would convert with its old unit.
  if (editing && stocking?.product.id === editing.id) stopStocking();
  closeForm();
  find("#saved").hidden = false;
  await load();
}

async function saveStock(count) {
  const { product, action } = stocking;
  const amount =
    count === undefined ? toStock(stockForm.elements.amount.value, byWeight(product)) : count;
  find("#saved").hidden = true;
  if (action === "receive")
    await call("POST", `settings/products/${product.id}/stock`, { received: amount });
  else await call("PUT", `settings/products/${product.id}/stock`, { count: amount });
  stopStocking();
  find("#saved").hidden = false;
  await load();
}

async function removeProduct(product) {
  find("#saved").hidden = true;
  await call("DELETE", `settings/products/${product.id}`);
  if (editing?.id === product.id) closeForm();
  if (stocking?.product.id === product.id) stopStocking();
  await load();
}

form.addEventListener("submit", (event) => {
  event.preventDefault();
  attempt(save);
});
form.addEventListener("change", updatePriceLabel);
// A scanner ends the code with Enter: that would save the product before the price is in.
barcode.addEventListener("keydown", (event) => {
  if (event.key === "Enter") {
    event.preventDefault();
    low.focus();
  }
});
find("#cancel").addEventListener("click", closeForm);
find("#new").addEventListener("click", () => startEditing(null));
const startMany = () => {
  closeForm();
  find("#saved").hidden = true;
  openStarter(catalog, load);
};
find("#many").addEventListener("click", startMany);
find("#start").addEventListener("click", startMany);
stockForm.addEventListener("submit", (event) => {
  event.preventDefault();
  attempt(() => saveStock());
});
find("#stop-counting").addEventListener("click", () => attempt(() => saveStock(null)));
find("#stock-cancel").addEventListener("click", stopStocking);
find("#retry").addEventListener("click", () => attempt(load));

await attempt(load);
ready();
