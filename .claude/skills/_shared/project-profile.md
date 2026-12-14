# Perfil del proyecto

Lo propio de este repositorio que las skills `dev-*` necesitan saber. `dev-sync-skills` lo mantiene al día. Si algo aquí no coincide con el repositorio, gana el repositorio: corrige esta hoja.

Last synced: 2026-12-13 (plantilla inicial)

## 1. Estructura

Un solo repositorio. `scratch/` guarda planes y notas, fuera de Git. Guía general: `CLAUDE.md`.
`kit/` viene de la plantilla oficial y **no se edita**: `make kit` lo reemplaza.

## 2. Tecnología

| Área | Con qué |
|---|---|
| Servidor y pantallas | Go, plantillas de la librería estándar, JavaScript sin compilar |
| Base | PostgreSQL, migraciones con goose |
| Pruebas en navegador | Playwright, en `e2e/` |

## 3. Comandos de verificación

| Qué | Comando |
|---|---|
| Formato y tipos | `make check` |
| Pruebas | `make test` |
| Contrato con SALE | `make conforme`, con `make dev` corriendo |
| Flujo completo | `make e2e` |
| Dependencias | `make audit` |

## 4. Git

Rama base: `main`. Conventional Commits.

## 5. Tickets

Ninguno.

## 6. Pull requests

Sin formato fijo.

## 7. Ambientes

Solo local. Para depurar: el tablero `http://localhost:8780` enseña los eventos entregados, y `make logs` lo que dice SALE.

## 8. Fronteras de confianza

- **Contrato:** `kit/contract/`. Lo que no esté en `capabilities.md` no existe.
- **Identidad del comercio:** solo la da SALE con el pase (`Client.AsMerchant`). El `install_id` de la dirección no prueba nada.
- **Propiedad:** toda consulta va acotada a una `install_id`.
- **Dinero:** el servidor calcula en centavos; el módulo nunca cobra ni elige a quién.
- **Eventos:** firma revisada, repetidos descartados, en una transacción.
- **Datos personales:** ninguno de quien paga. `payer_ref` se borra con `payer.forgotten`.

## 9. Fallas propias de este proyecto

Revisa las filas que toque tu cambio mientras escribes el código, y agrega aquí las que vayas encontrando.

### 1. Dinero y propuestas

| Falla | Lo correcto |
|---|---|
| Usar el total que manda el navegador | El navegador manda qué se pide; el servidor calcula cuánto |
| Pesos con decimales en el servidor o la base | Centavos enteros. Se dan formato solo al enseñarlos |
| Dar por pagado algo porque la pantalla mandó `sale:proposal` | Solo `payment.paid` prueba un pago |
| Usar `amount_cents` del evento como el total del pedido | Con una cuenta de prueba se cobra menos: el total es el que guardaste al proponer |
| Repetir una propuesta a ciegas tras un error de red | Que la persona lo intente otra vez |

### 2. Separación entre comercios

| Falla | Lo correcto |
|---|---|
| Leer o cambiar una fila solo por su `id` | Siempre `WHERE install_id = …` también |
| Creerle al `install_id` de la dirección para algo privado | `AsMerchant`: SALE dice de quién es el pase |
| Revisar el pase una vez y guardar la respuesta | Se revisa en cada solicitud: la sesión se puede cerrar |

### 3. Eventos

| Falla | Lo correcto |
|---|---|
| Hacer el trabajo fuera de la transacción de `sale.Apply` | Dentro: si falla, SALE lo reenvía y no se aplica dos veces |
| Llamar a otro servicio antes de contestar | Guarda, contesta y llama después |
| Responder error a un evento desconocido | 2xx a lo que no conozcas |
| Guardar algo por `payer_ref` y no borrarlo | `payer.forgotten` borra todo lo de esa persona en esa instalación |
| Asumir que siempre hay `payer_ref` | Vacío es normal: no reconozcas a nadie |

### 4. Pantallas

| Falla | Lo correcto |
|---|---|
| Cargar letras, scripts o imágenes de otro sitio | Todo va en el módulo: el navegador bloquea lo demás |
| Estilos o scripts escritos dentro del HTML | Archivos aparte: la política de seguridad los bloquea |
| Meter texto con `innerHTML` | `textContent`, o la plantilla de Go, que escapa sola |
| Doble toque que repite la acción | `attempt` de `sale.js` bloquea la pantalla mientras dura |
| Error sin salida | Di qué pasó y deja intentarlo otra vez |
| Mandar `sale:ready` sin nada que ofrecer | Sin él, SALE deja escribir el monto |

### 5. Datos y secretos

| Falla | Lo correcto |
|---|---|
| Pedir celular, tarjeta o contraseña | Nunca, en ninguna pantalla |
| Registrar en logs el pase, el secreto o `payer_ref` | Solo el tipo de error y el `id` del evento |
| Un servicio ajeno que no está en `external_services` | Decláralo: lo revisa SALE |
| Llamar a otro servicio sin límite de tiempo | Pon uno, y decide qué ve la persona si falla |

### 6. Pruebas

| Falla | Lo correcto |
|---|---|
| Probar el contrato solo contra un doble tuyo | `make conforme` y `make e2e` usan SALE de verdad |
| Una prueba que sigue verde si quitas el cambio | Quítalo y compruébalo, sobre todo en permisos |

## 10. Pantallas

En `internal/*/screens/`, con los estilos de `kit/sale/ui/sale.css`.
