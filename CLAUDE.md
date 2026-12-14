# Módulo de SALE

Un módulo de SALE: propone cuánto se paga, o se entera de lo pagado. **Nunca cobra.** Cómo se corre: `README.md`.

## Cómo trabajar

Quien pide el cambio puede no saber programar. Háblale en su idioma, corto y sin tecnicismos.

1. **¿Se puede?** `sale-viabilidad` antes que nada, también para funciones nuevas. Lo que no está en `kit/contract/capabilities.md` no existe: dilo, no lo inventes ni le busques la vuelta.
2. **Planea** con `dev-spec` si toma más de un paso. Divide en hitos: pedazos que se pueden probar solos.
3. **Construye** con `dev-feature`, un hito a la vez. Primero la prueba que falla, luego el código mínimo que la pasa, luego ordenar. Todo flujo completo lleva su prueba en `e2e/`. Para fallas, `dev-debug`.
4. **Compruébalo:** `make check`, `make test`, `make conforme`, `make e2e`. No digas que funciona sin haberlos corrido.
5. **Revisa** con `dev-review`: que esté correcto y seguro, que no sobre nada y que esté en orden. Confirma cada hallazgo contra el código, arregla los reales y repite hasta que una ronda no deje nada por cambiar.
6. **Guarda** un commit por hito, solo después de esa revisión. Conventional Commits en inglés.

Las decisiones que cambian qué hace el módulo o cómo se ve son de quien lo pidió: explícale las opciones en corto, con tu recomendación, y pregúntale. Lo que aprendas del proyecto y haya que recordar siempre va en este archivo o, con `dev-sync-skills`, en `.claude/skills/_shared/project-profile.md`.

Este módulo es **Caja**: sustituyó a Propina, el ejemplo de la plantilla. La migración `00001` es del kit y se queda. El plan vive en `scratch/specs/`.

## Reglas

- **Dinero en centavos enteros.** El total lo calcula el servidor con sus propios precios, nunca el navegador.
- **Solo `payment.paid` prueba un pago.** Con una cuenta de prueba se cobra $0.01 aunque el pedido sume más: guarda tu total al proponer.
- **Todo va separado por `install_id`.** Lo privado pasa por `AsMerchant`, en cada solicitud.
- **Ningún dato personal de quien paga.** Nunca pidas celular, tarjeta ni contraseñas. Si guardas algo por `payer_ref`, bórralo con `payer.forgotten`.
- **Secretos, pases y `payer_ref`** nunca en logs, errores, pruebas ni Git.
- **Pantallas:** nada de otros sitios, nada de estilos o scripts dentro del HTML. Usa `ui/sale.css` y `ui/sale.js`. Textos en español de México, de tú, cortos.
- **Servicios ajenos:** solo desde el servidor, con límite de tiempo y declarados en `external_services`.
- **No edites `kit/`**: `make kit` lo reemplaza. Si le falta algo, resuélvelo en tu código y dilo.

## Código

- Legibilidad primero: cada función en un solo nivel de abstracción. Lo mínimo que hace falta.
- Comentarios solo para el porqué, máximo dos líneas.
- Antes de crear algo, busca si ya está en `kit/sale`, en la librería estándar o en una dependencia actual. Una dependencia nueva se justifica; versiones fijas.
- El módulo conserva el nombre `modulo` en `go.mod`: el kit lo importa así.

## Mapa

| Dónde            | Qué                                                                                                                     |
| ---------------- | ----------------------------------------------------------------------------------------------------------------------- |
| `kit/contract/`  | El contrato: `capabilities.md`, `screens.md`, `events.md`, `openapi.yaml`, `schemas/`                                   |
| `kit/sale/`      | `Client` (proponer, `AsMerchant`), `Receiver` (eventos), `Render` (pantallas), `OpenDB`, `Migrate`, `Handler` y `Serve` |
| `kit/saletest/`  | Base aparte, eventos firmados y un SALE falso para las pruebas                                                          |
| `internal/caja/` | Catálogo, existencias, ventas, pantallas (`team` y `merchant`) y sus pruebas                                            |
| `cmd/server/`    | Variables, rutas y arranque                                                                                             |
| `e2e/sale.ts`    | Pagar y entrar como comercio en las pruebas de navegador; `openTeamScreen` y `payAsTeam` para la caja                   |
