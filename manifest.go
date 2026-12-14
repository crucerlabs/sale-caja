// Package modulo trae la ficha del módulo, para que el servidor la publique tal como está en el repositorio.
package modulo

import _ "embed"

//go:embed sale.module.json
var Manifest []byte
