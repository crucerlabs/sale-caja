import { expect, type FrameLocator, test } from "@playwright/test";
import { expectFits, openMerchantScreen, openTeamScreen, payAsTeam } from "./sale";

/** The owner's row for a product in "Tus productos". */
const row = (settings: FrameLocator, name: string) =>
  settings
    .getByRole("list", { name: "Tus productos" })
    .getByRole("listitem")
    .filter({ hasText: name });

async function addProduct(
  settings: FrameLocator,
  {
    name,
    price,
    byKilo = false,
    barcode,
  }: { name: string; price: string; byKilo?: boolean; barcode?: string },
) {
  await settings.getByRole("button", { name: "+ Nuevo producto" }).click();
  await settings.getByLabel("Nombre").fill(name);
  if (byKilo) await settings.getByText("Por kilo", { exact: true }).click();
  // A scanner types the code and presses Enter: that must not save the half-filled form.
  if (barcode) await settings.getByLabel("Código de barras").pressSequentially(`${barcode}\n`);
  await settings
    .getByLabel(byKilo ? "Precio por kilo, en pesos" : "Precio por pieza, en pesos")
    .fill(price);
  await settings.getByRole("button", { name: "Guardar" }).click();
  await expect(row(settings, name)).toContainText(
    `$${price}.00 ${byKilo ? "el kilo" : "por pieza"}`,
  );
}

test("the owner adds a product and the counter sells it", async ({ page, browser }) => {
  // Earlier runs leave their products behind: a fresh name finds only this one.
  const name = `Coca ${Date.now()}`;
  const owner = await (await browser.newContext()).newPage();
  const settings = await openMerchantScreen(owner, "caja");
  await settings.getByRole("button", { name: "+ Nuevo producto" }).click();
  await settings.getByLabel("Nombre").fill(name);
  await settings.getByLabel("Precio por pieza, en pesos").fill("22");
  await settings.getByLabel("Te cuesta por pieza, en pesos").fill("15");
  await settings.getByText("Favorito: sale primero en la caja").click();
  await settings.getByRole("button", { name: "Guardar" }).click();
  await expect(row(settings, name)).toContainText(`★ ${name}`);
  await expect(row(settings, name)).toContainText("Te cuesta $15.00 · ganas $7.00");
  await expect(row(settings, name)).toContainText("Sin contar");

  const register = await openTeamScreen(page, "caja");
  await register.getByLabel("Buscar producto").fill(name);
  await register.getByRole("button", { name: `Agregar ${name}` }).click();
  await register.getByRole("button", { name: `Agregar uno de ${name}` }).click();
  await expect(register.getByRole("list", { name: "Cuenta" })).toContainText(`${name}$44.00`);
  await register.getByRole("button", { name: "Cobrar $44.00" }).click();

  await expect(page.getByText(`2 ${name}`)).toBeVisible();
  await expect(page.getByText("$44.00", { exact: true }).first()).toBeVisible();
  await payAsTeam(page);
});

test("a product the owner removes while the register is open leaves the bill", async ({
  page,
  browser,
}) => {
  const stays = `Huevo ${Date.now()}`;
  const goes = `Pan ${Date.now()}`;
  const owner = await (await browser.newContext()).newPage();
  const settings = await openMerchantScreen(owner, "caja");
  const products: [string, string][] = [
    [stays, "4"],
    [goes, "3"],
  ];
  for (const [name, price] of products) await addProduct(settings, { name, price });

  const register = await openTeamScreen(page, "caja");
  for (const name of [stays, goes]) {
    await register.getByLabel("Buscar producto").fill(name);
    await register.getByRole("button", { name: `Agregar ${name}` }).click();
  }
  await settings.getByRole("button", { name: `Quitar ${goes}` }).click();
  await expect(row(settings, goes)).toBeVisible();
  await settings
    .getByRole("button", { name: `¿Seguro? Toca otra vez para quitar ${goes}` })
    .click();
  await expect(row(settings, goes)).toBeHidden();

  await register.getByRole("button", { name: "Cobrar $7.00" }).click();
  await expect(
    register.getByText("Cambiaron los productos. Revisa la cuenta y cobra otra vez."),
  ).toBeVisible();
  await expect(register.getByRole("list", { name: "Cuenta" }).getByText(goes)).toBeHidden();
  await register.getByRole("button", { name: "Cobrar $4.00" }).click();
  await expect(page.getByText(`1 ${stays}`)).toBeVisible();
});

