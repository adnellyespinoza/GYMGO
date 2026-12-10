package membresias

import (
	"fmt"
	"strings"
)

// Descuento es una política para rebajar el total de una compra.
//
// Es la primera INTERFAZ del proyecto. Cualquier tipo que tenga estos dos
// métodos la cumple automáticamente, sin declararlo (en Go las interfaces se
// satisfacen de forma implícita). Hoy la cumplen tres tipos:
// SinDescuento, DescuentoPorPermanencia y DescuentoPromocional.
type Descuento interface {
	// Nombre describe la política para mostrarla al usuario.
	Nombre() string
	// Aplicar recibe el total sin descuento y los meses que cubre la compra,
	// y devuelve el total ya rebajado.
	Aplicar(total float64, meses int) float64
}

// SinDescuento cobra el total completo. Es el comportamiento por defecto.
type SinDescuento struct{}

// Nombre implementa Descuento.
func (SinDescuento) Nombre() string { return "sin descuento" }

// Aplicar implementa Descuento.
func (SinDescuento) Aplicar(total float64, _ int) float64 { return total }

// DescuentoPorPermanencia premia a quien paga varios meses por adelantado:
// 5 % desde 3 meses, 10 % desde 6 y 15 % desde 12.
type DescuentoPorPermanencia struct{}

// Nombre implementa Descuento.
func (DescuentoPorPermanencia) Nombre() string { return "descuento por permanencia" }

// Aplicar implementa Descuento. Los tramos se evalúan de mayor a menor para
// que se aplique solo el más alto que corresponda.
func (DescuentoPorPermanencia) Aplicar(total float64, meses int) float64 {
	switch {
	case meses >= 12:
		return total * 0.85
	case meses >= 6:
		return total * 0.90
	case meses >= 3:
		return total * 0.95
	default:
		return total
	}
}

// DescuentoPromocional aplica un porcentaje fijo (estudiantes, campañas…).
// Tiene un campo, así que se crea con NewDescuentoPromocional para validarlo.
type DescuentoPromocional struct {
	nombre     string
	porcentaje float64
}

// NewDescuentoPromocional crea una promoción con un porcentaje entre 0 y 100.
func NewDescuentoPromocional(nombre string, porcentaje float64) (DescuentoPromocional, error) {
	if porcentaje < 0 || porcentaje > 100 {
		return DescuentoPromocional{}, ErrDescuentoInvalido
	}
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		nombre = "promoción"
	}
	return DescuentoPromocional{nombre: nombre, porcentaje: porcentaje}, nil
}

// Nombre implementa Descuento.
func (d DescuentoPromocional) Nombre() string {
	return fmt.Sprintf("%s (%.0f %%)", d.nombre, d.porcentaje)
}

// Aplicar implementa Descuento.
func (d DescuentoPromocional) Aplicar(total float64, _ int) float64 {
	return total * (1 - d.porcentaje/100)
}
