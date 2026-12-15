<img src="docs/capturas/portada.png" width="100%" alt="Caja. Un módulo para SALE, abarrotes: el punto de venta de la tiendita. Al lado, la caja con productos en mosaicos y el corte del día.">

# Caja

**[Cómo se usa](#cómo-se-usa)** · **[El dueño](#lo-que-ve-el-dueño)** · **[Cómo cuenta](#cómo-cuenta-y-cobra)** · **[Pruébalo](#pruébalo)** · **[Con Claude](#cámbialo-con-claude)** · **[Comandos](#comandos)** · **[Publicar](#para-publicarlo)**

[SALE](https://github.com/sale-mx/sale-modulo) cobra con CoDi en México: tu cliente acepta el cobro en la app de su banco, sin tarjeta ni terminal.
**Caja** es el punto de venta de la tiendita dentro de SALE: quien atiende arma la cuenta tocando o escaneando los productos, por pieza o por peso, y SALE la cobra. El dueño arma su catálogo en un minuto, lleva sus existencias y ve el corte del día.

No es otra app: vive en **SALE Cobros** (quien atiende) y en **SALE Negocio** (el dueño). Nunca cobra ni guarda nada de quien paga.

<img src="docs/capturas/pasos.png" width="100%" alt="1. Tocas los productos. 2. SALE manda el cobro. 3. Bajan tus existencias.">

## Cómo se usa

<p align="center">
  <img src="docs/capturas/caja.png" width="30%" alt="La caja: productos favoritos en mosaicos con su precio, cuántos van en la cuenta y una etiqueta Por acabarse en la leche. Abajo, el botón Cobrar $101.00.">
  &nbsp;
  <img src="docs/capturas/pesar.png" width="30%" alt="Pesar queso panela a $160 el kilo: botones de un cuarto, medio y un kilo, o 30 pesos, que son unos 188 gramos.">
  &nbsp;
  <img src="docs/capturas/cuenta.png" width="30%" alt="La cuenta como ticket: 2 Coca-Cola $44, 4 bolillos $12 y 250 g de jamón de pavo $45.">
</p>

1. En **SALE Cobros**, toca **Cobrar → Cobrar un monto → Caja**.
2. Toca los productos, búscalos por nombre o **escanéalos** con un lector de código de barras USB o Bluetooth.
   - **Por pieza:** cada toque suma una; con − y + corriges.
   - **Por peso:** ¼, ½ o 1 kg de un toque, o lo que pidan **en gramos** ("250 de jamón") o **en pesos** ("30 pesos de queso").
   - **+ Varios:** un importe libre para lo que no está en el catálogo.
3. Toca **Cobrar**. SALE le manda el cobro al banco del cliente y te avisa cuando pagó.

La burbuja negra dice cuántos llevas y **Por acabarse** avisa qué resurtir. Quien atiende nunca ve cuántos quedan.

### En cualquier pantalla

Del celular a la computadora del mostrador: en una pantalla ancha, la cuenta queda al lado de los productos.

<img src="docs/capturas/computadora.png" width="100%" alt="La caja en una computadora: los productos en cinco columnas a la izquierda y, a la derecha, la cuenta con Coca-Cola, 2 bolillos y leche, y el botón Cobrar $57.00.">

## Lo que ve el dueño

<p align="center">
  <img src="docs/capturas/corte.png" width="30%" alt="Corte del día de hoy: vendiste $264, 3 ventas, promedio $88. Lo más vendido: Coca-Cola 600 ml, 5 piezas, $110; leche, jamón, queso y bolillo.">
  &nbsp;
  <img src="docs/capturas/analisis.png" width="30%" alt="Análisis de 7 días: vendiste, ventas, promedio y ganancia comparados con los 7 días anteriores; ventas por día en barras; días y horas fuertes en un mapa de calor; y cuándo se acaba cada producto con cuánto pedir.">
  &nbsp;
  <img src="docs/capturas/ajustes.png" width="30%" alt="Tus productos: un recuadro Por acabarse con leche y huevo, y cada producto con su precio, sus existencias en una etiqueta verde y los botones Recibí, Contar, Cambiar y Quitar.">
</p>

| Qué                | Cómo                                                                                                                                                                          |
| ------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Corte del día**  | Cuánto vendiste, cuántas ventas, el promedio, lo más vendido y las ventas por hora. Con las flechas ves días anteriores                                                       |
| **Análisis**       | Elige 7, 30 o 90 días y compáralos con los anteriores: ventas por día, tus días y horas fuertes, tu ganancia y cuándo se acaba cada producto, con cuánto pedir para la semana |
| **Agregar varios** | Palomea lo que vendes de más de 50 productos comunes y ponle tu precio, o sube tu lista de Excel o Google Sheets como CSV                                                     |
| **Cada producto**  | Precio por pieza o por kilo, favorito y, si quieres, código de barras y **cuánto te cuesta**, para ver tu ganancia. Quien atiende no ve el costo                              |
| **Existencias**    | Opcionales. **Recibí** suma lo que llegó y **Contar** anota lo que hay. Lo que no cuentes se vende igual                                                                      |
| **Por acabarse**   | Pon "Avísame cuando queden…" y el producto sube a tu lista y se marca en la caja                                                                                              |

La lista solo necesita **nombre** y **precio**; si quieres, también **forma** (pieza o kilo), **código**, **existencias** y **costo**. Se guarda toda o nada: si un renglón está mal, te dice cuál.

```csv
nombre,precio,forma,código,existencias,costo
Refresco 600 ml,22,pieza,7501234567895,48,15.50
Queso panela,160,kilo,,2.5,115
```

<p align="center">
  <img src="docs/capturas/agregar-varios.png" width="30%" alt="Agregar varios: productos comunes por categoría, cada uno con una casilla y su precio, y el botón Guardar 2 productos.">
  &nbsp;
  <img src="docs/capturas/recibir.png" width="30%" alt="Recibir mercancía: debajo de Coca-Cola 600 ml se abre ¿Cuánto llegó? con 24 piezas y el botón Anotar.">
</p>

## Cómo cuenta y cobra

- **El precio lo pone el servidor**, con tus precios del momento y en centavos. La pantalla solo enseña.
- **Las existencias bajan cuando SALE confirma el pago**, una sola vez por venta. Una cuenta que nadie pagó no descuenta nada.
- **Solo cuenta lo que se cobra con SALE.** Lo que vendes en efectivo, corrígelo con **Contar**.
- **Límites por cuenta:** 50 renglones y $50,000. Por peso, de 1 g a 50 kg. Varios, hasta $10,000.
- **La ganancia** cuenta solo lo vendido con costo, y usa el costo del día de la venta: si cambias un costo, lo pasado no cambia.
- **Cuándo se acaba** va con lo vendido en las últimas 4 semanas, y solo enseña productos que cuentas.
- **El corte** suma solo las cuentas pagadas, de medianoche a medianoche, hora del centro de México.
- **Qué guarda:** productos, precios, códigos, existencias y cada venta con la hora del pago. Nada de quien paga.

> [!NOTE]
> Con una cuenta de prueba de SALE se cobra $0.01, pero el corte enseña el total real de cada cuenta.

## Pruébalo

Necesitas [Docker](https://www.docker.com), [Go 1.27](https://go.dev), [Node 24](https://nodejs.org), [pnpm](https://pnpm.io), `make` y `bash` (en Windows, Git Bash).

1. Clona este repositorio.
2. Instala las pruebas: `cd e2e && pnpm install && pnpm exec playwright install chromium && cd ..`
3. Corre `make dev`.

Es SALE completo en tu computadora, con banco y dinero de mentira. En **http://localhost:8781/comercio** entra con `dueno@ejemplo.mx` y `desarrollo`: ahí están **SALE Cobros** (Cobrar → Cobrar un monto → Caja) y **SALE Negocio** (`/panel`, Módulos → Caja). En el tablero, **http://localhost:8780**, aceptas el cobro como si fueras el banco y ves cada evento que recibe el módulo.

## Cámbialo con Claude

Caja trae las mismas skills que la [plantilla](https://github.com/sale-mx/sale-modulo): revisan si se puede, lo planean, lo construyen con pruebas y lo revisan. Abre [Claude Code](https://claude.com/claude-code) en esta carpeta y pega:

```text
Lee README.md, CLAUDE.md y kit/contract/capabilities.md, y trabaja como dicen.

Lo que quiero en Caja: [describe el cambio con tus palabras]
```

| Dónde                    | Qué                                                                                                               |
| ------------------------ | ----------------------------------------------------------------------------------------------------------------- |
| `sale.module.json`       | La ficha: nombre, ícono, pantallas y cómo la buscan los comercios                                                 |
| `icon.png`               | El ícono que SALE pone arriba de la pantalla y en los comprobantes                                                |
| `internal/caja/`         | Catálogo, listas, corte, ventas y rutas, cada uno con sus pruebas                                                 |
| `internal/caja/screens/` | La caja (`register`) y el dueño (`settings`, `starter`, `day`)                                                    |
| `migrations/`            | Sus tablas                                                                                                        |
| `e2e/`                   | Pruebas de punta a punta contra SALE, y las imágenes de este README                                               |
| `kit/`                   | El contrato y las piezas de la plantilla. Empieza por [lo que se puede y lo que no](kit/contract/capabilities.md) |

## Comandos

| Comando         | Para qué                                                                             |
| --------------- | ------------------------------------------------------------------------------------ |
| `make dev`      | Levanta SALE y Caja. `Ctrl+C` y otra vez `make run` para ver tus cambios             |
| `make check`    | Formato y errores comunes                                                            |
| `make test`     | Pruebas del servidor                                                                 |
| `make conforme` | Revisa el contrato, con `make dev` corriendo                                         |
| `make e2e`      | Cuentas y pagos completos en un navegador                                            |
| `make audit`    | Vulnerabilidades en dependencias                                                     |
| `make capturas` | Vuelve a tomar las imágenes de este README. Borra el catálogo y las ventas de prueba |
| `make registro` | Registra el módulo ya publicado con la llave que te dio SALE                         |
| `make publicar` | Publica en Google Cloud con `infra/produccion.env`. La primera vez crea todo         |
| `make secreto`  | Guarda en Google Cloud el secreto que te contestó `make registro`                    |
| `make kit`      | Trae la última versión del kit                                                       |
| `make stop`     | Apaga SALE y olvida los datos de prueba                                              |

## Siempre al día

Cada día, la acción **actualizar** busca una versión nueva del kit y de SALE. Si las pruebas pasan, la guarda en `main`. Si no pasan, no cambia nada y GitHub avisa.

> [!IMPORTANT]
> Por eso **no se edita `kit/`**: se reemplaza completo.

## Para publicarlo

1. Que pasen `make check`, `make test`, `make e2e` y `make audit`.
2. Prepara dónde publicarlo: el `Dockerfile`, con https y PostgreSQL 18 o más nuevo. Antes de cada versión corre `/server migrate`.
3. La ficha ya trae lo que ve el comercio: [`icon.png`](icon.png), la página del módulo, las palabras con las que lo buscan y el giro (tiendas).
4. Pide una **llave de registro** a [sale@crucerlabs.com](mailto:sale@crucerlabs.com). Sirve para un módulo, una vez, y vence a los 30 días. Con ella te da la dirección de SALE (`SALE_CORE_URL`) y la de sus tres apps (`SALE_ORIGIN`, `SALE_COBROS_ORIGIN`, `SALE_NEGOCIO_ORIGIN`). Dile cuál es tu negocio en SALE: es el que podrá probarlo.
5. Publícalo con las variables de [dev/env.sh](dev/env.sh) y los valores reales, salvo `SALE_MODULE_SECRET`: ahí pon un secreto provisional tuyo (`echo "whsec_$(openssl rand -base64 32)"`), nunca el de `dev/env.sh`, que es público.
6. Corre `make registro SALE=<SALE_CORE_URL> DIRECCION=<la de tu módulo>` y pega la llave: te contesta el **secreto** una sola vez.
7. Cambia el provisional por ese secreto en tu servidor. **Nunca lo pongas en el repositorio.**

### En Render, sin instalar nada

[`render.yaml`](render.yaml) ya describe el servidor y la base (PostgreSQL 18), en el **plan gratis**: sirve para probarlo tú. Se duerme a los 15 minutos sin uso y tarda cerca de un minuto en despertar, y la base se borra a los 30 días. Antes de que lo use una tienda, pasa los dos a planes de paga (unos 13 dólares al mes): el archivo dice cómo.

1. En [Render](https://dashboard.render.com): **New → Blueprint**, conecta tu GitHub y elige este repositorio.
2. Te pide las cuatro direcciones que te dio SALE. Ponlas y dale **Deploy**. Al terminar, copia la dirección de `caja` (algo como `https://caja-xxxx.onrender.com`).
3. En tu terminal: `make registro SALE=<SALE_CORE_URL> DIRECCION=<la dirección de caja>` y pega la llave.
4. En Render, `caja` → **Environment**: cambia `SALE_MODULE_SECRET` por el secreto que te contestó y guarda. Se reinicia solo.

Cada `git push` a `main` publica una versión nueva.

### En Google Cloud, con un comando

Los pasos 2, 5 y 7 ya están hechos en [`infra/publicar.sh`](infra/publicar.sh): Cloud Run para el servidor, con https; Cloud SQL con PostgreSQL 18 para los datos, y Secret Manager para las contraseñas. Es lo mismo que usa SALE. La base más chica cuesta unos 10 dólares al mes; Cloud Run, casi nada con el tráfico de una tienda.

1. Instala [gcloud](https://cloud.google.com/sdk/docs/install) y entra con `gcloud auth login`. Necesitas un proyecto con facturación activa.
2. Copia `infra/produccion.env.example` como `infra/produccion.env` y pon el ID del proyecto y las cuatro direcciones que te dio SALE.
3. `make publicar`. La primera vez crea todo (la base tarda unos 10 minutos) y al final te dice la dirección de Caja.
4. `make registro SALE=<SALE_CORE_URL> DIRECCION=<la dirección de Caja>` y pega la llave.
5. `make secreto` y pega el secreto que te contestó. Caja se reinicia con él.

Para cada versión nueva, solo `make publicar`: migra la base antes de cambiar el servidor.

Entra como **No verificado**: solo lo ve tu negocio hasta que SALE revisa el código, los datos que guarda y los servicios que usa. Solo aprueba módulos que cumplen [lo que permite la ley](kit/contract/legal.md): Caja no sugiere tabaco ni alcohol, y lo que el dueño venda en su tienda le toca a él. Si después cambias la ficha (nombre, ícono, pantallas o eventos), pide a SALE que la apruebe y no quites rutas mientras tanto: todo está en [Cambiar la ficha](kit/contract/README.md#cambiar-la-ficha).

> [!NOTE]
> Por ahora las llaves son solo por invitación.

## Licencia

[MIT](LICENSE). Hecho a partir de la [plantilla de módulos de SALE](https://github.com/sale-mx/sale-modulo) (MIT). Las imágenes de este README son de las pantallas de este módulo. SALE es de sus dueños; este módulo no está afiliado a SALE.
