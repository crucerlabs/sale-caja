# Decisiones de revisión: feat/caja

## Ronda 1 (hito 1): corregido

- `ready()` no se mandaba después de un reintento exitoso → se manda una vez al final de `load()`.
- Producto quitado mientras la caja está abierta → `ErrCatalogChanged` (409, mensaje corto); la pantalla recarga y quita los renglones que ya no existen. Prueba + e2e. (Uno con precio cambiado se propone con el precio de hoy; SALE Cobros enseña el monto real.)
- Mensaje 400 largo con "$50000" → mensaje corto, montos con formato "$50,000".
- Límites duplicados en settings.html → se pasan con `Render`.
- Mapa de CLAUDE.md y README apuntando a Propina → apuntan a `internal/caja` y `e2e/caja.spec.ts`.
- `price()` leía todo el catálogo → lee solo los ids de la cuenta (`= ANY`).
- Índice sin uso `sales_install` → quitado.
- Ajustes: formulario fuera de pantalla al "Cambiar", "Guardado." que se quedaba, error fuera de pantalla al "Quitar", búsqueda sin texto de "sin resultados" → corregidos.
- `openMerchantScreen` solo servía para módulos de equipo → espera QR o equipo.

## Ronda 2 (hito 1): limpia

## Ronda 1 (hito 2): corregido

- Desbordamiento: `amount_cents` enorme en 8 renglones por peso daba la vuelta al total y llegaba a SALE → `byWeightLine` acota gramos y pesos antes de multiplicar. Prueba con 8 renglones.
- `priceLine` mezclaba despacho y reglas por pieza → `byUnitLine`.
- `roundDiv` con caso negativo acoplado → ya no hace falta.
- La pista de gramos repetía el redondeo → usa `lineCents`.
- Teclado decimal en modo gramos → numérico; modo pesos sin máximo → máximo de 50 kg al precio del producto.
- Mensaje 400 de 110 caracteres → "Revisa la cuenta: hasta 50 renglones y $50,000 en total."

## Ronda 2 (hito 2): limpia (un hallazgo menor descartado)

## Ronda 1 (hito 3): corregido

- Formulario de existencias abierto mientras el dueño cambia el producto de pieza a kilo → convertía con la unidad vieja (×1000). Se cierra al guardar ese producto.
- Renglones del catálogo con 4 botones en el celular → el nombre va en su propio renglón (`flex-wrap`).
- "Contar" con existencias negativas venía lleno con el negativo y el navegador lo bloqueaba → campo vacío.
- "Revisar: faltan N" no decía qué pasó → "Revisar: se vendieron N más de lo contado".
- Cantidades fuera de rango respondían con el mensaje de nombre y precio → `ErrInvalidStock` con su texto; `max` en los campos.
- Cambiar de pieza a kilo borraba lo contado sin avisar → aviso en el formulario.
- `takeFromStock`: parámetro `sale` tapaba el paquete → `saleID`; lectura de la venta sin `install_id` → con filtro.

## Ronda 1 (hito 3): descartado o decidido

- `Product` y `TeamProduct` repiten campos: se dejan separados a propósito; la pública no puede ganar un campo por accidente.
- Saltar al formulario de existencias desde un renglón lejano: aceptable por ahora.
- "Por acabarse" repite productos de "Tus productos": se queda como lista de pendientes (criterio de Claude; el usuario pidió no preguntar).
- ⚠ sin leyenda en la caja: el aria-label dice "por acabarse"; se deja así.
- Un pago tardío después de "Contar" descuenta del conteo nuevo: SALE no permite saber a qué conteo pertenece.

## Ronda 2 (hito 3): un texto con el límite de piezas equivocado, corregido. Limpia.

## Descartado (no volver a reportar)

- La cuenta no se limpia después de `sale:proposal`: SALE Cobros navega a `/cobrar/:id` con replace, el marco desaparece.
- 2,001 productos por dos altas simultáneas: inofensivo, sin dinero ni datos de otro comercio.
- El formulario de edición se queda en un producto quitado en otro lado tras un 404: se limita solo, "Cancelar" sale.
- `openCustomerScreen` / `pay` / `waitForModule` sin uso en `e2e/sale.ts`: se conservan para no alejarse de la plantilla.
- La `00002_propina` de la plantilla ya aplicada en una base local: fricción de la plantilla (en `notas-plantilla.md`), no un defecto de este código.

- (Hito 2) Con el formulario de peso abierto, un 409 por otro renglón deja `weighing` viejo: se corrige solo con otro 409.
- (Hito 2) "Varios" y el formato kg/g viven en Go y en JS: un desfase solo cambia texto, no dinero.

- (Hito 2) Producto de más de $1,000/kg: un renglón puede pasar de $50,000 y el 400 no dice cuál. Irreal en abarrotes.

## Decisiones tomadas

- Quitar un producto pide dos toques ("¿Seguro? Toca otra vez"): el usuario lo dejó a criterio de Claude.
- La búsqueda no se limpia al tocar un producto: criterio de Claude, para agregar varios parecidos seguidos.
