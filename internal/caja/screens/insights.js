import { onOpen, show } from "./tabs.js";
import { attempt, call, pesos } from "./ui/sale.js";

const find = (selector) => document.querySelector(selector);
/** The period on screen, in days. */
let days = 7;
/** Days of sales the restock covers: within them a product is about to run out. */
const restockDays = 7;

function element(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

// Dates travel as YYYY-MM-DD; noon UTC keeps them on their day whatever the device's zone.
const dayText = (day, options = { weekday: "short", day: "numeric", month: "short" }) =>
  new Date(`${day}T12:00:00Z`).toLocaleDateString("es-MX", { ...options, timeZone: "UTC" });

const salesText = (sales) => `${sales} ${sales === 1 ? "venta" : "ventas"}`;

/** "+12% vs. 7 días antes", or nothing when there is nothing to compare with. */
function setChange(selector, now, before) {
  const node = find(selector);
  node.className = "change";
  if (before === 0) {
    node.textContent = "";
    return;
  }
  const percent = Math.round(((now - before) / before) * 100);
  node.textContent = `${percent > 0 ? "+" : ""}${percent}% vs. ${days} días antes`;
  if (percent !== 0) node.classList.add(percent > 0 ? "up" : "down");
}

function renderTotals({ current, previous }) {
  find("#in-total").textContent = pesos(current.total_cents);
  find("#in-count").textContent = String(current.sales);
  find("#in-average").textContent = current.sales === 0 ? "—" : pesos(current.average_cents);
  setChange("#in-total-change", current.total_cents, previous.total_cents);
  setChange("#in-count-change", current.sales, previous.sales);
  // With no sales there is no average to compare.
  setChange(
    "#in-average-change",
    current.average_cents,
    current.sales === 0 ? 0 : previous.average_cents,
  );
  renderProfit(current);
}

/** Profit only counts what had a cost: say from how much in sales, or invite the owner to add costs. */
function renderProfit(current) {
  const costed = current.costed_cents > 0;
  find("#in-profit").textContent = costed ? pesos(current.profit_cents) : "—";
  find("#in-profit-note").textContent = costed
    ? `de ${pesos(current.costed_cents)} vendidos con costo`
    : "";
  find("#in-no-cost").hidden = costed;
}

const barLabel = (bar) =>
  `${bar.week ? "Semana del " : ""}${dayText(bar.date)}: ${pesos(bar.total_cents)}, ${salesText(bar.sales)}`;

function bestDayText(daily) {
  const best = daily.reduce((top, day) => (day.total_cents > top.total_cents ? day : top));
  return `Tu mejor día: ${dayText(best.date, { weekday: "long", day: "numeric", month: "long" })}, ${pesos(best.total_cents)}`;
}

/** Ninety bars are too thin to touch on a phone: a season shows by week, the last one ending today. */
function bars(daily) {
  if (daily.length <= 30) return daily;
  const weeks = [];
  for (let end = daily.length; end > 0; end -= 7) {
    const days = daily.slice(Math.max(0, end - 7), end);
    weeks.unshift({
      week: true,
      date: days[0].date,
      sales: days.reduce((sum, day) => sum + day.sales, 0),
      total_cents: days.reduce((sum, day) => sum + day.total_cents, 0),
    });
  }
  return weeks;
}

/** One bar per day or week; touching one tells its amount, since a phone has no hover. */
function renderTrend(daily) {
  const shown = bars(daily);
  const title = shown === daily ? "Ventas por día" : "Ventas por semana";
  const most = Math.max(...shown.map((bar) => bar.total_cents));
  const detail = find("#in-trend-detail");
  detail.textContent = bestDayText(daily);
  find("#in-trend-title").textContent = title;
  find("#in-trend").setAttribute("aria-label", title);
  const columns = shown.map((each) => {
    const column = element("button", "trend-day");
    column.type = "button";
    column.setAttribute("aria-label", barLabel(each));
    column.setAttribute("aria-pressed", "false");
    const bar = element("span", "trend-bar");
    bar.style.blockSize = `${(each.total_cents / most) * 100}%`;
    column.append(bar);
    column.addEventListener("click", () => {
      for (const other of find("#in-trend").children) other.setAttribute("aria-pressed", "false");
      column.setAttribute("aria-pressed", "true");
      detail.textContent = barLabel(each);
    });
    return column;
  });
  find("#in-trend").replaceChildren(...columns);
  find("#in-trend").classList.toggle("dense", shown.length > 14);
  find("#in-trend-first").textContent = dayText(shown[0].date);
  find("#in-trend-last").textContent = "Hoy";
}

const weekdays = ["lunes", "martes", "miércoles", "jueves", "viernes", "sábado", "domingo"];
const plural = (weekday) => (weekday.endsWith("s") ? weekday : `${weekday}s`);
const clock = (hour) => `${hour % 12 || 12} ${hour % 24 < 12 ? "am" : "pm"}`;
const hourText = (hour) => `de ${clock(hour)} a ${clock(hour + 1)}`;
const cellLabel = (cell) =>
  `${weekdays[cell.weekday - 1]} ${hourText(cell.hour)}: ${pesos(cell.total_cents)}, ${salesText(cell.sales)}`;

function strongestText(heat) {
  const best = heat.reduce((top, cell) => (cell.total_cents > top.total_cents ? cell : top));
  return `Lo más fuerte: los ${plural(weekdays[best.weekday - 1])} ${hourText(best.hour)}, ${pesos(best.total_cents)} en ${salesText(best.sales)}`;
}

/** A week across and the hours that sold down, from the first to the last, so it fits a phone. */
function renderHeat(heat) {
  const detail = find("#in-heat-detail");
  detail.textContent = strongestText(heat);
  const byCell = new Map(heat.map((cell) => [`${cell.weekday}-${cell.hour}`, cell]));
  const most = Math.max(...heat.map((cell) => cell.total_cents));
  const hours = heat.map((cell) => cell.hour);
  const grid = [element("span")];
  for (const weekday of weekdays) grid.push(element("span", "heat-day", weekday.slice(0, 2)));
  for (let hour = Math.min(...hours); hour <= Math.max(...hours); hour++) {
    grid.push(element("span", "heat-hour", clock(hour)));
    for (let weekday = 1; weekday <= 7; weekday++) {
      const cell = byCell.get(`${weekday}-${hour}`);
      if (!cell) {
        grid.push(element("span", "heat-cell"));
        continue;
      }
      const button = element("button", "heat-cell");
      button.type = "button";
      button.setAttribute("aria-label", cellLabel(cell));
      button.setAttribute("aria-pressed", "false");
      // A floor keeps the quietest hour that sold visible against an empty one.
      const strength = 30 + Math.round((cell.total_cents / most) * 70);
      button.style.backgroundColor = `color-mix(in srgb, var(--brand) ${strength}%, var(--page))`;
      button.addEventListener("click", () => {
        for (const other of find("#in-heat").querySelectorAll("button"))
          other.setAttribute("aria-pressed", "false");
        button.setAttribute("aria-pressed", "true");
        detail.textContent = cellLabel(cell);
      });
      grid.push(button);
    }
  }
  find("#in-heat").replaceChildren(...grid);
}

function amountText(kind, amount) {
  if (kind === "weight")
    return amount < 1000 ? `${amount} g` : `${(amount / 1000).toLocaleString("es-MX")} kg`;
  return `${amount} ${amount === 1 ? "pieza" : "piezas"}`;
}

function lastsText(product) {
  if (product.stock <= 0) return "Ya no hay";
  if (product.days_left < 1) return "Se acaba hoy";
  const days = Math.round(product.days_left);
  return days === 1 ? "Alcanza para 1 día" : `Alcanza unos ${days} días`;
}

function runoutRow(product) {
  const row = element("li", "runout-row");
  const what = element("span", "runout-name", product.name);
  const left = Math.max(0, product.stock);
  const verb = left === 1 && product.kind !== "weight" ? "queda" : "quedan";
  what.append(element("span", "muted", ` · ${verb} ${amountText(product.kind, left)}`));
  const lasts = element("span", "runout-days", lastsText(product));
  if (product.days_left < restockDays) lasts.classList.add("soon");
  const order =
    product.restock > 0
      ? element("strong", "runout-order", `Pide ${amountText(product.kind, product.restock)}`)
      : element("span", "runout-order muted", "Te alcanza la semana");
  row.append(what, lasts, order);
  return row;
}

/** It goes by the last four weeks whatever the period, so it shows even in a quiet week. */
function renderRunout(runout) {
  find("#in-runout").replaceChildren(...runout.map(runoutRow));
  find("#in-runout").hidden = runout.length === 0;
  find("#in-runout-empty").hidden = runout.length > 0;
}

function render(report) {
  renderTotals(report);
  renderRunout(report.runout);
  const empty = report.current.sales === 0;
  find("#in-empty").hidden = !empty;
  find("#in-trend-section").hidden = empty;
  find("#in-heat-section").hidden = empty;
  if (empty) return;
  renderTrend(report.daily);
  renderHeat(report.heat);
}

async function load() {
  render(await call("GET", `settings/insights?days=${days}`));
}

for (const button of document.querySelectorAll(".periods button")) {
  button.addEventListener("click", () => {
    days = Number(button.dataset.days);
    for (const other of document.querySelectorAll(".periods button"))
      other.setAttribute("aria-pressed", String(other === button));
    attempt(load);
  });
}
find("#in-add-costs").addEventListener("click", () => show("products"));
find("#in-count-stock").addEventListener("click", () => show("products"));
onOpen("insights", () => attempt(load));
