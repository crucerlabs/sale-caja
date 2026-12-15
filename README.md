# Caja

**El punto de venta de la tiendita, dentro de SALE.** Quien atiende arma la cuenta tocando los productos, por pieza o por peso, y la cobra con CoDi. El dueño lleva sus existencias y ve qué se está acabando.

<p align="center">
  <img src="docs/capturas/caja.png" width="30%" alt="La caja: productos favoritos en mosaicos con su precio, cuántos van en la cuenta y una etiqueta Por acabarse en la leche. Abajo, el botón Cobrar $101.00.">
  &nbsp;
  <img src="docs/capturas/pesar.png" width="30%" alt="Pesar queso panela a $160 el kilo: botones de un cuarto, medio y un kilo, o 30 pesos, que son unos 188 gramos.">
  &nbsp;
  <img src="docs/capturas/cuenta.png" width="30%" alt="La cuenta como ticket: 2 Coca-Cola $44, 4 bolillos $12 y 250 g de jamón de pavo $45.">
</p>

**[Qué es](#qué-es)** · **[Cómo se usa](#cómo-se-usa)** · **[El dueño](#lo-que-ve-el-dueño)** · **[Cómo cuenta y cobra](#cómo-cuenta-y-cobra)** · **[Correrlo](#correrlo-en-tu-computadora)** · **[Publicarlo](#publicarlo)**

## Qué es

[SALE](https://github.com/sale-mx/sale-modulo) cobra con CoDi en México: tu cliente acepta el cobro en la app de su banco, sin tarjeta ni terminal. Los **módulos** le agregan a SALE lo que cada negocio necesita.

**Caja** es un módulo para tiendas de abarrotes, misceláneas y cremerías. No es otra app: vive dentro de las que el comercio ya usa.

| Dónde                             | Quién         | Qué hace                                                 |
| --------------------------------- | ------------- | -------------------------------------------------------- |
| **SALE Cobros** → Cobrar → Caja   | Quien atiende | Arma la cuenta con los productos de la tienda y la cobra |
| **SALE Negocio** → Módulos → Caja | El dueño      | Da de alta productos y precios, y lleva las existencias  |

Caja **nunca cobra**: arma la cuenta y se la pasa a SALE, que manda el cobro al banco de tu cliente. Tampoco guarda nada de quien paga.

## Cómo se usa

1. En **SALE Cobros**, toca **Cobrar → Cobrar un monto → Caja**.
2. Toca los productos. Los favoritos salen primero; para los demás, búscalos por nombre.
   - **Por pieza:** cada toque suma una. Con − y + corriges la cantidad.
   - **Por peso:** ¼ kg, ½ kg o 1 kg con un toque, o lo que pidan **en gramos** ("250 de jamón") o **en pesos** ("dame 30 pesos de queso"). Te dice cuánto es en la otra medida.
   - **+ Varios:** un importe libre para lo que no está en el catálogo.
3. Toca **Cobrar**. SALE pide el celular del cliente y le manda el cobro a su banco.
4. Cuando el cliente acepta, SALE te avisa que ya pagaron y Caja descuenta lo vendido de las existencias.

En los mosaicos, la burbuja negra dice cuántos llevas en la cuenta y la etiqueta **Por acabarse** avisa qué hay que resurtir. Quien atiende nunca ve cuántos quedan: eso es solo para el dueño.

## Lo que ve el dueño

<p align="center">
  <img src="docs/capturas/ajustes.png" width="40%" alt="Tus productos: un recuadro Por acabarse con leche y huevo, y cada producto con su precio, sus existencias en una etiqueta verde y los botones Recibí, Contar, Cambiar y Quitar.">
  &nbsp;
  <img src="docs/capturas/recibir.png" width="40%" alt="Recibir mercancía: debajo de Coca-Cola 600 ml se abre ¿Cuánto llegó? con 24 piezas y el botón Anotar.">
</p>

- **Productos:** nombre, precio por pieza o por kilo y si es favorito.
- **Existencias, si quieres:** **Recibí** suma lo que llegó y **Contar** anota lo que hay en el anaquel. Lo que no cuentes se vende igual.
- **Avísame cuando queden…:** el producto pasa a **Por acabarse**, arriba de tu lista y en la caja.
- **Revisar:** si se vendió más de lo que contaste, te pide contarlo otra vez.

## Cómo cuenta y cobra

- **El precio lo pone el servidor**, con tus precios del momento y en centavos. La pantalla solo enseña.
- **Las existencias bajan cuando SALE confirma el pago**, una sola vez por venta. Una cuenta que nadie pagó no descuenta nada.
- **Solo cuenta lo que se cobra con SALE.** Lo que se vende en efectivo no pasa por aquí: corrígelo con **Contar**.
- **Límites por cuenta:** 50 renglones y $50,000. Por peso, de 1 g a 50 kg por renglón. Varios, hasta $10,000.
- **Qué guarda:** tus productos, precios y existencias, y cada venta con sus productos. Nada de quien paga: ni celular, ni nombre.

## Correrlo en tu computadora

Necesitas [Docker](https://www.docker.com), [Go 1.27](https://go.dev), [Node 24](https://nodejs.org), [pnpm](https://pnpm.io), `make` y `bash` (en Windows, Git Bash).

```sh
cd e2e && pnpm install && pnpm exec playwright install chromium && cd ..
make dev
```

Es SALE completo en tu computadora, con banco y dinero de mentira:

- **http://localhost:8781/comercio**: entra con `dueno@ejemplo.mx` y `desarrollo`. Ahí están **SALE Cobros** (Cobrar → Cobrar un monto → Caja) y **SALE Negocio** (`/panel`, Módulos → Caja).
- **http://localhost:8780**: el tablero. Ahí aceptas el cobro como si fueras el banco y ves cada evento que recibe el módulo.

| Comando         | Para qué                                                                 |
| --------------- | ------------------------------------------------------------------------ |
| `make check`    | Formato y errores comunes                                                |
| `make test`     | Pruebas del servidor                                                     |
| `make conforme` | Revisa el contrato, con `make dev` corriendo                             |
| `make e2e`      | Cuentas y pagos completos en un navegador                                |
| `make audit`    | Vulnerabilidades en dependencias                                         |
| `make capturas` | Vuelve a tomar las capturas de este README. Cambia el catálogo de prueba |

## Dónde está cada cosa

| Dónde                      | Qué                                                             |
| -------------------------- | --------------------------------------------------------------- |
| `sale.module.json`         | La ficha que ven los comercios: nombre, descripción, qué guarda |
| `internal/caja/catalog.go` | Productos y existencias                                         |
| `internal/caja/sales.go`   | Precio de cada cuenta, propuesta a SALE y descuento al pagarse  |
| `internal/caja/http.go`    | Rutas                                                           |
| `internal/caja/screens/`   | La caja (`register`) y los ajustes del dueño (`settings`)       |
| `migrations/`              | Tablas                                                          |
| `e2e/caja.spec.ts`         | Pruebas de punta a punta contra SALE                            |
| `e2e/capturas.spec.ts`     | Las capturas de este README                                     |
| `kit/`                     | Contrato y piezas de la plantilla de SALE. No se edita          |

## Publicarlo

1. Que pasen `make check`, `make test`, `make e2e` y `make audit`.
2. Sube el `Dockerfile` a un servidor con https y PostgreSQL 18 o más nuevo. Antes de cada versión corre `/server migrate`.
3. Configura las variables de [dev/env.sh](dev/env.sh) con los valores reales. El secreto lo da SALE y nunca va en el repositorio.
4. Pide el alta a SALE (por ahora, solo por invitación).

## Licencia

[MIT](LICENSE). Hecho a partir de la [plantilla de módulos de SALE](https://github.com/sale-mx/sale-modulo) (MIT). Las capturas son solo de las pantallas de este módulo. SALE es de sus dueños; este módulo no está afiliado a SALE.
