<img src=".github/readme/portada.png" width="100%" alt="SALE. Módulos hechos por ti: dale algo más a cada pago.">

# Módulos para SALE

**[Empieza](#empieza)** · **[Con Claude](#hazlo-tuyo-con-claude)** · **[A mano](#o-hazlo-a-mano)** · **[Comandos](#comandos)** · **[Publicar](#para-publicarlo)** · **[El contrato](kit/contract/README.md)**

SALE es una forma de pagar con CoDi en México: escaneas un QR, aceptas en la app de tu banco y listo.
Un **módulo** le agrega algo a ese pago: un menú, propina, puntos, una rifa. Vive en tu servidor y se conecta a SALE por red.

Este repositorio trae todo para hacer el tuyo: un módulo de ejemplo que funciona (Propina), el contrato, piezas listas y **SALE completo en tu computadora**, con banco y dinero de mentira.

<img src=".github/readme/pasos.png" width="100%" alt="1. Tu módulo dice cuánto. 2. SALE manda el cobro. 3. SALE te avisa que ya pagaron.">

## Empieza

Necesitas [Docker](https://www.docker.com), [Go 1.27](https://go.dev), [Node 24](https://nodejs.org) y [pnpm](https://pnpm.io).

1. Crea tu repositorio con el botón **Use this template** y clónalo.
2. Instala las pruebas: `cd e2e && pnpm install && cd ..`
3. Corre `make dev` y abre **http://localhost:8780**.

En ese tablero pagas como cliente, aceptas el cobro como si fueras el banco, entras como comercio y ves cada evento que recibe tu módulo.

## Hazlo tuyo con Claude

<img src=".github/readme/claude.gif" width="100%" alt="Claude Code: tú lo dices, Claude lo hace. La mascota de Claude Code arma cuatro módulos en un celular: un menú, una reserva con anticipo, una tarjeta de sellos y una rifa.">

Copia este prompt, pégalo en [Claude Code](https://claude.com/claude-code) y cambia la última línea por tu idea:

```text
Ayúdame a crear un módulo para SALE a partir de esta plantilla:
https://github.com/sale-mx/sale-modulo

Si todavía no la tengo en esta carpeta, crea mi repositorio desde ella y clónalo.
Antes de empezar lee README.md, CLAUDE.md y kit/contract/capabilities.md, y trabaja como dicen.

Lo que quiero: [describe tu idea con tus palabras]
```

Primero te dice si se puede. Luego lo planea contigo, lo construye con pruebas y lo revisa.

## O hazlo a mano

| Dónde                 | Qué                                                                                  |
| --------------------- | ------------------------------------------------------------------------------------ |
| `sale.module.json`    | La ficha: nombre, pantallas, eventos y quién responde. **Cambia el `id`**            |
| `internal/propina/`   | El módulo de ejemplo. Sustitúyelo por el tuyo                                        |
| `migrations/`         | Sus tablas                                                                           |
| `e2e/propina.spec.ts` | Su prueba de punta a punta                                                           |
| `kit/contract/`       | El contrato. Empieza por [lo que se puede y lo que no](kit/contract/capabilities.md) |
| `kit/sale/`           | Piezas listas: firma, eventos, pantallas, estilos                                    |

¿Otro lenguaje? También: el contrato es solo HTTP. Conserva `kit/`, `dev/`, `e2e/` y `sale.module.json`, escucha en el puerto 8782 y publica tu ficha. En el `Makefile` cambia lo que corren `run`, `check`, `test` y `audit`, y en `.github/actions/preparar` cambia Go por lo tuyo. `make e2e` te dice si cumples el contrato.

## Comandos

| Comando         | Para qué                                                                      |
| --------------- | ----------------------------------------------------------------------------- |
| `make dev`      | Levanta SALE y tu módulo. `Ctrl+C` y otra vez `make run` para ver tus cambios |
| `make check`    | Formato y errores comunes                                                     |
| `make test`     | Pruebas de tu servidor                                                        |
| `make conforme` | Revisa el contrato, con `make dev` corriendo                                  |
| `make e2e`      | Contrato y pagos completos en un navegador                                    |
| `make audit`    | Vulnerabilidades en dependencias                                              |
| `make kit`      | Trae la última versión del kit                                                |
| `make stop`     | Apaga SALE y olvida los datos de prueba                                       |

## Siempre al día

Cada día, la acción **actualizar** de tu repositorio busca una versión nueva del kit y de SALE. Si tus pruebas pasan, la guarda en `main`. Si no pasan, no cambia nada y GitHub te avisa.

> [!IMPORTANT]
> Por eso **no edites `kit/`**: se reemplaza completo.

## Para publicarlo

1. Que pasen `make check`, `make test`, `make e2e` y `make audit`.
2. Sube el `Dockerfile` a donde quieras, con https y PostgreSQL 18 o más nuevo. Antes de cada versión corre `/server migrate`.
3. Configura las variables de [dev/env.sh](dev/env.sh) con los valores reales. El secreto lo da SALE: **nunca lo pongas en el repositorio**.
4. Pide el alta. SALE revisa el código, los datos que guarda y los servicios que usa antes de ofrecerlo a los comercios.

> [!NOTE]
> Por ahora el alta es solo por invitación.

## Licencia

El código es [MIT](LICENSE). El nombre, el logo y las ilustraciones de SALE no están incluidos (tampoco las imágenes de `.github/readme/`: quítalas del README de tu módulo), y SALE compilado (`ghcr.io/sale-mx/sale-dev`) es solo para desarrollar y probar módulos.

Claude, su logo y su mascota son marcas de Anthropic. SALE no está afiliado a Anthropic ni cuenta con su respaldo.
