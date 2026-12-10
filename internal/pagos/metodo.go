// Package pagos registra los cobros del gimnasio, calcula las comisiones
// según el método de pago y totaliza los ingresos.
package pagos

import (
	"errors"

	"gymgo/internal/validacion"
)

// ErrMetodoInvalido se devuelve cuando no se indica un método de pago.
var ErrMetodoInvalido = errors.New("debe indicarse un método de pago")

// MetodoPago es la forma en que un socio paga. Cada método cobra una
// comisión distinta, y eso es justo lo que varía.
//
// Es la INTERFAZ principal del proyecto: Efectivo, Tarjeta y Transferencia la
// implementan, y Caja.Registrar recibe un MetodoPago sin saber cuál es.
// Para aceptar un método nuevo (billetera digital, por ejemplo) solo hay que
// crear otro tipo con estos dos métodos; Caja no se toca.
type MetodoPago interface {
	// Nombre identifica el método en comprobantes y reportes.
	Nombre() string
	// Comision calcula el recargo que se suma a un monto con este método.
	Comision(monto float64) float64
}

// Efectivo no cobra comisión.
type Efectivo struct{}

// NewEfectivo crea el método efectivo. No tiene datos que validar, pero
// se mantiene el constructor para que todos los métodos se creen igual.
func NewEfectivo() Efectivo { return Efectivo{} }

// Nombre implementa MetodoPago.
func (Efectivo) Nombre() string { return "efectivo" }

// Comision implementa MetodoPago.
func (Efectivo) Comision(float64) float64 { return 0 }

// Tarjeta cobra un porcentaje del monto.
type Tarjeta struct {
	porcentaje float64
}

// NewTarjeta crea el método tarjeta con un porcentaje de comisión (ejemplo: 3.5).
func NewTarjeta(porcentaje float64) (Tarjeta, error) {
	if porcentaje < 0 || porcentaje > 100 {
		return Tarjeta{}, &validacion.ErrorCampo{Campo: "porcentaje", Motivo: "debe estar entre 0 y 100"}
	}
	return Tarjeta{porcentaje: porcentaje}, nil
}

// Nombre implementa MetodoPago.
func (Tarjeta) Nombre() string { return "tarjeta" }

// Comision implementa MetodoPago.
func (t Tarjeta) Comision(monto float64) float64 { return monto * t.porcentaje / 100 }

// Transferencia cobra un valor fijo por operación.
type Transferencia struct {
	costoFijo float64
}

// NewTransferencia crea el método transferencia con un costo fijo por operación.
func NewTransferencia(costoFijo float64) (Transferencia, error) {
	if costoFijo < 0 {
		return Transferencia{}, &validacion.ErrorCampo{Campo: "costo fijo", Motivo: "no puede ser negativo"}
	}
	return Transferencia{costoFijo: costoFijo}, nil
}

// Nombre implementa MetodoPago.
func (Transferencia) Nombre() string { return "transferencia" }

// Comision implementa MetodoPago.
func (t Transferencia) Comision(float64) float64 { return t.costoFijo }
