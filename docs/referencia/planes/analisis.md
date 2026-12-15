# Análisis para el dueño

## Overview

El usuario: "¿No se podrían tener insights? Tipo gráficas y cosas así que ayuden al dueño."
Eligió (AskUserQuestion, 2026-12-14):

1. **Cuándo se acaba:** con el ritmo de venta, "La leche se acaba en unos 2 días", y qué resurtir y cuánto pedir para la semana. Solo productos con existencias contadas.
2. **Tendencia y comparación:** gráfica de ventas por día de los últimos 7, 30 o 90 días, comparada con el periodo anterior ("+12% vs. la semana pasada"), con ticket promedio y número de ventas.
3. **Días y horas fuertes:** mapa de calor por día de la semana y hora: "Tus sábados de 7 a 9 pm venden el doble".
4. **Ganancia con costo opcional:** un campo "Te cuesta" en cada producto. Con él se ve la ganancia del periodo y qué productos dejan más. Sin costo, ese producto no cuenta en la ganancia.
5. **Dónde:** pestaña nueva "Análisis": Productos · Corte del día · Análisis.

Descartado por el usuario por ahora: "productos que suben, bajan o no se venden".
El usuario pidió trabajar sin aprobación por hito ("dale hasta terminar").

## Feasibility

| Necesidad                        | ¿Se puede? | Cómo                                                    |
| -------------------------------- | ---------- | ------------------------------------------------------- |
| El dueño ve sus análisis         | Sí         | Pantalla `merchant`, con `AsMerchant` en cada solicitud |
| Ritmo de venta y cuándo se acaba | Sí         | Sus ventas pagadas y las existencias que ya lleva       |
| Tendencia y comparación          | Sí         | Sus ventas pagadas                                      |
| Días y horas fuertes             | Sí         | `paid_at` en hora del centro de México                  |
| Ganancia con costo opcional      | Sí         | Columna nueva en su base                                |
| Gráficas                         | Sí         | Dibujadas por el módulo, sin nada de otros sitios       |

Veredicto: se puede. Sin revisión extra de SALE; solo cambia `stores` (el costo), y ese cambio de ficha lo aprueba SALE.
Límite: solo cuenta lo cobrado con SALE; lo vendido en efectivo no aparece. La pantalla lo dice.

## Key Decisions

- **Costo copiado en la venta:** cada renglón vendido guarda `cost_cents` del momento, como ya guarda el precio. Cambiar el costo no cambia ganancias pasadas. Las ventas de antes del costo no cuentan en la ganancia.
- **Costo por la misma unidad que el precio:** por pieza o por kilo. Renglón por peso: `round(costo × gramos / 1000)`. "Varios" nunca tiene costo.
- **Ganancia honesta:** se enseña la ganancia de lo vendido con costo y de cuánto en ventas sale ("$820 de ganancia en $2,300 de ventas con costo"). Sin nada con costo, invita a ponerlo.
- **Quien atiende nunca ve el costo:** `TeamProduct` no lo lleva.
- **Periodo:** los últimos 7, 30 o 90 días contando hoy, en hora del centro de México. El anterior son los N días de antes. Por omisión, 7.
- **Ritmo de venta:** lo vendido en las últimas 4 semanas (28 días, fijo, sin importar el periodo elegido) entre 28. Días que quedan = existencias ÷ ritmo. Resurtir para 7 días: lo que falte para cubrir 7 días de ritmo; piezas redondeadas hacia arriba, kilos hacia arriba a 100 g. Solo productos activos con existencias contadas y alguna venta en 28 días; ordenados por días que quedan; hasta 20.
- **Mapa de calor:** semana de lunes a domingo; solo las horas que tuvieron ventas en el periodo (de la primera a la última), para que quepa en un teléfono. Un solo color de claro a oscuro. Arriba, en palabras, el momento más fuerte.
- **Gráficas en SVG hecho por el módulo:** atributos, sin estilos dentro del HTML (CSP `default-src 'self'`). Tocar una barra o celda dice su valor; cada gráfica trae su tabla para lectores de pantalla.
- **CSV:** columna opcional `costo` (alias `cuesta`, `costo unitario`).

## Implementation Details

