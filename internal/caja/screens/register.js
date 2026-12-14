import { attempt, call, pesos, propose, ready } from "./ui/sale.js";

const find = (selector) => document.querySelector(selector);
const maxQuantity = Number(document.body.dataset.maxQuantity);
const maxShown = 24;
const install = new URLSearchParams(location.search).get("install_id");

let products = [];
let isReady = false;
/** Product id → quantity, in the order they were added. */
const bill = new Map();

const plain = (text) =>
  text
    .normalize("NFD")
    .replace(/\p{Diacritic}/gu, "")
    .toLowerCase();

function shownProducts() {
  const query = plain(find("#search").value.trim());
  if (query) return products.filter((p) => plain(p.name).includes(query)).slice(0, maxShown);
  const favorites = products.filter((p) => p.favorite);
  return (favorites.length > 0 ? favorites : products).slice(0, maxShown);
}

function button(text, label, onClick) {
  const element = document.createElement("button");
  element.type = "button";
  element.textContent = text;
  if (label) element.setAttribute("aria-label", label);
  element.addEventListener("click", onClick);
  return element;
}

function renderProducts() {
  const shown = shownProducts();
  find("#no-match").hidden = shown.length > 0 || products.length === 0;
  find("#products").replaceChildren(
    ...shown.map((product) => {
      const item = document.createElement("li");
      const name = document.createElement("span");
      const price = document.createElement("span");
      name.textContent = product.name;
      price.textContent = pesos(product.price_cents);
      price.className = "muted";
      const pick = button("", `Agregar ${product.name}`, () => change(product.id, 1));
      pick.append(name, price);
      item.append(pick);
      return item;
    }),
  );
}

function renderBill() {
  const lines = [...bill].map(([id, quantity]) => ({
    product: products.find((p) => p.id === id),
    quantity,
  }));
  find("#bill").replaceChildren(
    ...lines.map(({ product, quantity }) => {
      const item = document.createElement("li");
      const name = document.createElement("span");
      const total = document.createElement("span");
      name.textContent = `${quantity} × ${product.name}`;
      total.textContent = pesos(product.price_cents * quantity);
      item.append(
        name,
        button("−", `Quitar uno de ${product.name}`, () => change(product.id, -1)),
        button("+", `Agregar uno de ${product.name}`, () => change(product.id, 1)),
        total,
      );
      return item;
    }),
  );
  find("#empty-bill").hidden = lines.length > 0;
  // Only a hint: SALE charges what the server computes.
  const sum = lines.reduce(
    (cents, { product, quantity }) => cents + product.price_cents * quantity,
    0,
  );
  find("#charge").disabled = lines.length === 0;
  find("#charge").textContent = sum > 0 ? `Cobrar ${pesos(sum)}` : "Cobrar";
}

function change(id, delta) {
  const quantity = Math.min((bill.get(id) ?? 0) + delta, maxQuantity);
  if (quantity > 0) bill.set(id, quantity);
  else bill.delete(id);
  renderBill();
}

async function load() {
  find("#retry").hidden = false;
  ({ products } = await call("GET", `team/products?install_id=${encodeURIComponent(install)}`));
  find("#retry").hidden = true;
  // A product the owner removed while the register was open leaves the bill.
  for (const id of bill.keys()) if (!products.some((p) => p.id === id)) bill.delete(id);
  find("#empty-catalog").hidden = products.length > 0;
  renderProducts();
  renderBill();
  // Without products there is nothing to offer: SALE lets the team type the amount instead.
  if (!isReady && products.length > 0) {
    isReady = true;
    ready();
  }
}

async function charge() {
  try {
    await propose("sales", {
      lines: [...bill].map(([product_id, quantity]) => ({ product_id, quantity })),
    });
  } catch (error) {
    // 409: the catalog changed or SALE said no. Reload today's prices; the bill keeps what still exists.
    if (error.status === 409) await load().catch(() => {});
    throw error;
  }
}

find("#search").addEventListener("input", renderProducts);
find("#retry").addEventListener("click", () => attempt(load));
find("#charge").addEventListener("click", () => attempt(charge));

attempt(load);