test("a bill mixes pieces, grams, pesos of a weighed product and Varios", async ({
  page,
  browser,
}) => {
  const run = Date.now();
  const [coca, jamon, queso] = [`Coca ${run}`, `Jamón ${run}`, `Queso ${run}`];
  const owner = await (await browser.newContext()).newPage();
  const settings = await openMerchantScreen(owner, "caja");
  await addProduct(settings, { name: coca, price: "22" });
  await addProduct(settings, { name: jamon, price: "180", byKilo: true });
  await addProduct(settings, { name: queso, price: "120", byKilo: true });

  const register = await openTeamScreen(page, "caja");
  const search = register.getByLabel("Buscar producto");
  await search.fill(coca);
  await register.getByRole("button", { name: `Agregar ${coca}` }).click();

  await search.fill(jamon);
  await register.getByRole("button", { name: `Agregar ${jamon}` }).click();
  await register.getByLabel("Gramos", { exact: true }).fill("250");
  await expect(register.getByText("Son $45.00")).toBeVisible();
  await register.getByRole("button", { name: "Agregar", exact: true }).click();
  await expect(register.getByText(`250 g ${jamon}`)).toBeVisible();

  await search.fill(queso);
  await register.getByRole("button", { name: `Agregar ${queso}` }).click();
  await register.getByText("En pesos", { exact: true }).click();
  await register.getByLabel("Pesos", { exact: true }).fill("30");
  await expect(register.getByText("Son unos 250 g")).toBeVisible();
  await register.getByRole("button", { name: "Agregar", exact: true }).click();
  await expect(register.getByText(`$30.00 de ${queso}`)).toBeVisible();

  await register.getByRole("button", { name: "+ Varios" }).click();
  await register.getByLabel("Importe en pesos").fill("10");
  await register.getByRole("button", { name: "Agregar", exact: true }).click();

  await register.getByRole("button", { name: "Cobrar $107.00" }).click();
  await expect(page.getByText("$107.00", { exact: true }).first()).toBeVisible();
  await payAsTeam(page);
});

test("a paid sale takes from the stock and both sides see what runs low", async ({
  page,
  browser,
}) => {
  const name = `Galletas ${Date.now()}`;
  const ownerContext = await browser.newContext();
  const settings = await openMerchantScreen(await ownerContext.newPage(), "caja");
  await settings.getByRole("button", { name: "+ Nuevo producto" }).click();
  await settings.getByLabel("Nombre").fill(name);
  await settings.getByLabel("Precio por pieza, en pesos").fill("15");
  await settings.getByLabel("Avísame cuando queden (piezas)").fill("1");
  await settings.getByRole("button", { name: "Guardar" }).click();
  await settings.getByRole("button", { name: `Recibí ${name}` }).click();
  await settings.getByLabel("¿Cuánto llegó? (piezas)").fill("3");
  await settings.getByRole("button", { name: "Anotar" }).click();
  await expect(row(settings, name)).toContainText("Quedan 3");

  const register = await openTeamScreen(page, "caja");
  await register.getByLabel("Buscar producto").fill(name);
  await register.getByRole("button", { name: `Agregar ${name}, $15.00` }).click();
  await register.getByRole("button", { name: `Agregar uno de ${name}` }).click();
  await register.getByRole("button", { name: "Cobrar $30.00" }).click();
  await payAsTeam(page);

  // payment.paid reaches the module on its own: reopen until the stock shows it.
  await expect(async () => {
    const again = await openMerchantScreen(await ownerContext.newPage(), "caja");
    await expect(row(again, name)).toContainText("Quedan 1", { timeout: 2_000 });
    await expect(
      again
        .getByRole("list", { name: "Por acabarse" })
        .getByRole("listitem")
        .filter({ hasText: name }),
    ).toContainText("Quedan 1");
  }).toPass({ timeout: 30_000 });

  const counter = await openTeamScreen(await (await browser.newContext()).newPage(), "caja");
  await counter.getByLabel("Buscar producto").fill(name);
  await expect(
    counter.getByRole("button", { name: `Agregar ${name} (por acabarse)` }),
  ).toContainText("Por acabarse");
});