- `migrations/00007_cost.sql`: `products.cost_cents bigint CHECK (cost_cents > 0)`, NULL = sin costo.
- `catalog.go`: `Product.CostCents *int64`, en `validProduct` con el mismo límite que el precio; `insertProduct`, `UpdateProduct`, lecturas. `TeamProduct` sin cambio.
- `sales.go`: `soldLine.CostCents int64 \`json:"cost_cents,omitempty"\``; `productsByID`lee el costo;`priceLine` lo calcula por renglón.
- `import.go`: columna `costo`.
- `insights.go`: `Insights(ctx, install, days)`, `days ∈ {7, 30, 90}` (otro → `ErrInvalidPeriod`).
  Responde `{days, from, to, sales, total_cents, average_cents, previous:{sales,total_cents,average_cents}, daily:[{date,sales,total_cents}] (todos los días, con ceros), profit:{cents, sales_cents, previous_cents}, heat:[{weekday 1-7,hour,sales,total_cents}], runout:[{product_id,name,kind,stock,per_day,days_left,restock}]}`.
- `http.go`: `GET /settings/insights?days=N`, `AsMerchant`.
- Pantallas: pestaña `#tab-insights`, `#insights-view`, `insights.js`; campo "Te cuesta" en el formulario; en la fila del producto, "Te cuesta $X · ganas $Y".
- `sale.module.json` `stores[0]`: "Productos, precios, costos, códigos de barras y existencias de cada comercio".

## Mockups

```
Productos | Corte del día | [Análisis]
[ 7 días ] [ 30 días ] [ 90 días ]
┌ Vendiste ──┐┌ Ventas ┐┌ Promedio ┐┌ Ganancia ─┐
│ $8,420     ││ 96     ││ $87.70   ││ $2,310    │
│ +12% vs.   ││ +5%    ││ +7%      ││ de $6,900 │
│ 7 anteriores││       ││          ││ con costo │
└────────────┘└────────┘└──────────┘└───────────┘
Ventas por día
 ▂ ▅ ▃ ▇ █ ▆ ▄     (tocar: "Sáb 13 dic · $1,520 · 18 ventas")
Días y horas fuertes
 "Tu mejor momento: sábado de 7 a 8 pm"
      7  8  9 … 21
 Lun  ░  ▒  ░    ░
 …
 Dom  ░  ▓  █    ▒
Cuándo se acaba            (ritmo de 4 semanas)
 Leche entera 1 L   Quedan 3 · ~1 día   Pide 18
 Huevo blanco       Quedan 0.8 kg · hoy Pide 4.5 kg
Solo cuenta lo cobrado con SALE.
```

Sin ventas en el periodo: "Todavía no hay ventas en estos días." Sin costos: tarjeta Ganancia dice "Pon cuánto te cuesta cada producto" (abre Productos).

## Milestones

### ✅ Milestone 1: Costo opcional por producto

- [x] Migración 00007 y `cost_cents` en catálogo, validación, alta, cambio, lista CSV
- [x] Copia del costo en cada renglón vendido
- [x] Formulario "Te cuesta" y "ganas" en la fila; quien atiende no lo ve
- [x] Pruebas Go: guarda/borra costo, valida límites, renglones con costo por pieza y peso, `TeamProduct` sin costo
      **Done when:** `make test` pasa con esas pruebas y `make e2e` crea un producto con costo.

### ✅ Milestone 2: Análisis: tendencia, comparación y ganancia

- [x] `Insights` con totales, anterior, días y ganancia; `GET /settings/insights`
- [x] Pestaña Análisis con selector, tarjetas y gráfica de barras
- [x] Pruebas Go (periodos, zona horaria, ganancia, otro comercio) y e2e (venta pagada aparece en Análisis)
      **Done when:** `make test` y `make e2e` pasan.

> Deviation: at 90 days the chart groups by week (13 bars), since 90 bars are too thin to touch on a phone.

### ✅ Milestone 3: Días y horas fuertes

- [x] `heat` en `Insights` y el mapa de calor con su frase
- [x] Pruebas Go del agrupado por día de la semana y hora
      **Done when:** `make test` y `make e2e` pasan.

### ✅ Milestone 4: Cuándo se acaba

- [x] `runout` en `Insights` y su lista
- [x] Pruebas Go: ritmo, días que quedan, resurtir por pieza y por kilo, sin existencias contadas no sale
- [x] README y capturas
      **Done when:** `make test`, `make e2e` y `make capturas` pasan.
