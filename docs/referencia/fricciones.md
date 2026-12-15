# Fricciones encontradas al construir Caja desde sale-mx/sale-modulo

1. **Windows:** el README no dice que hace falta `make` ni que el Makefile corre en bash (Git Bash). Instalamos `ezwinports.make` y Go con winget.
2. **Pantalla `team` sin ayudante e2e:** `e2e/sale.ts` solo abre la pantalla del cliente y la del dueño. Ni Propina ni Menú prueban la caja de punta a punta.
3. **El pase de la caja no se puede verificar:** `/modules/v1/{module}/sessions` solo acepta el del dueño. La pantalla `team` no puede leer nada privado ni registrar ventas en efectivo. Propuesta para el core: que `/sessions` acepte el pase de equipo y diga que es de equipo (campo opcional, compatible con v1).
4. **No se puede saber qué ve la caja sin leer el core:** `screens.md` dice que el pase de `team` "sirve para proponer", pero no dice explícitamente que no sirve para `/sessions`.
5. **Finales de línea en Windows:** Git para Windows trae `core.autocrlf=true`; al clonar, todo queda en CRLF y `make check` (gofmt) falla hasta en `kit/`. Arreglo: un `.gitattributes` con `* text=auto eol=lf` en la plantilla.
6. **`make test` usa `-race`:** en Windows necesita cgo y un compilador de C. Sin él, `make test` falla. Opción: `-race` solo si `CGO_ENABLED=1` o fuera de Windows.
7. **`make conforme` desde Git Bash:** MSYS convierte `/saledev` en `C:/Program Files/Git/saledev`. Arreglo: `MSYS_NO_PATHCONV=1` en el Makefile, o `//saledev`.
8. **Navegadores de Playwright:** el README dice `pnpm install`, pero falta `pnpm exec playwright install chromium`.
9. **Módulo solo de equipo:** `waitForModule` de `e2e/sale.ts` espera a que el QR abra el módulo; uno sin pantalla `customer` nunca se liga al QR y la espera vence. `openMerchantScreen` falla para esos módulos.
10. **Varios módulos a la vez:** todos usan el proyecto de Docker `sale-modulo` y los mismos puertos (8780, 8781, 54339, 8782). Solo se puede tener uno levantado; cambiar de módulo pide `make stop`.
11. **Sustituir la migración 00002:** el README pide correr `make dev` antes de cambiar el ejemplo; eso aplica `00002_propina` en la base local y goose ya no corre la `00002` del módulo nuevo. Hay que hacer `make stop` o numerarla `00003`. Hay que decirlo en CLAUDE.md o en el README.
12. **`CLAUDE.md` fuera de Git:** si quien desarrolla ignora `CLAUDE.md` en su `.gitignore` global (es común), las instrucciones del módulo no llegan al repositorio.

## Hito 3 y publicación

13. Una migración nueva no se aplica sola al reiniciar con `make run`: hay que correr `/server migrate` (o `make dev`). En el e2e se ve como "Algo falló" sin pista; el log dice `column does not exist`.
14. La licencia pide quitar las imágenes de `.github/readme/` del README del módulo, pero la plantilla las trae y su README las usa: un desarrollador externo tiene que reescribir el README y borrar las imágenes a mano. Convendría un README de módulo mínimo aparte.
15. `operator` en `sale.module.json` trae "SALE" y el contacto de la plantilla: fácil de olvidar al publicar. `conforme` podría avisar si quedó el de la plantilla.
16. `ghcr.io/sale-mx/sale-dev:latest` cambia textos sin aviso (el consentimiento de SALE Cobros pasó de "Le dije para qué es…" a "Mi cliente me dio su número…"). Local pasaba con la imagen vieja y CI falló con la nueva. Los ayudantes de `e2e/sale.ts` deberían buscar por rol y no por texto exacto, y `make dev` podría avisar si hay imagen nueva.
17. La plantilla no trae un modelo de README para el módulo ni una forma de tomar capturas: su licencia pide quitar sus imágenes, pero no dice con qué reemplazarlas. Lo resolví con `e2e/capturas.spec.ts` + `make capturas` (siembra un catálogo con la API del dueño y captura solo el marco del módulo). Convendría que la plantilla lo traiga.
18. `ReadJSON` del kit acepta solo 16 KiB por solicitud, sin forma de cambiarlo. Una lista de productos (importar un CSV) no cabe: tuve que decodificar a mano con mi propio `MaxBytesReader` de 256 KiB. Convendría un `ReadJSONUpTo(w, r, into, limit)`.
19. `call` de `sale.js` solo manda JSON: para subir un archivo hay que leerlo en el navegador y mandarlo como texto dentro del JSON.
20. Todos los módulos hechos con la plantilla usan el mismo proyecto de compose (`name: sale-modulo`), el mismo puerto 8782 y la misma base `modulo`. Dos módulos en la misma computadora comparten base: las migraciones de uno (00002…) se dan por aplicadas en el otro. Hay que correr `make stop` en uno antes de `make dev` en el otro. Convendría que el nombre del proyecto y la base salieran del `id` de la ficha.
21. La pantalla `customer` solo recibe `install_id`: no sabe qué QR del comercio se escaneó (el QR va dentro del pase, que es opaco). Un módulo de mesas o de tickets no puede saber "mesa 4" sin que el cliente lo escriba. _Desde el 15 de diciembre de 2026, `payment.paid` trae `point` (el QR donde se cobró), pero la pantalla todavía no lo sabe antes de pagar._
22. `make kit` no trae todo lo que cambia la plantilla. La actualización del 14 de diciembre (ícono, `make registro`, `expectFits`, `make audit`) tocó archivos que `make kit` no reemplaza: `CLAUDE.md`, `Makefile`, `e2e/sale.ts`, `manifest.go`, `cmd/server/main.go`, `project-profile.md` y `sale.css` con `body.full`. Un módulo ya hecho tiene que comparar a mano con la plantilla para enterarse. Además, el `max-width: 480px` nuevo de `sale.css` cambia cómo se ven las pantallas existentes sin avisar. Sugerencia: un CHANGELOG de la plantilla con "qué copiar a tu módulo" por versión, o que `make kit` diga qué archivos propios quedaron atrás.

## Publicar en Google Cloud desde Windows (15 de diciembre de 2026)

23. **`make` no existe en PowerShell** y en Git Bash no está en el PATH si se instaló con winget. Los comandos del módulo (`make registro`, `make secreto`) se corren en Git Bash con el PATH preparado.
24. **Las líneas largas copiadas del chat se parten** al pegarlas en la terminal y el comando falla a medias. Mejor variables cortas (`CORE=…`, `CAJA=…`) o un archivo de texto con los pasos.
25. **Git Bash reescribe `/server`** como `C:/Program Files/Git/server` antes de pasárselo a `gcloud`, y la tarea de migraciones no arranca. Apagar la conversión del todo (`MSYS_NO_PATHCONV=1`) rompe a `gcloud`; la salida es `MSYS2_ARG_CONV_EXCL="/server"`, como en `infra/publicar.sh`.
26. **Los usuarios que crea `gcloud sql users create` llegan a todas las bases** de la instancia (Google les da un rol de administrador compartido). Con una instancia para varios módulos, el usuario de cada uno se crea con SQL y solo con acceso a su base: lo hace la tarea `<id>-acceso`.
27. **`legal.md` dice "No" al tabaco**, pero su razón es la venta por internet; una tienda los vende en persona y cobra con CoDi. Falta aclararlo: Caja no los sugiere y se lo preguntamos a SALE.
