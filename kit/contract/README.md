# Contrato de los módulos, v1

Un módulo es un programa aparte que se conecta a SALE **solo por red**, en el lenguaje y el lugar que sea. Propone cuánto se paga o se entera de lo pagado.
**Nunca cobra**, ni elige a quién va el dinero, ni ve el celular de nadie.

| Archivo | Qué trae |
|---|---|
| [capabilities.md](capabilities.md) | Qué puede y qué no puede hacer un módulo. Empieza aquí |
| [screens.md](screens.md) | Cómo se abren sus pantallas dentro de SALE y cómo le hablan |
| [events.md](events.md) | Cómo se entera de los pagos |
| [openapi.yaml](openapi.yaml) | Lo que le puede pedir a SALE |
| [schemas/](schemas) | La forma exacta de la ficha, los eventos y las propuestas |
| [examples/](examples) | Eventos de muestra y una firma ya calculada para comprobar la tuya |

## De punta a punta

1. El comercio enciende el módulo. Desde entonces tiene una **instalación** (`install_id`): todo lo que guardes va separado por ella.
2. Alguien escanea un QR y SALE abre tu pantalla con un **pase** de un solo propósito.
3. Tu pantalla le manda el pedido a **tu servidor**, que calcula el total con sus propios precios.
4. Tu servidor manda la **propuesta** a SALE, firmada, y recibe `proposal_id`.
5. Tu pantalla le avisa a SALE con `sale:proposal`. SALE enseña el monto y, si la persona confirma, cobra.
6. Cuando el banco confirma, tu servidor recibe `payment.paid`.

## Firma

Todo lo que viaja entre servidores va firmado con [Standard Webhooks](https://www.standardwebhooks.com), en los dos sentidos y con el mismo secreto. Hay librerías oficiales para casi cualquier lenguaje.
El secreto lo da SALE al dar de alta el módulo. Nunca va en el código, en la pantalla ni en los logs.

## La ficha

`sale.module.json` dice cómo se llama el módulo, qué pantallas tiene, qué recibe y quién responde por él. El módulo la publica en `<dirección>/sale.module.json`.
Las rutas son relativas a esa dirección: con `https://ejemplo.mx/propina` y `"customer": "/"`, la pantalla es `https://ejemplo.mx/propina/`.

## Dinero

- Siempre en **centavos enteros**: `4500` son $45.00.
- Con una cuenta de prueba, SALE enseña tu total pero cobra `test_amount_cents`. Un módulo no decide qué es de prueba.

## Versiones

Dentro de v1 solo se agregan campos opcionales y eventos nuevos: **ignora lo que no conozcas**. Lo que rompa a un módulo será `/modules/v2/`, y convivirá con v1.
