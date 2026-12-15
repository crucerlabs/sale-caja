# Pantallas

SALE abre la pantalla del módulo dentro de un marco (`iframe`), en la dirección del módulo:

```
https://ejemplo.mx/propina/?install_id=0198f2a0-…#PASE
```

| Pantalla | La ve | Trae `install_id` | El pase sirve para |
|---|---|---|---|
| `customer` | Quien paga, al escanear un QR | Sí | Proponer |
| `team` | El equipo del comercio, en SALE Cobros | Sí | Proponer |
| `merchant` | El dueño, en SALE Negocio | No: pregúntaselo a SALE con el pase (`/sessions`) | Configurar |

- El **pase** va después de `#` para que no llegue a los logs. Es una cadena opaca: mándala a tu servidor sin interpretarla.
- `install_id` en la dirección **no prueba nada**: cualquiera lo puede cambiar. Úsalo para enseñar lo público y deja que SALE revise el pase.
- En la pantalla `merchant`, confirma el pase con SALE en **cada** solicitud que lea o cambie algo.
- El marco **no da acceso a la cámara**, al micrófono ni a la ubicación. Un lector de códigos de barras USB o Bluetooth sí sirve: escribe el código como un teclado en un campo de texto.

## La marca la pone SALE

SALE escribe el nombre y el ícono de tu módulo arriba del marco ("Pides con…", "Módulo de…") y los repite en el comprobante, en el correo y en las ventas del comercio. No los pongas otra vez arriba de tu pantalla.
El ícono se ve desde 20 px, con esquinas redondeadas: que llene el cuadro y no lleve texto.

## Mensajes

La pantalla le habla a SALE con `parent.postMessage(mensaje, ORIGEN_DE_SALE)`. Nunca uses `"*"`.

| Mensaje | Cuándo |
|---|---|
| `{ "type": "sale:ready" }` | Ya se puede usar. Sin él, a los 8 segundos SALE ofrece otra salida |
| `{ "type": "sale:proposal", "proposalId": "…" }` | Ya hay propuesta. SALE sigue con el cobro |

Si no hay nada que ofrecer, por ejemplo un catálogo vacío, no mandes `sale:ready`: SALE deja escribir el monto.

## Cabeceras obligatorias

| Cabecera | Valor |
|---|---|
| `Content-Security-Policy` | Con `default-src 'self'` y `frame-ancestors` con **solo** el origen de la app que abre esa pantalla |
| `Cache-Control` | `no-store` |
| `Referrer-Policy` | `no-referrer` |

`customer` se abre desde SALE, `team` desde SALE Cobros y `merchant` desde SALE Negocio. Cada app tiene su propio origen.

El marco no deja abrir ventanas ni cambiar de página: solo scripts, formularios y el propio origen.
