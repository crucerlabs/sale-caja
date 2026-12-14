import { attempt, call, pesos, ready, toCents } from "./ui/sale.js";

const find = (selector) => document.querySelector(selector);
const form = find("#product");
const { name, kind, price, favorite } = form.elements;
/** The product being edited, or null when adding a new one. */
let editing = null;

function startEditing(product) {
  editing = product;
  name.value = product?.name ?? "";
  price.value = product ? (product.price_cents / 100).toFixed(2) : "";
  favorite.checked = product?.favorite ?? false;
  kind.value = product?.kind ?? "unit";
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
  find("#price-label").textContent =
    kind.value === "weight" ? "Precio por kilo, en pesos" : "Precio por pieza, en pesos";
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
      label.textContent = `${product.favorite ? "★ " : ""}${product.name} · ${pesos(product.price_cents)}${product.kind === "weight" ? "/kg" : ""}`;
      item.append(
        label,
        button("Cambiar", `Cambiar ${product.name}`, () => startEditing(product)),
        removeButton(product),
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
  };
  if (editing) await call("PUT", `settings/products/${editing.id}`, product);
  else await call("POST", "settings/products", product);
  startEditing(null);
  find("#saved").hidden = false;
  await load();
}

async function removeProduct(product) {
  find("#saved").hidden = true;
  await call("DELETE", `settings/products/${product.id}`);
  if (editing?.id === product.id) startEditing(null);
  await load();
}

form.addEventListener("submit", (event) => {
  event.preventDefault();
  attempt(save);
});
form.addEventListener("change", updatePriceLabel);
find("#cancel").addEventListener("click", () => startEditing(null));
find("#retry").addEventListener("click", () => attempt(load));

await attempt(load);
ready();
