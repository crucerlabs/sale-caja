import { expect, test } from "@playwright/test";
import { openMerchantScreen, openTeamScreen, payAsTeam } from "./sale";

test("the owner adds a product and the counter sells it", async ({ page, browser }) => {
  // Earlier runs leave their products behind: a fresh name finds only this one.
  const name = `Coca ${Date.now()}`;
  const owner = await (await browser.newContext()).newPage();
  const settings = await openMerchantScreen(owner, "caja");
  await settings.getByLabel("Nombre").fill(name);
  await settings.getByLabel("Precio por pieza, en pesos").fill("22");
  await settings.getByText("Favorito: sale primero en la caja").click();
  await settings.getByRole("button", { name: "Guardar" }).click();
  await expect(settings.getByText(`★ ${name} · $22.00`)).toBeVisible();

  const register = await openTeamScreen(page, "caja");
  await register.getByLabel("Buscar producto").fill(name);
  await register.getByRole("button", { name: `Agregar ${name}` }).click();
  await register.getByRole("button", { name: `Agregar uno de ${name}` }).click();
  await expect(register.getByText(`2 × ${name}`)).toBeVisible();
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
  for (const [name, price] of products) {
    await settings.getByLabel("Nombre").fill(name);
    await settings.getByLabel("Precio por pieza, en pesos").fill(price);
    await settings.getByRole("button", { name: "Guardar" }).click();
    await expect(settings.getByText(`${name} · $${price}.00`)).toBeVisible();
  }

  const register = await openTeamScreen(page, "caja");
  for (const name of [stays, goes]) {
    await register.getByLabel("Buscar producto").fill(name);
    await register.getByRole("button", { name: `Agregar ${name}` }).click();
  }
  await settings.getByRole("button", { name: `Quitar ${goes}` }).click();
  await expect(settings.getByText(`${goes} · $3.00`)).toBeVisible();
  await settings
    .getByRole("button", { name: `¿Seguro? Toca otra vez para quitar ${goes}` })
    .click();
  await expect(settings.getByText(goes)).toBeHidden();

  await register.getByRole("button", { name: "Cobrar $7.00" }).click();
  await expect(
    register.getByText("Cambiaron los productos. Revisa la cuenta y cobra otra vez."),
  ).toBeVisible();
  await expect(register.getByText(`1 × ${goes}`)).toBeHidden();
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
  const products: [string, "Por pieza" | "Por kilo", string, string][] = [
    [coca, "Por pieza", "Precio por pieza, en pesos", "22"],
    [jamon, "Por kilo", "Precio por kilo, en pesos", "180"],
    [queso, "Por kilo", "Precio por kilo, en pesos", "120"],
  ];
  for (const [name, kind, priceLabel, price] of products) {
    await settings.getByLabel("Nombre").fill(name);
    await settings.getByText(kind, { exact: true }).click();
    await settings.getByLabel(priceLabel).fill(price);
    await settings.getByRole("button", { name: "Guardar" }).click();
    await expect(settings.getByText(`${name} · $${price}.00`)).toBeVisible();
  }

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
  await settings.getByLabel("Nombre").fill(name);
  await settings.getByLabel("Precio por pieza, en pesos").fill("15");
  await settings.getByLabel("Avísame cuando queden (piezas)").fill("1");
  await settings.getByRole("button", { name: "Guardar" }).click();
  await settings.getByRole("button", { name: `Recibí ${name}` }).click();
  await settings.getByLabel("¿Cuánto llegó? (piezas)").fill("3");
  await settings.getByRole("button", { name: "Anotar" }).click();
  await expect(settings.getByText(`${name} · $15.00 · Quedan 3`)).toBeVisible();

  const register = await openTeamScreen(page, "caja");
  await register.getByLabel("Buscar producto").fill(name);
  await register.getByRole("button", { name: `Agregar ${name}`, exact: true }).click();
  await register.getByRole("button", { name: `Agregar uno de ${name}` }).click();
  await register.getByRole("button", { name: "Cobrar $30.00" }).click();
  await payAsTeam(page);

  // payment.paid reaches the module on its own: reopen until the stock shows it.
  await expect(async () => {
    const again = await openMerchantScreen(await ownerContext.newPage(), "caja");
    await expect(again.getByText(`⚠ ${name} · $15.00 · Quedan 1`)).toBeVisible({ timeout: 2_000 });
    await expect(
      again.getByRole("list", { name: "Por acabarse" }).getByText(`${name} · Quedan 1`),
    ).toBeVisible();
  }).toPass({ timeout: 30_000 });

  const counter = await openTeamScreen(await (await browser.newContext()).newPage(), "caja");
  await counter.getByLabel("Buscar producto").fill(name);
  await expect(
    counter.getByRole("button", { name: `Agregar ${name} (por acabarse)` }),
  ).toContainText(`⚠ ${name}`);
});
