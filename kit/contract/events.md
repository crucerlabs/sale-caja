# Eventos

SALE manda un `POST` firmado a `events.path` de la ficha.

| Tipo | Cuándo | Qué hacer |
|---|---|---|
| `payment.paid` | Un pago quedó confirmado | Por defecto llegan solo los que propuso el módulo. Con `all_payments`, todos los del comercio |
| `payer.forgotten` | Alguien pidió que lo olviden | Borra lo que guardes de ese `payer_ref` en esa `install_id`. Obligatorio si usas `payer_purpose` |

## Reglas

1. **Revisa la firma** sobre el cuerpo crudo, antes de leerlo. Si no coincide, responde 401.
2. **Descarta repetidos** por `id`. Cada evento llega al menos una vez, a veces más y no siempre en orden.
3. Responde **2xx en menos de 10 segundos**, cuando ya lo guardaste. Si no, SALE reintenta al minuto, a los 5, a los 30, a las 2 horas y a las 12 horas.
4. **Responde 2xx también a los tipos que no conozcas.**
5. `payer_ref` vacío es normal: pagó con QR, no aceptó que lo reconocieran o el módulo no lo pidió.

Que tu pantalla vea a alguien irse a pagar no significa que pagó. Lo único que lo prueba es `payment.paid`.
