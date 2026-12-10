// Package membresias modela los planes del gimnasio, la membresía de cada
// socio y las políticas de descuento.
package membresias

import (
	"errors"
	"math"
	"strings"

	"gymgo/internal/validacion"
)

// Errores del módulo (se comparan con errors.Is).
var (
	ErrPlanNoEncontrado  = errors.New("plan no encontrado")
	ErrPlanDuplicado     = errors.New("ya existe un plan con ese nombre")
	ErrSinMembresia      = errors.New("el socio no tiene una membresía")
	ErrSocioNoDisponible = errors.New("el socio no existe o está dado de baja")
	ErrDescuentoInvalido = errors.New("el porcentaje de descuento debe estar entre 0 y 100")
)

// Plan es un tipo de membresía que se puede vender: mensual, trimestral…
//
// Es un struct pequeño e inmutable (nunca cambia después de crearse), así que
// sus métodos usan RECEPTOR DE VALOR y NewPlan devuelve un Plan, no un puntero.
// Copiarlo es barato y no hay riesgo de que alguien lo modifique por error.
type Plan struct {
	nombre       string
	precio       float64
	duracionDias int
}

// NewPlan crea un plan validando sus datos. El nombre se guarda en minúsculas
// para que "Mensual" y "mensual" sean el mismo plan.
func NewPlan(nombre string, precio float64, duracionDias int) (Plan, error) {
	if err := validacion.ValidarTexto("nombre del plan", nombre); err != nil {
		return Plan{}, err
	}
	if err := validacion.ValidarDecimalEnRango("precio", precio, 0.01, validacion.PrecioMaximo); err != nil {
		return Plan{}, err
	}
	if err := validacion.ValidarEnteroEnRango("duración (días)", duracionDias, 1, validacion.DuracionMaximaDias); err != nil {
		return Plan{}, err
	}
	return Plan{
		nombre:       strings.ToLower(strings.TrimSpace(nombre)),
		precio:       precio,
		duracionDias: duracionDias,
	}, nil
}

// Nombre devuelve el nombre del plan.
func (p Plan) Nombre() string { return p.nombre }

// Precio devuelve el precio de un periodo del plan.
func (p Plan) Precio() float64 { return p.precio }

// DuracionDias devuelve cuántos días dura un periodo del plan.
func (p Plan) DuracionDias() int { return p.duracionDias }

// Cotizar calcula cuánto cuesta comprar varios periodos seguidos del plan,
// aplicando la política de descuento recibida.
//
// El parámetro es una INTERFAZ: Cotizar no sabe qué descuento le llega
// (ninguno, por permanencia, promocional…), solo llama a d.Aplicar. Así se
// pueden agregar descuentos nuevos sin tocar este método (polimorfismo).
// Si d es nil se asume que no hay descuento.
func (p Plan) Cotizar(periodos int, d Descuento) (float64, error) {
	if err := validacion.ValidarEnteroEnRango("periodos", periodos, 1, validacion.PeriodosMaximosCotizacion); err != nil {
		return 0, err
	}
	if d == nil {
		d = SinDescuento{}
	}

	// Los descuentos por permanencia se miden en meses de 30 días, sin
	// importar si el plan es mensual o trimestral.
	meses := periodos * p.duracionDias / 30
	total := p.precio * float64(periodos)
	return redondear(d.Aplicar(total, meses)), nil
}

// redondear deja un valor con dos decimales (centavos).
func redondear(valor float64) float64 {
	return math.Round(valor*100) / 100
}
