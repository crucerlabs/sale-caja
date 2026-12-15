import { onOpen, show } from "./tabs.js";
import { attempt, call, pesos } from "./ui/sale.js";

const find = (selector) => document.querySelector(selector);
/** The period on screen, in days. */
let days = 7;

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

function render(report) {
  renderTotals(report);
  const empty = report.current.sales === 0;
  find("#in-empty").hidden = !empty;
  find("#in-trend-section").hidden = empty;
  if (!empty) renderTrend(report.daily);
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
onOpen("insights", () => attempt(load));
