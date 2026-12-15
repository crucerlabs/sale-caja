// Takes the README screenshots: `make capturas`, with `make dev` running.
// It replaces the example store's catalog in your local SALE, so it never runs with `make e2e`.
import { execSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { expect, type Frame, type Page, test } from "@playwright/test";
import { openMerchantScreen, openTeamScreen, payAsTeam } from "./sale";

test.skip(!process.env.CAPTURAS, "Solo con make capturas");

const shots = "../docs/capturas";

type Demo = {
  name: string;
  price: number;
  kind?: "weight";
  favorite?: boolean;
  stock?: number;
  low?: number;
  cost?: number;
};

// Stock and warnings are in pieces, or grams for what is sold by weight.
const catalog: Demo[] = [
  { name: "Coca-Cola 600 ml", price: 2200, favorite: true, stock: 24, low: 6, cost: 1550 },
  { name: "Bolillo", price: 300, favorite: true, stock: 60, low: 10, cost: 180 },
  {
    name: "Tortillas de maíz",
    price: 2800,
    kind: "weight",
    favorite: true,
    stock: 12_000,
    low: 3_000,
  },
  { name: "Jamón de pavo", price: 18_000, kind: "weight", favorite: true, stock: 2_500, low: 500 },
  { name: "Queso panela", price: 16_000, kind: "weight", favorite: true, stock: 1_800, low: 500 },
  { name: "Leche entera 1 L", price: 2900, favorite: true, stock: 2, low: 4, cost: 2350 },
  { name: "Huevo blanco", price: 4200, kind: "weight", stock: 800, low: 1_000 },
  { name: "Sabritas 45 g", price: 1900, stock: 18, low: 5 },
  { name: "Jabón Zote", price: 2400 },
  { name: "Frijol negro", price: 3600, kind: "weight" },
];

/** Replaces the catalog through the module's own owner API, with the pass the settings screen already has. */
async function seed(settings: Frame) {
  await settings.evaluate(async (demo: Demo[]) => {
    // Built at run time: it is the screen's own script, not one of these tests' modules.
    const { call } = await import(new URL("ui/sale.js", location.href).href);
    const { products } = await call("GET", "settings/products");
    for (const product of products) await call("DELETE", `settings/products/${product.id}`);
    for (const p of demo) {
      const { id } = await call("POST", "settings/products", {
        name: p.name,
        price_cents: p.price,
        kind: p.kind ?? "unit",
        favorite: p.favorite ?? false,
        low_stock_at: p.low ?? null,
        cost_cents: p.cost ?? null,
      });
      if (p.stock) await call("POST", `settings/products/${id}/stock`, { received: p.stock });
    }
  }, catalog);
}

const frameOf = (page: Page, path: string) => {
  const frame = page.frames().find((f) => new URL(f.url()).pathname === path);
  if (!frame) throw new Error(`no frame at ${path}`);
  return frame;
};

const capture = (page: Page, name: string) =>
  page.locator("iframe").screenshot({ path: `${shots}/${name}.png`, animations: "disabled" });

test("capturas para el README", async ({ browser }) => {
  const owner = await (await browser.newContext()).newPage();
  const settings = await openMerchantScreen(owner, "caja");
  await expect(settings.getByRole("heading", { name: "Tus productos" })).toBeVisible();
  await seed(frameOf(owner, "/settings"));

  const counter = await (await browser.newContext()).newPage();
  const register = await openTeamScreen(counter, "caja");
  const add = (name: string) =>
    register
      .getByRole("button", { name: `Agregar ${name}` })
      .first()
      .click();
  await add("Coca-Cola 600 ml");
  await add("Coca-Cola 600 ml");
  for (let i = 0; i < 4; i++) await add("Bolillo");
  await add("Jamón de pavo");
  await register.getByRole("button", { name: "¼ kg" }).click();
  await expect(register.getByRole("button", { name: /^Cobrar \$/ })).toHaveText("Cobrar $101.00");
  const till = frameOf(counter, "/team");
  // Each shot frames one part of the screen, the way the counter would scroll to it.
  const scrollTo = (selector: string, block: ScrollLogicalPosition) =>
    till.evaluate(
      ([s, b]) => document.querySelector(s)?.scrollIntoView({ block: b as ScrollLogicalPosition }),
      [selector, block] as const,
    );
  await scrollTo("body", "start");
  await capture(counter, "caja");

  // The pinned "Cobrar" covers the bottom: the end of the page shows the whole receipt above it.
  await till.evaluate(() => window.scrollTo(0, document.body.scrollHeight));
  await capture(counter, "cuenta");

  await add("Queso panela");
  await register.getByText("En pesos", { exact: true }).click();
  await register.getByLabel("Pesos", { exact: true }).fill("30");
  await expect(register.getByText("Son unos 188 g")).toBeVisible();
  await scrollTo("#weight", "end");
  await capture(counter, "pesar");

  // On a computer the bill sits beside the products: the same screen, opened without SALE's frame.
  const wide = await (
    await browser.newContext({ viewport: { width: 1280, height: 480 } })
  ).newPage();
  await wide.goto(String(await counter.locator("iframe").getAttribute("src")));
  for (const name of ["Coca-Cola 600 ml", "Bolillo", "Bolillo", "Leche entera 1 L"])
    await wide
      .getByRole("button", { name: `Agregar ${name}` })
      .first()
      .click();
  await expect(wide.getByRole("button", { name: /^Cobrar \$/ })).toHaveText("Cobrar $57.00");
  await wide.screenshot({ path: `${shots}/computadora.png`, animations: "disabled" });

  await owner.reload();
  await expect(settings.getByRole("heading", { name: "Por acabarse" })).toBeVisible();
  await capture(owner, "ajustes");

  await settings.getByRole("button", { name: "Recibí Coca-Cola 600 ml", exact: true }).click();
  await settings.getByLabel("¿Cuánto llegó? (piezas)").fill("24");
  await capture(owner, "recibir");

  // Three paid bills for the day report: the one on screen and two more.
  await register.getByRole("button", { name: "Agregar", exact: true }).click();
  await register.getByRole("button", { name: /^Cobrar \$/ }).click();
  await payAsTeam(counter);
  for (const bill of [
    ["Leche entera 1 L", "Leche entera 1 L", "Bolillo", "Bolillo", "Bolillo"],
    ["Coca-Cola 600 ml", "Coca-Cola 600 ml", "Coca-Cola 600 ml"],
  ]) {
    const next = await openTeamScreen(counter, "caja");
    for (const name of bill)
      await next
        .getByRole("button", { name: `Agregar ${name}` })
        .first()
        .click();
    await next.getByRole("button", { name: /^Cobrar \$/ }).click();
    await payAsTeam(counter);
  }
  await settings.getByRole("button", { name: "Cancelar" }).click();
  await expect(async () => {
    await settings.getByRole("button", { name: "Corte del día" }).click();
    await expect(settings.getByRole("definition").nth(1)).toHaveText("3", { timeout: 1_000 });
  }).toPass({ timeout: 15_000 });
  await capture(owner, "corte");

  // Four weeks of copies of today's bills, so the trend, the map and the pace have something to show.
  execSync(
    "docker compose -f ../dev/compose.yaml exec -T postgres psql -q -v ON_ERROR_STOP=1 -U modulo -d modulo",
    {
      input: readFileSync("historia.sql"),
    },
  );
  const insights = await (
    await browser.newContext({ viewport: { width: 390, height: 800 } })
  ).newPage();
  await insights.goto(String(await owner.locator("iframe").getAttribute("src")));
  await insights.getByRole("button", { name: "Análisis", exact: true }).click();
  await expect(insights.getByText(/^Lo más fuerte: /)).toBeVisible();
  await insights.screenshot({
    path: `${shots}/analisis.png`,
    fullPage: true,
    animations: "disabled",
  });

  await settings.getByRole("button", { name: "Productos" }).click();
  await settings.getByRole("button", { name: "Agregar varios" }).first().click();
  await settings.getByLabel("Precio de Telera").fill("4");
  await settings.getByLabel("Precio de Huevo por kilo").fill("48");
  await frameOf(owner, "/settings").evaluate(() =>
    document.querySelector("#starter")?.scrollIntoView({ block: "start" }),
  );
  await capture(owner, "agregar-varios");
});
