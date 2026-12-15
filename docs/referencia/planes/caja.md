# Caja para tiendas de abarrotes

## Overview

Quien atiende el mostrador arma la cuenta tocando productos en SALE Cobros y le cobra al cliente con SALE. Pensado para la tiendita: productos por pieza, por peso (gramos o pesos) y un renglón de monto libre. Lleva inventario desde el inicio: descuenta lo vendido cuando el pago se confirma y avisa qué se está acabando, al dueño y a la caja.

Es el primer módulo de varios para abarrotes; además de servir a la tienda, valida el proceso de un desarrollador externo con la plantilla pública `sale-mx/sale-modulo`.

## Feasibility

| Necesidad                                            | ¿Se puede?                  | Cómo                                                                                                                                         |
| ---------------------------------------------------- | --------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| La caja arma la cuenta en SALE Cobros                | Sí                          | Pantalla `team` y una propuesta                                                                                                              |
| El dueño da de alta productos, precios y existencias | Sí                          | Pantalla `merchant`                                                                                                                          |
| Productos por peso y monto libre                     | Sí                          | El servidor calcula el total con sus precios; el monto va en centavos                                                                        |
| Saber que se pagó para descontar inventario          | Sí                          | Evento `payment.paid` (solo los que propuso el módulo)                                                                                       |
| Guardar catálogo, ventas e inventario                | Sí                          | En su base, separado por `install_id`                                                                                                        |
| Avisar que algo se acaba                             | Sí, dentro de sus pantallas | No hay notificaciones fuera del módulo                                                                                                       |
| Ritmo de una tienda                                  | Sí                          | 120 propuestas cada 10 minutos por quien cobra                                                                                               |
| El dueño vende desde su pantalla                     | No                          | El pase del dueño no propone (`TestUnPaseNoSirveParaLoOtro` en el core)                                                                      |
| La caja ve qué se acaba                              | Sí, pero público            | El pase de la caja solo propone; `/sessions` solo acepta el del dueño (`CheckAdmin`). Lo que ve la caja lo ve cualquiera con el `install_id` |
| Registrar ventas en efectivo                         | No                          | No hay forma de probar que quien lo pide es la caja: falta en SALE                                                                           |
| Contar ventas hechas fuera de la Caja                | No                          | Necesitaría `all_payments`, y aun así no sabría qué productos fueron                                                                         |
| Escanear códigos de barras con la cámara             | Sin verificar               | El marco limita permisos; fuera de esta versión                                                                                              |

**Veredicto:** se puede. No pide revisión especial: sin `all_payments`, sin `payer_purpose`, sin servicios ajenos.

## Key Decisions

- `id` del módulo: `caja`; nombre "Caja". Solo pantallas `team` y `merchant`: el cliente no arma nada (decisión del usuario).
- Tipos de producto: por pieza, por peso (precio por kilo) y monto libre "Varios" (decisión del usuario).
- Por peso se captura en gramos **o** en pesos; el servidor calcula el otro con el precio por kilo (decisión del usuario).
- Inventario desde el inicio (decisión del usuario). Se descuenta solo con `payment.paid` (decisión del usuario).
- Sin existencias se deja vender: queda en negativo y se marca para revisar (decisión del usuario).
- "Por acabarse" se ve en la pantalla del dueño y como marca en el botón del producto en la caja (decisión del usuario).
- Un repositorio por módulo en `Dev/sale/abarrotes/`, desde la plantilla pública (decisión del usuario).
- Se parte de Propina: se sustituye su código, su migración `00002` y su prueba; `00001` se queda.
- Código, identificadores y comentarios en inglés (regla del usuario); textos de pantalla en español de México, de tú (regla de la plantilla).

## Concerns & Decisions

- ⚠️ La pantalla de la caja no puede comprobar quién la ve. **Decisión:** la caja muestra solo una marca ⚠ sin cantidades; las cantidades solo en Ajustes.
- ⚠️ El inventario solo cuenta lo cobrado con SALE; el efectivo no se puede registrar de forma segura. **Decisión:** se acepta; el dueño corrige con "Contar". Queda anotado como hueco del contrato (verificar el pase de la caja) en `scratch/notas-plantilla.md`.

## Assumptions (confirmados por el usuario)

