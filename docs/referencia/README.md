# Caja como referencia para módulos nuevos

Caja es el primer módulo de SALE hecho como lo haría un desarrollador externo: desde la plantilla pública [`sale-mx/sale-modulo`](https://github.com/sale-mx/sale-modulo), en su propio repositorio, publicado en Google Cloud y registrado en SALE con una llave. **Ya se probó de punta a punta, en producción.** Esta carpeta junta lo que hace falta para que otra persona, o un agente, arranque el siguiente módulo sin repetir lo que ya costó aprender.

## La idea

Un módulo de SALE resuelve un problema concreto de un tipo de negocio **alrededor de un cobro con CoDi**:

- **Propone** cuánto se paga (la caja arma la cuenta, el cliente pide su mesa, el dueño cobra un abono).
- **Se entera** de lo pagado con `payment.paid` y hace lo suyo: descontar inventario, liquidar un apartado, cerrar una mesa.
- **Nunca cobra**, nunca pide datos personales de quien paga y vive en su propio servidor, con su propia base.
- Lo que hace distinto a cada módulo es **lo que el comercio gana**: Caja le quita al tendero la calculadora, el cuaderno del inventario y la adivinanza de qué pedir.

Lo que se puede y lo que no está en `kit/contract/capabilities.md`. Lo que la ley permite, en `kit/contract/legal.md`. Si no está ahí, no existe.

## Qué quedó comprobado con Caja

| Qué                                                       | Cómo se comprobó                                                                            |
| --------------------------------------------------------- | ------------------------------------------------------------------------------------------- |
| El flujo de la plantilla funciona de principio a fin      | `sale-viabilidad` → `dev-spec` → `dev-feature` → `dev-review` en rondas, un commit por hito |
| Pantalla de equipo (`team`) y del dueño (`merchant`)      | Pruebas e2e contra SALE local: cobrar, existencias, corte, análisis                         |
| `payment.paid` idempotente y en la transacción del evento | Pruebas de Go con eventos repetidos y tardíos                                               |
| La ficha cumple el contrato                               | `make conforme`: "Cumple el contrato."                                                      |
| Publicar en Google Cloud con un comando                   | `make publicar`: Cloud Run, Cloud SQL compartido, usuario por módulo                        |
| Registro en SALE de verdad                                | `make registro` + `make secreto`; el módulo entra "No verificado"                           |
| CI verde en GitHub                                        | Las mismas comprobaciones en cada push                                                      |

## Cómo arrancar un módulo nuevo

1. **Crea el repositorio desde la plantilla**, no desde Caja: `gh repo create <tu-usuario-u-organización>/sale-<id> --public --template sale-mx/sale-modulo --clone`. Así trae el kit y las skills al día.
2. **Lee la plantilla completa** (README, CLAUDE.md, `kit/contract/`, las skills) y luego este repositorio: Caja enseña cómo se ve cada pieza ya terminada.
3. **`sale-viabilidad`** con la idea. Confírmala contra `capabilities.md` y `legal.md`.
4. **`dev-spec`**: plan por hitos que se prueban solos. Mira [planes/caja.md](planes/caja.md) y [planes/analisis.md](planes/analisis.md) para el nivel de detalle esperado.
5. **`dev-feature`** hito por hito: prueba que falla, código mínimo, ordenar. Cada flujo completo con su e2e.
6. **`make check`, `make test`, `make conforme`, `make e2e`, `make audit`**: de verdad, no de palabra.
7. **`dev-review`** en rondas hasta que una quede limpia. Ejemplo de registro: [planes/revisiones-caja.md](planes/revisiones-caja.md).
8. **README con capturas** (`make capturas`), ficha completa, ícono propio, CI verde.
9. **Publicar**: copia `infra/` y los objetivos `publicar` y `secreto` del `Makefile` de Caja. La persona corre `make publicar`, `make registro` y `make secreto`; nunca se piden llaves ni secretos en el chat.

Antes de empezar, lee [fricciones.md](fricciones.md): son 27 tropiezos ya resueltos con la plantilla, Windows y Google Cloud.

## Qué copiar de Caja y dónde está

| Patrón                                                                    | Archivo                                                        |
| ------------------------------------------------------------------------- | -------------------------------------------------------------- |
| Total calculado en el servidor, en centavos y con límites                 | `internal/caja/sales.go`                                       |
| `payment.paid` idempotente que descuenta inventario                       | `internal/caja/sales.go` (`MarkPaid`)                          |
| Rutas privadas con `AsMerchant` y el `install_id` que devuelve            | `internal/caja/http.go`                                        |
| Importar una lista más grande que el límite de `ReadJSON`                 | `internal/caja/import.go`                                      |
| Fechas en hora de la tienda, calculadas en PostgreSQL                     | `internal/caja/day.go`, `internal/caja/insights.go`            |
| Pruebas de Go con base real y SALE falso                                  | `internal/caja/*_test.go`                                      |
| Pantallas sin estilos en línea, con pestañas y gráficas propias           | `internal/caja/screens/`                                       |
| Ayudantes e2e para la pantalla de equipo (`openTeamScreen`, `payAsTeam`)  | `e2e/sale.ts`, `e2e/caja.spec.ts`                              |
| Capturas y portada del README                                             | `e2e/capturas.spec.ts`, `e2e/portada.spec.ts`, `make capturas` |
| Publicar en Google Cloud, una base por módulo en una instancia compartida | `infra/publicar.sh`, `infra/produccion.env.example`            |
| README al estilo de la plantilla                                          | `README.md`                                                    |
| Licencia del autor más el aviso de la plantilla                           | `LICENSE`                                                      |

Copia los **patrones**, no el código de negocio: cada módulo tiene su propio problema.

## Ideas ya revisadas

Con lo aprendido en Caja se revisó la viabilidad de tres módulos más: **Apartados** (enganche y abonos desde el celular), **Órdenes de servicio** (lavandería, taller, reparaciones) y **Mesa** (cuenta compartida y dividida). Los tres se pueden; Mesa con cambios, porque la pantalla del cliente todavía no sabe qué QR se escaneó. Lo que le falta a SALE para todos:

1. Pasarle a la pantalla `customer` el QR que se escaneó.
2. Que el módulo pueda verificar el pase del equipo.
3. Avisos a quien paga ("ya está listo", "te toca abonar").
4. Devoluciones.

## Reglas que no cambian

- Ningún dato personal de quien paga. Se identifica con folio y código, nunca con nombre o teléfono.
- Solo `payment.paid` prueba un pago. Con cuenta de prueba SALE cobra $0.01: guarda tu total al proponer.
- Todo separado por `install_id`; lo privado pasa por `AsMerchant`.
- Lo que escriben las pantallas `customer` y `team` no se puede verificar: solo propone, espera a `payment.paid` o lo protege un código.
- No se edita `kit/`. Lo que falte se anota como petición a SALE, no se simula.
