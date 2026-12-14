import { expect, test } from "@playwright/test";
import { openMerchantScreen, openTeamScreen, payAsTeam } from "./sale";

test("the owner adds a product and the counter sells it", async ({ page, browser }) => {
  // Earlier runs leave their products behind: a fresh name finds only this one.
  const name = `Coca ${Date.now()}`;
  const owner = await (await browser.newContext()).newPage();
  const settings = await openMerchantScreen(owner, "caja");
  await settings.getByLabel("Nombre").fill(name);
  await settings.getByLabel("Precio en pesos").fill("22");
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
    await settings.getByLabel("Precio en pesos").fill(price);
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
