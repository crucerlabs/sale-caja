# Caja: un módulo de SALE para tiendas de abarrotes

Quien atiende arma la cuenta tocando los productos de la tienda, por pieza o por peso, y la cobra con [SALE](https://github.com/sale-mx/sale-modulo) (CoDi). El dueño lleva sus existencias y ve qué se está acabando.

Es un módulo hecho por un desarrollador externo a partir de la [plantilla de módulos de SALE](https://github.com/sale-mx/sale-modulo). **Nunca cobra:** propone el monto y SALE manda el cobro al banco de quien paga.

## Qué hace

**En SALE Cobros (quien atiende):**

- Busca y toca productos. Los favoritos salen primero.
- **Por pieza:** cada toque suma una. Del 1 al 999 por renglón.
- **Por peso:** ¼ kg, ½ kg o 1 kg con un toque, o lo que pidan **en gramos** ("250 g de jamón") o **en pesos** ("dame 30 pesos de queso"). Te dice cuánto es en la otra medida.
- **Varios:** un importe libre para lo que no está en el catálogo, hasta $10,000.
- **Cobrar** manda a SALE la cuenta con un concepto corto: "2 Coca, 250 g Jamón, Varios".
- Un ⚠ marca lo que se está acabando. Nunca enseña cuántos quedan: esa pantalla la puede abrir cualquiera que atienda.

**En SALE Negocio (el dueño):**

- Agrega, cambia y quita productos: nombre, precio por pieza o por kilo, favorito.
- **Existencias, si quiere:** "Recibí" suma lo que llegó; "Contar" anota lo que hay en el anaquel o deja de contarlo.
- "Avísame cuando queden…" y una lista **Por acabarse**.
- Si se vendió más de lo contado, lo marca como **Revisar** para que lo cuente otra vez.

## Cómo cuenta y cobra

- El total lo calcula el servidor con sus propios precios, en centavos. El navegador solo enseña.
- Las existencias bajan **solo cuando SALE confirma el pago** (`payment.paid`), una vez por venta, en la misma transacción del evento.
- Solo cuenta lo que se cobra con SALE. Lo que se vende en efectivo no pasa por aquí: corrígelo con "Contar".
- Límites por cuenta: 50 renglones y $50,000. Por peso: de 1 g a 50 kg por renglón.
- No guarda nada de quien paga: ni celular, ni nombre, ni `payer_ref`.

## Correrlo en tu computadora

Necesitas [Docker](https://www.docker.com), [Go 1.27](https://go.dev), [Node 24](https://nodejs.org), [pnpm](https://pnpm.io), `make` y `bash` (en Windows, Git Bash).

```sh
cd e2e && pnpm install && pnpm exec playwright install chromium && cd ..
make dev
```

Abre **http://localhost:8780**: es SALE completo, con banco y dinero de mentira. Entra como comercio, configura Caja en **Módulos** y cobra desde **Cobrar**.

| Comando         | Para qué                                     |
| --------------- | -------------------------------------------- |
| `make check`    | Formato y errores comunes                    |
| `make test`     | Pruebas del servidor                         |
| `make conforme` | Revisa el contrato, con `make dev` corriendo |
| `make e2e`      | Cuentas y pagos completos en un navegador    |
| `make audit`    | Vulnerabilidades en dependencias             |

## Dónde está cada cosa

| Dónde                      | Qué                                                            |
| -------------------------- | -------------------------------------------------------------- |
| `sale.module.json`         | La ficha: pantallas, eventos, qué guarda y quién responde      |
| `internal/caja/catalog.go` | Productos y existencias                                        |
| `internal/caja/sales.go`   | Precio de cada cuenta, propuesta a SALE y descuento al pagarse |
| `internal/caja/http.go`    | Rutas                                                          |
| `internal/caja/screens/`   | La caja (`register`) y los ajustes del dueño (`settings`)      |
| `migrations/`              | Tablas                                                         |
| `e2e/caja.spec.ts`         | Pruebas de punta a punta contra SALE                           |
| `kit/`                     | Contrato y piezas de la plantilla de SALE. No se edita         |

## Publicarlo

1. Que pasen `make check`, `make test`, `make e2e` y `make audit`.
2. Sube el `Dockerfile` a un servidor con https y PostgreSQL 18 o más nuevo. Antes de cada versión corre `/server migrate`.
3. Configura las variables de [dev/env.sh](dev/env.sh) con los valores reales. El secreto lo da SALE y nunca va en el repositorio.
4. Pide el alta a SALE (por ahora, solo por invitación).

## Licencia

[MIT](LICENSE). Basado en la plantilla de módulos de SALE (MIT). SALE es de sus dueños; este módulo no está afiliado a SALE.