test("scanning a barcode adds its product to the bill", async ({ page, browser }) => {
  const run = Date.now();
  const [coca, jamon] = [`Coca ${run}`, `Jamón ${run}`];
  const [cocaCode, jamonCode] = [String(run).slice(-13), `9${String(run).slice(-12)}`];
  const settings = await openMerchantScreen(await (await browser.newContext()).newPage(), "caja");
  await addProduct(settings, { name: coca, price: "22", barcode: cocaCode });
  await addProduct(settings, { name: jamon, price: "180", byKilo: true, barcode: jamonCode });

  const register = await openTeamScreen(page, "caja");
  const search = register.getByLabel("Buscar producto");
  await search.pressSequentially(`${cocaCode}\n`);
  await search.pressSequentially(`${cocaCode}\n`);
  await expect(search).toHaveValue("");
  await expect(register.getByRole("button", { name: "Cobrar $44.00" })).toBeVisible();

  // Something sold by weight still needs to be weighed.
  await search.pressSequentially(`${jamonCode}\n`);
  await register.getByRole("button", { name: "½ kg" }).click();
  await expect(register.getByRole("button", { name: "Cobrar $134.00" })).toBeVisible();

  await search.pressSequentially("0000000000000\n");
  await expect(register.getByText("Ningún producto tiene el código 0000000000000.")).toBeVisible();
});

test("the owner starts a catalog from common products and from a spreadsheet", async ({ page }) => {
  const settings = await openMerchantScreen(page, "caja");
  // The store stays between runs: start without the common product this test picks.
  // The button shows once the catalog is loaded: only then does counting rows mean anything.
  await expect(settings.getByRole("button", { name: "+ Nuevo producto" })).toBeVisible();
  const telera = row(settings, "Telera");
  if ((await telera.count()) > 0) {
    await telera.getByRole("button", { name: "Quitar Telera" }).click();
    await telera.getByRole("button", { name: /¿Seguro\?/ }).click();
    await expect(telera).toHaveCount(0);
  }

  await settings.getByRole("button", { name: "Agregar varios" }).first().click();
  await settings.getByLabel("Precio de Telera").fill("4");
  await settings.getByRole("button", { name: "Guardar 1 producto" }).click();
  await expect(settings.getByText("Agregamos 1 producto.")).toBeVisible();
  await expect(row(settings, "Telera").getByText("$4.00 por pieza")).toBeVisible();

  const run = Date.now();
  const upload = async (csv: string) => {
    await settings.getByRole("button", { name: "Agregar varios" }).first().click();
    // What Excel on Windows saves: its old encoding, not UTF-8.
    await settings.getByLabel("Archivo CSV").setInputFiles({
      name: "lista.csv",
      mimeType: "text/csv",
      buffer: Buffer.from(csv, "latin1"),
    });
    await settings.getByRole("button", { name: "Subir lista" }).click();
  };
  await upload(`nombre,precio\nArroz ${run},abc\n`);
  await expect(settings.getByText("Renglón 2: el precio debe ser un número")).toBeVisible();

  await upload(`nombre;precio;forma\r\nJamón ${run};180;kilo\r\nPan ${run};5;pieza\r\n`);
  await expect(settings.getByText("Agregamos 2 productos.")).toBeVisible();
  await expect(row(settings, `Jamón ${run}`).getByText("$180.00 el kilo")).toBeVisible();
  await expect(row(settings, `Pan ${run}`)).toBeVisible();
});

test("a paid sale shows in today's report", async ({ page, browser }) => {
  const name = `Corte ${Date.now()}`;
  const settings = await openMerchantScreen(await (await browser.newContext()).newPage(), "caja");
  // Every run sells today on the same store: a price this high keeps it among the top ten.
  await addProduct(settings, { name, price: "990" });

  const register = await openTeamScreen(page, "caja");
  await register.getByLabel("Buscar producto").fill(name);
  await register.getByRole("button", { name: `Agregar ${name}` }).click();
  await register.getByRole("button", { name: `Agregar uno de ${name}` }).click();
  await register.getByRole("button", { name: "Cobrar $1,980.00" }).click();
  await payAsTeam(page);

  // The payment reaches the module a moment after SALE shows it: each visit to the tab reads again.
  const best = settings.getByRole("list", { name: "Lo más vendido" });
  await expect(async () => {
    await settings.getByRole("button", { name: "Corte del día" }).click();
    await expect(best.getByRole("listitem").filter({ hasText: name })).toContainText(
      "2 piezas$1,980.00",
      { timeout: 1_000 },
    );
  }).toPass({ timeout: 15_000 });
  await expect(settings.getByRole("heading", { name: "Hoy" })).toBeVisible();
  await expect(settings.getByRole("button", { name: "Día siguiente" })).toBeDisabled();

  await settings.getByRole("button", { name: "Día anterior" }).click();
  await expect(settings.getByRole("heading", { name: "Ayer" })).toBeVisible();
  await expect(best.getByText(name)).toHaveCount(0);
});

