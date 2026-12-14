import { attempt, call, pesos, propose, ready, toCents } from "./ui/sale.js";

const find = (selector) => document.querySelector(selector);
const maxQuantity = Number(document.body.dataset.maxQuantity);
const maxGrams = Number(document.body.dataset.maxGrams);
const maxShown = 24;
const install = new URLSearchParams(location.search).get("install_id");
const weightForm = find("#weight");
const freeForm = find("#free");

let products = [];
let isReady = false;
/** The product being weighed in #weight. */
let weighing = null;
/**
 * The bill, in the order it was built. A line is one of:
 * { product, quantity } by piece, { product, grams } or { product, amountCents } by weight, { amountCents } for Varios.
 */
let bill = [];

const plain = (text) =>
  text
    .normalize("NFD")
    .replace(/\p{Diacritic}/gu, "")
    .toLowerCase();

const byWeight = (product) => product.kind === "weight";

/** Mirrors the server's rounding; only a hint, SALE charges what the server computes. */
function lineCents({ product, quantity, grams, amountCents }) {
  if (amountCents) return amountCents;
  if (grams) return Math.round((product.price_cents * grams) / 1000);
  return product.price_cents * quantity;
}

function lineLabel({ product, quantity, grams, amountCents }) {
  if (!product) return "Varios";
  if (grams)
    return grams >= 1000 ? `${grams / 1000} kg ${product.name}` : `${grams} g ${product.name}`;
  if (amountCents) return `${pesos(amountCents)} de ${product.name}`;
  return `${quantity} × ${product.name}`;
}

const priceLabel = (product) =>
  byWeight(product) ? `${pesos(product.price_cents)}/kg` : pesos(product.price_cents);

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
      // Only a mark: this list is public, so it never says how many are left.
      name.textContent = product.low ? `⚠ ${product.name}` : product.name;
      price.textContent = priceLabel(product);
      price.className = "muted";
      const low = product.low ? " (por acabarse)" : "";
      const pick = button("", `Agregar ${product.name}${low}`, () => pickProduct(product));
      pick.append(name, price);
      item.append(pick);
      return item;
    }),
  );
}

function renderBill() {
  find("#bill").replaceChildren(
    ...bill.map((line) => {
      const item = document.createElement("li");
      const name = document.createElement("span");
      const total = document.createElement("span");
      name.textContent = lineLabel(line);
      total.textContent = pesos(lineCents(line));
      const label = lineLabel(line);
      const controls = line.quantity
        ? [
            button("−", `Quitar uno de ${line.product.name}`, () => changeQuantity(line, -1)),
            button("+", `Agregar uno de ${line.product.name}`, () => changeQuantity(line, 1)),
          ]
        : [button("×", `Quitar ${label}`, () => removeLine(line))];
      item.append(name, ...controls, total);
      return item;
    }),
  );
  find("#empty-bill").hidden = bill.length > 0;
  const sum = bill.reduce((cents, line) => cents + lineCents(line), 0);
  find("#charge").disabled = bill.length === 0;
  find("#charge").textContent = sum > 0 ? `Cobrar ${pesos(sum)}` : "Cobrar";
}

function addLine(line) {
  bill.push(line);
  renderBill();
}

function removeLine(line) {
  bill = bill.filter((it) => it !== line);
  renderBill();
}

function changeQuantity(line, delta) {
  line.quantity = Math.min(line.quantity + delta, maxQuantity);
  if (line.quantity > 0) renderBill();
  else removeLine(line);
}

function pickProduct(product) {
  if (byWeight(product)) return openWeight(product);
  const line = bill.find((it) => it.product?.id === product.id && it.quantity);
  if (line) changeQuantity(line, 1);
  else addLine({ product, quantity: 1 });
}

function openWeight(product) {
  weighing = product;
  freeForm.hidden = true;
  weightForm.reset();
  find("#weight-title").textContent = `${product.name} · ${priceLabel(product)}`;
  updateWeightForm();
  weightForm.hidden = false;
  weightForm.elements.amount.focus();
}