1. Solo el dueño edita catálogo, precios y existencias; la caja solo vende.
2. El inventario es opcional por producto: si el dueño no escribe existencias, ese producto no se cuenta. Muchas tienditas no cuentan todo.
3. Para encontrar rápido: el dueño marca **favoritos**, que salen primero como botones grandes; el resto se busca escribiendo.
4. Límites: hasta 50 renglones por cuenta, de 1 a 999 piezas, de 1 g a 50 kg, "Varios" hasta $10,000 y total hasta $50,000.
5. El concepto que ve el cliente se arma con lo vendido ("2 Coca 600, 250 g Jamón…"), recortado a 40 caracteres.
6. Existencias de productos por peso en gramos; el dueño las escribe en kilos.

## Implementation Details

**Manifest** (`sale.module.json`): `id: caja`, `screens: { team: "/team", merchant: "/settings" }`, `events: { path: "/events" }`, `stores`: "Productos, precios y existencias de cada comercio" y "Cada venta con sus productos y si se pagó, sin datos de quien pagó". `external_services: []`.

**Tables** (`migrations/00002_caja.sql`, todas con `install_id`):

- `products`: `id`, `install_id`, `name` (1–40), `kind` (`unit` | `weight`), `price_cents` (por pieza o por kilo, > 0), `favorite`, `active`, `stock` (bigint, nulo = no se cuenta; piezas o gramos), `low_stock_at` (nulo = sin aviso).
- `sales`: `id`, `install_id`, `lines` jsonb (copia de nombre, tipo, precio, cantidad o gramos e importe de cada renglón), `total_cents`, `created_at`, `payment_id` único, `paid_at`.

**Pricing (server only):**

- Pieza: `price_cents * quantity`.
- Peso en gramos: `round(price_cents * grams / 1000)`.
- Peso en pesos: se cobra exactamente lo escrito; `grams = round(amount_cents * 1000 / price_cents)` para el inventario.
- Varios: el importe escrito, sin producto ni inventario.

**Routes:**

- `GET /team`: pantalla de la caja (favoritos, búsqueda, cuenta). `GET /team/products?install_id=` da el catálogo activo (nombre, tipo, precio, favorito) y solo un booleano `low`: es público, nunca cantidades.
- `POST /sales`: recibe renglones, calcula, propone a SALE y guarda la venta (después de que SALE aceptó el pase, como Propina).
- `GET /settings`: pantalla del dueño. `GET/POST/PUT /settings/products…` con `AsMerchant`: alta, edición, baja, recibir mercancía (suma) y corregir conteo (fija).
- `POST /events`: `payment.paid` marca la venta pagada y descuenta existencias **en la misma transacción**; si la venta ya estaba pagada, no descuenta otra vez.

**Con cuenta de prueba:** SALE cobra $0.01, pero la venta guarda su total real y el inventario descuenta lo vendido.

## Mockups

```
Caja (SALE Cobros)                    Ajustes (SALE Negocio)
┌──────────────────────────────┐      ┌──────────────────────────────┐
│ Buscar producto… [        ]  │      │ Por acabarse                 │
│ ┌────────┐┌────────┐┌──────┐ │      │  Coca 600 ml    3 pzas  ⚠    │
│ │Coca 600││Tortilla││Huevo │ │      │  Jamón     -0.2 kg  Revisar  │
│ │ $22  ⚠ ││ $28/kg ││ $4   │ │      ├──────────────────────────────┤
│ └────────┘└────────┘└──────┘ │      │ Productos            [+ Nuevo]│
│ [ + Varios ]                 │      │  Coca 600 ml  $22  ★  12 pzas │
│ ──────────────────────────── │      │  Jamón     $180/kg  ★  1.2 kg │
│ 2 × Coca 600         $44.00  │      │  [Recibí mercancía] [Contar]  │
│ 250 g Jamón          $45.00  │      └──────────────────────────────┘
│ Varios               $10.00  │
│ [   Cobrar $99.00   ]        │      Por peso: [ 250 ] g  o  [ $30 ]
└──────────────────────────────┘
```

## Milestones

### ✅ Milestone 1: Vender por pieza, de punta a punta