test("a paid sale adds to the insights, with its profit", async ({ page, browser }) => {
  const name = `Ganancia ${Date.now()}`;
  const settings = await openMerchantScreen(await (await browser.newContext()).newPage(), "caja");
  await settings.getByRole("button", { name: "+ Nuevo producto" }).click();
  await settings.getByLabel("Nombre").fill(name);
  await settings.getByLabel("Precio por pieza, en pesos").fill("37");
  await settings.getByLabel("Te cuesta por pieza, en pesos").fill("20");
  await settings.getByRole("button", { name: "Guardar" }).click();
  await expect(row(settings, name)).toContainText("ganas $17.00");
  await settings.getByRole("button", { name: `Recibí ${name}` }).click();
  await settings.getByLabel("¿Cuánto llegó? (piezas)").fill("2");
  await settings.getByRole("button", { name: "Anotar" }).click();
  await expect(row(settings, name)).toContainText("Quedan 2");

  // Other tests sell too: compare with what the week had before this sale.
  const profit = settings.locator("#in-profit");
  const cents = async () =>
    Math.round(Number((await profit.textContent())?.replace(/[^0-9.]/g, "") || 0) * 100);
  await settings.getByRole("button", { name: "Análisis", exact: true }).click();
  await expect(settings.getByRole("button", { name: "7 días" })).toHaveAttribute(
    "aria-pressed",
    "true",
  );
  await expect(profit).not.toBeEmpty();
  const before = await cents();

  const register = await openTeamScreen(page, "caja");
  await register.getByLabel("Buscar producto").fill(name);
  await register.getByRole("button", { name: `Agregar ${name}` }).click();
  await register.getByRole("button", { name: `Agregar uno de ${name}` }).click();
  await register.getByRole("button", { name: "Cobrar $74.00" }).click();
  await payAsTeam(page);

  await expect(async () => {
    await settings.getByRole("button", { name: "Corte del día" }).click();
    await settings.getByRole("button", { name: "Análisis", exact: true }).click();
    await expect(profit).not.toBeEmpty();
    expect(await cents()).toBe(before + 3400);
  }).toPass({ timeout: 15_000 });
  await expect(settings.getByText(/^Tu mejor día: /)).toBeVisible();
  // Both pieces sold: none left, and a week at that pace needs one more.
  await expect(
    settings
      .getByRole("list", { name: "Cuándo se acaba" })
      .getByRole("listitem")
      .filter({ hasText: name }),
  ).toContainText(/Ya no hay.*Pide 1 pieza/);
  // The sale just paid lights its weekday and hour: touching it says what it sold.
  await expect(
    settings.getByText(/^Lo más fuerte: los \S+ de \d+ [ap]m a \d+ [ap]m, \$/),
  ).toBeVisible();
  const heat = settings.getByRole("group", { name: "Ventas por día de la semana y hora" });
  await heat.getByRole("button").first().click();
  await expect(heat.getByRole("button").first()).toHaveAttribute("aria-pressed", "true");
  // Today is the last bar: touching it says what it sold.
  await settings
    .getByRole("group", { name: "Ventas por día", exact: true })
    .getByRole("button")
    .last()
    .click();
  await expect(settings.locator("#in-trend-detail")).toHaveText(/: \$[\d,.]+, \d+ ventas?$/);
  await settings.getByRole("button", { name: "30 días" }).click();
  await expect(
    settings.getByRole("group", { name: "Ventas por día", exact: true }).getByRole("button"),
  ).toHaveCount(30);
  // A season is too long to touch day by day: it goes by week, the last one ending today.
  await settings.getByRole("button", { name: "90 días" }).click();
  await expect(
    settings.getByRole("group", { name: "Ventas por semana" }).getByRole("button"),
  ).toHaveCount(13);
});

test("both screens fit a phone, a tablet and a computer", async ({ page }) => {
  await openMerchantScreen(page, "caja");
  await expectFits(page, "Tus productos");
  // expectFits left the owner's screen open without its frame: the insights tab must fit too.
  await page.getByRole("button", { name: "Análisis", exact: true }).click();
  await expect(page.getByText("Solo cuenta lo cobrado con SALE.")).toBeVisible();
  for (const width of [320, 360, 820, 1280, 1440]) {
    await page.setViewportSize({ width, height: 800 });
    const content = await page.evaluate(() => document.documentElement.scrollWidth);
    expect(content, `Análisis a ${width} px`).toBeLessThanOrEqual(width);
  }
  await openTeamScreen(page, "caja");
  await expectFits(page, "Toca un producto para agregarlo.");
});