function updateWeightForm() {
  const { by, amount } = weightForm.elements;
  const inGrams = by.value === "grams";
  find("#weight-label").textContent = inGrams ? "Gramos" : "Pesos";
  // min is also the step base: with 0.01 and step 1 the browser would only take 1.01, 2.01…
  amount.min = inGrams ? "1" : "0.01";
  amount.step = inGrams ? "1" : "0.01";
  // Whole grams: a decimal keypad invites the "0.250" the scale shows in kilos.
  amount.inputMode = inGrams ? "numeric" : "decimal";
  amount.max = inGrams
    ? String(maxGrams)
    : ((maxGrams * weighing.price_cents) / 1000 / 100).toFixed(2);
  const value = Number(amount.value);
  const hint =
    value > 0 && inGrams
      ? `Son ${pesos(lineCents({ product: weighing, grams: value }))}`
      : value > 0
        ? `Son unos ${Math.round((toCents(amount.value) * 1000) / weighing.price_cents)} g`
        : "";
  find("#weight-hint").textContent = hint;
}

function addWeighed() {
  const { by, amount } = weightForm.elements;
  const line =
    by.value === "grams"
      ? { product: weighing, grams: Math.round(Number(amount.value)) }
      : { product: weighing, amountCents: toCents(amount.value) };
  weightForm.hidden = true;
  addLine(line);
}

/** A quarter, a half or a whole kilo: how people order at the counter. */
function addKilos(grams) {
  weightForm.hidden = true;
  addLine({ product: weighing, grams });
}

function addFree() {
  addLine({ amountCents: toCents(freeForm.elements.pesos.value) });
  freeForm.hidden = true;
}

function linesToSend() {
  return bill.map(({ product, quantity, grams, amountCents }) => {
    if (!product) return { amount_cents: amountCents };
    if (quantity) return { product_id: product.id, quantity };
    return grams
      ? { product_id: product.id, grams }
      : { product_id: product.id, amount_cents: amountCents };
  });
}

async function load() {
  find("#retry").hidden = false;
  ({ products } = await call("GET", `team/products?install_id=${encodeURIComponent(install)}`));
  find("#retry").hidden = true;
  // A product the owner removed or changed while the register was open leaves the bill; Varios stays.
  bill = bill.flatMap((line) => {
    if (!line.product) return [line];
    const product = products.find((p) => p.id === line.product.id);
    return product && byWeight(product) === !line.quantity ? [{ ...line, product }] : [];
  });
  find("#empty-catalog").hidden = products.length > 0;
  find("#add-free").hidden = false;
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
    await propose("sales", { lines: linesToSend() });
  } catch (error) {
    // 409: the catalog changed or SALE said no. Reload today's prices; the bill keeps what still exists.
    if (error.status === 409) await load().catch(() => {});
    throw error;
  }
}

find("#search").addEventListener("input", renderProducts);
for (const quick of weightForm.querySelectorAll("[data-grams]")) {
  quick.addEventListener("click", () => addKilos(Number(quick.dataset.grams)));
}
find("#retry").addEventListener("click", () => attempt(load));
find("#charge").addEventListener("click", () => attempt(charge));
find("#add-free").addEventListener("click", () => {
  weightForm.hidden = true;
  freeForm.reset();
  freeForm.hidden = false;
  freeForm.elements.pesos.focus();
});
weightForm.addEventListener("input", updateWeightForm);
weightForm.addEventListener("submit", (event) => {
  event.preventDefault();
  addWeighed();
});
freeForm.addEventListener("submit", (event) => {
  event.preventDefault();
  addFree();
});
find("#weight-cancel").addEventListener("click", () => {
  weightForm.hidden = true;
});
find("#free-cancel").addEventListener("click", () => {
  freeForm.hidden = true;
});

attempt(load);