- [x] Sustituir Propina por Caja: manifest, paquete `internal/caja`, migración `00002`, rutas en `cmd/server`.
- [x] Dueño: alta, edición, favorito y baja de productos por pieza. _(hasta 2,000 productos activos por comercio)_
- [x] Caja: favoritos, búsqueda, cantidades y total guía; propone con precios del servidor.
- [x] `payment.paid` marca la venta pagada; un evento repetido no hace nada.
- [x] Averiguar cómo abrir la pantalla `team` en SALE compilado y agregar el ayudante en `e2e/sale.ts` (hoy solo existen cliente y dueño). _(`openTeamScreen` y `payAsTeam`; un módulo solo de equipo no se liga al QR, así que se espera por `/api/merchant/qrs`)_
- [x] e2e: el dueño da de alta un producto, la caja lo vende y el pago se confirma.
      **Done when:** `make test` (precios del servidor; otro comercio no ve el catálogo; evento repetido) y `make e2e` pasan, y `make conforme` no marca nada.

### ✅ Milestone 2: Por peso y monto libre

- [x] Productos por peso con precio por kilo; captura en gramos o en pesos. _(migración `00003_weight`; una línea que no coincide con cómo se vende el producto responde 409 para que la caja recargue)_
- [x] Renglón "Varios" con importe libre. _(hasta $10,000)_
- [x] e2e: una cuenta con pieza, 250 g y "$30 de" un producto por peso y Varios cobra la suma correcta.
      **Done when:** `make test` cubre redondeos y límites, y `make e2e` pasa.

### ✅ Milestone 3: Inventario (más botones ¼ · ½ · 1 kg)

- [x] Existencias opcionales por producto, aviso "por acabarse" por producto.
- [x] Recibir mercancía (suma) y corregir conteo (fija), solo el dueño.
- [x] Descontar en `payment.paid`, en la misma transacción, una sola vez por pago; negativo permitido y marcado "Revisar".
- [x] Lista "Por acabarse" en Ajustes y marca ⚠ en la caja.
- [x] e2e: vender hasta bajar del aviso muestra la marca en la caja y la lista del dueño.
      **Done when:** `make test` (un cobro sin pagar no descuenta; evento repetido descuenta una vez; gramos de una venta en pesos) y `make e2e` pasan.

### ✅ Milestone 4: Revisión y notas para la plantilla

- [x] `dev-review` hasta que una ronda no deje nada.
- [x] `make audit` limpio.
- [x] Anotar en `scratch/notas-plantilla.md` (hoy `docs/referencia/fricciones.md`) cada fricción encontrada (Windows, pantalla `team` sin ayudante, etc.) para mejorar `sale-mx/sale-modulo`.
      **Done when:** las cuatro comprobaciones pasan y las notas están escritas.

## Segunda vuelta: lo que decide si la tienda la usa a diario

Pedido el 2026-12-14: "deja este primer módulo como ejemplo de lo que esperamos hacer".

| Pieza            | ¿Se puede? | Cómo                                                                                                                                                                 |
| ---------------- | ---------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Código de barras | ✅         | Lectores USB/Bluetooth escriben el código y dan Enter. La cámara no está disponible dentro del marco de SALE.                                                        |
| Catálogo inicial | ✅         | Lista de productos comunes y archivo CSV, todo en la pantalla del dueño (`AsMerchant`), validado y guardado de una vez en el servidor.                               |
| Corte del día    | ✅         | Ventas pagadas que ya guardamos; días en hora de la Ciudad de México calculados en PostgreSQL. Suma el total de cada cuenta (con cuenta de prueba SALE cobra $0.01). |

### Milestone 5: Código de barras ✅

- [x] Código opcional por producto (8 a 14 dígitos), único entre los productos activos del comercio.
- [x] En la caja, un código completo + Enter agrega el producto (por peso abre el formulario) y limpia la búsqueda.
- [x] e2e: el dueño pone un código y la caja agrega el producto al "escanearlo".

### Milestone 6: Catálogo inicial ✅

- [x] Alta de varios productos de una vez, todo o nada, sin repetir nombres que ya existen.
- [x] "Empezar con productos comunes": palomeas, pones precio y guardas.
- [x] Importar CSV: nombre, precio, pieza o kilo, código.
- [x] e2e: importar un CSV y elegir comunes deja los productos en la caja.

### Milestone 7: Corte del día ✅

- [x] Total, número de ventas, ticket promedio, lo más vendido y ventas por hora de un día; solo cuentas pagadas.
- [x] Pestañas "Productos" y "Corte del día" en los ajustes; días anteriores con flechas.
- [x] e2e: una venta pagada aparece en el corte de hoy.
