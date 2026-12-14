import { attempt, call, pesos, ready, toCents } from "./ui/sale.js";

const find = (selector) => document.querySelector(selector);
const form = find("#product");
const { name, kind, price, favorite, low } = form.elements;
const stockForm = find("#stock");
/** The product being edited, or null when adding a new one. */
let editing = null;
/** The product and what is being done to its stock: "receive" or "count". */
let stocking = null;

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
  favorite.checked = product?.favorite ?? false;
  kind.value = product?.kind ?? "unit";
  low.value =
    product?.low_stock_at == null ? "" : fromStock(product.low_stock_at, byWeight(product));
  updatePriceLabel();
  find("#form-title").textContent = product ? "Cambiar producto" : "Nuevo producto";
  find("#cancel").hidden = !product;
  find("#saved").hidden = true;
  if (product) {
    form.scrollIntoView({ block: "start" });
    name.focus();
  }
}

function updatePriceLabel() {
  const weighed = kind.value === "weight";
  find("#price-label").textContent = weighed
    ? "Precio por kilo, en pesos"
    : "Precio por pieza, en pesos";
  find("#low-label").textContent = `Avísame cuando queden (${weighed ? "kg" : "piezas"})`;
  low.step = weighed ? "0.001" : "1";
  low.max = weighed ? "1000000" : "1000000000";
  find("#kind-warning").hidden = editing?.stock == null || editing.kind === kind.value;
}

function startStocking(product, action) {
  stocking = { product, action };
  const weighed = byWeight(product);
  const unit = weighed ? "kg" : "piezas";
  find("#stock-title").textContent = product.name;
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
  stockForm.hidden = false;
  stockForm.scrollIntoView({ block: "start" });
  amount.focus();
}

function stopStocking() {
  stocking = null;
  stockForm.hidden = true;
}

/** What is left, or "Revisar" when more was sold than counted: the count is off. */
function stockLabel(product) {
  if (product.stock == null) return "";
  const weighed = byWeight(product);
  if (product.stock < 0)
    return ` · Revisar: se vendieron ${stockText(-product.stock, weighed)} más de lo contado`;
  return ` · Quedan ${stockText(product.stock, weighed)}`;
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

function renderCatalog(products) {
  find("#empty").hidden = products.length > 0;
  find("#catalog").replaceChildren(
    ...products.map((product) => {
      const item = document.createElement("li");
      const label = document.createElement("span");
      label.textContent = `${product.favorite ? "★ " : ""}${product.low ? "⚠ " : ""}${product.name} · ${pesos(product.price_cents)}${byWeight(product) ? "/kg" : ""}${stockLabel(product)}`;
      item.append(
        label,
        button("Recibí", `Recibí ${product.name}`, () => startStocking(product, "receive")),
        button("Contar", `Contar ${product.name}`, () => startStocking(product, "count")),
        button("Cambiar", `Cambiar ${product.name}`, () => startEditing(product)),
        removeButton(product),
      );
      return item;
    }),
  );
  const running = products.filter((product) => product.low);
  find("#low-section").hidden = running.length === 0;
  find("#low-list").replaceChildren(
    ...running.map((product) => {
      const item = document.createElement("li");
      const label = document.createElement("span");
      label.textContent = `${product.name}${stockLabel(product)}`;
      item.append(
        label,
        button("Recibí", `Recibí ${product.name}`, () => startStocking(product, "receive")),
      );
      return item;
    }),
  );
}

/** Removing takes two taps: a slip of the thumb next to "Cambiar" would lose the product. */
function removeButton(product) {
  const label = `Quitar ${product.name}`;
  let timer;
  const element = button("Quitar", label, () => {
    if (!timer) {
      element.textContent = "¿Seguro? Toca otra vez";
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
  renderCatalog(products);
  form.hidden = false;
  find("#retry").hidden = true;
}

async function save() {
  find("#saved").hidden = true;
  const product = {
    name: name.value,
    price_cents: toCents(price.value),
    favorite: favorite.checked,
    kind: kind.value,
    low_stock_at: low.value === "" ? null : toStock(low.value, kind.value === "weight"),
  };
  if (editing) await call("PUT", `settings/products/${editing.id}`, product);
  else await call("POST", "settings/products", product);
  // An open stock form for this product would convert with its old unit.
  if (editing && stocking?.product.id === editing.id) stopStocking();
  startEditing(null);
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
  if (editing?.id === product.id) startEditing(null);
  if (stocking?.product.id === product.id) stopStocking();
  await load();
}

form.addEventListener("submit", (event) => {
  event.preventDefault();
  attempt(save);
});
form.addEventListener("change", updatePriceLabel);
find("#cancel").addEventListener("click", () => startEditing(null));
stockForm.addEventListener("submit", (event) => {
  event.preventDefault();
  attempt(() => saveStock());
});
find("#stop-counting").addEventListener("click", () => attempt(() => saveStock(null)));
find("#stock-cancel").addEventListener("click", stopStocking);
find("#retry").addEventListener("click", () => attempt(load));

await attempt(load);
ready();
