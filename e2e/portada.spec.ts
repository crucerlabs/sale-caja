// Draws the README cover and the three-steps strip from the module's own icon and screenshots.
// Runs with `make capturas`, after capturas.spec.ts has refreshed docs/capturas.
import { readFileSync } from "node:fs";
import { type Page, test } from "@playwright/test";

test.skip(!process.env.CAPTURAS, "Solo con make capturas");

const docs = "../docs/capturas";
const orange = "#c2410c";

const image = (path: string) => `data:image/png;base64,${readFileSync(path).toString("base64")}`;

const base = `
  * { box-sizing: border-box; margin: 0; }
  body { background: transparent; font-family: "Segoe UI", system-ui, sans-serif; color: #15110f; }
  .card { position: relative; overflow: hidden; border-radius: 36px; }
  .eyebrow { font-size: 22px; font-weight: 600; letter-spacing: 0.14em; text-transform: uppercase; }
  .big { font-weight: 800; letter-spacing: -0.045em; line-height: 1; }
  em { font-family: Georgia, "Times New Roman", serif; font-weight: 400; letter-spacing: -0.02em; }
`;

const cover = () => `
  <style>${base}
    .card { width: 1200px; height: 520px; border: 2px solid #e7e1dd; background: #fbfaf7; }
    .brand { position: absolute; top: 64px; left: 64px; display: flex; align-items: center; gap: 18px;
      font-size: 44px; font-weight: 800; letter-spacing: -0.04em; }
    .brand img { width: 64px; height: 64px; border-radius: 16px; }
    .eyebrow { position: absolute; top: 196px; left: 64px; color: ${orange}; font-size: 20px; }
    .big { position: absolute; top: 254px; left: 60px; font-size: 72px; }
    .big em { color: ${orange}; }
    .phone { position: absolute; width: 210px; border-radius: 26px; border: 2px solid #e7e1dd;
      box-shadow: 0 24px 48px rgb(21 17 15 / 16%); }
  </style>
  <div class="card">
    <div class="brand"><img src="${image("../icon.png")}" alt="">Caja</div>
    <p class="eyebrow">Un módulo para SALE · Abarrotes</p>
    <p class="big">El punto de venta<br>de la <em>tiendita.</em></p>
    <img class="phone" style="right: 276px; top: 56px" src="${image(`${docs}/caja.png`)}" alt="">
    <img class="phone" style="right: 44px; top: 132px" src="${image(`${docs}/corte.png`)}" alt="">
  </div>`;

const steps = () => `
  <style>${base}
    .card { display: grid; grid-template-columns: repeat(3, 1fr); gap: 40px; width: 1200px; height: 260px;
      padding: 56px 56px 0; background: ${orange}; color: #fff; }
    .big { margin-top: 18px; font-size: 52px; }
    .big em { color: #fed7aa; }
  </style>
  <div class="card">
    <div><p class="eyebrow">01 · Arma</p><p class="big">Tocas los <em>productos</em></p></div>
    <div><p class="eyebrow">02 · Cobra</p><p class="big">SALE manda el <em>cobro</em></p></div>
    <div><p class="eyebrow">03 · Descuenta</p><p class="big">Bajan tus <em>existencias</em></p></div>
  </div>`;

async function draw(page: Page, html: string, name: string) {
  await page.setContent(html);
  await page.locator(".card").screenshot({ path: `${docs}/${name}.png`, omitBackground: true });
}

test.use({ deviceScaleFactor: 2, viewport: { width: 1200, height: 520 } });

test("portada y pasos del README", async ({ page }) => {
  await draw(page, cover(), "portada");
  await draw(page, steps(), "pasos");
});
