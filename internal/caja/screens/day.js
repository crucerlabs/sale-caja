import { attempt, call, pesos } from "./ui/sale.js";

const find = (selector) => document.querySelector(selector);
/** The day on screen and today in the store, both as YYYY-MM-DD. */
let shown = null;
let today = null;

function element(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

// Dates travel as YYYY-MM-DD; noon UTC keeps them on their day whatever the device's zone.
const asDate = (day) => new Date(`${day}T12:00:00Z`);
const shift = (day, days) => {
  const date = asDate(day);
  date.setUTCDate(date.getUTCDate() + days);
  return date.toISOString().slice(0, 10);
};

function dayTitle(day) {
  if (day === today) return "Hoy";
  if (day === shift(today, -1)) return "Ayer";
  return asDate(day).toLocaleDateString("es-MX", {
    weekday: "long",
    day: "numeric",
    month: "long",
    timeZone: "UTC",
  });
}

function soldText(product) {
  if (product.kind === "weight")
    return product.grams < 1000
      ? `${product.grams} g`
      : `${(product.grams / 1000).toLocaleString("es-MX")} kg`;
  if (product.kind === "free")
    return `${product.quantity} ${product.quantity === 1 ? "vez" : "veces"}`;
  return `${product.quantity} ${product.quantity === 1 ? "pieza" : "piezas"}`;
}

function topRow(product) {
  const item = element("li", "top-row");
  const what = element("span", "top-name", product.name);
  what.append(element("span", "muted", ` · ${soldText(product)}`));
  item.append(what, element("strong", "", pesos(product.total_cents)));
  return item;
}

const hourLabel = (hour) => `${String(hour).padStart(2, "0")}:00`;

/** Every hour from the first sale to the last, so a quiet hour shows as a gap and not as nothing. */
function hourRows(hours) {
  const byHour = new Map(hours.map((h) => [h.hour, h]));
  const most = Math.max(...hours.map((h) => h.total_cents));
  const rows = [];
  for (let hour = hours[0].hour; hour <= hours.at(-1).hour; hour++) {
    const { sales = 0, total_cents: total = 0 } = byHour.get(hour) ?? {};
    const row = element("li", "hour-row");
    const track = element("span", "hour-track");
    const bar = element("span", "hour-bar");
    bar.style.inlineSize = `${(total / most) * 100}%`;
    track.append(bar);
    const amount =
      sales === 0 ? "—" : `${pesos(total)} · ${sales} ${sales === 1 ? "venta" : "ventas"}`;
    row.append(
      element("span", "hour-label", hourLabel(hour)),
      track,
      element("span", "hour-amount", amount),
    );
    rows.push(row);
  }
  return rows;
}

function render(report) {
  ({ today } = report);
  shown = report.date;
  find("#day-title").textContent = dayTitle(report.date);
  find("#day-next").disabled = report.date >= today;
  find("#day-total").textContent = pesos(report.total_cents);
  find("#day-count").textContent = String(report.sales);
  find("#day-average").textContent = report.sales === 0 ? "—" : pesos(report.average_cents);
  const empty = report.sales === 0;
  find("#day-empty").hidden = !empty;
  find("#day-top-section").hidden = empty;
  find("#day-hours-section").hidden = empty;
  find("#day-top").replaceChildren(...report.top.map(topRow));
  find("#day-hours").replaceChildren(...(empty ? [] : hourRows(report.hours)));
}

async function load(day) {
  render(await call("GET", day ? `settings/day?date=${day}` : "settings/day"));
}

function show(view) {
  const onDay = view === "day";
  find("#day-view").hidden = !onDay;
  find("#products-view").hidden = onDay;
  find("#problem").hidden = true;
  for (const [tab, current] of [
    ["#tab-day", onDay],
    ["#tab-products", !onDay],
  ]) {
    if (current) find(tab).setAttribute("aria-current", "page");
    else find(tab).removeAttribute("aria-current");
  }
  // Each visit shows today: the day keeps selling while the owner looks at products.
  if (onDay) attempt(() => load());
}

find("#tab-day").addEventListener("click", () => show("day"));
find("#tab-products").addEventListener("click", () => show("products"));
// Until a day has loaded there is nothing to move from: load today instead.
const move = (days) => attempt(() => load(shown && shift(shown, days)));
find("#day-prev").addEventListener("click", () => move(-1));
find("#day-next").addEventListener("click", () => move(1));
