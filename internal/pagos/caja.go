package pagos

import (
	"errors"
	"fmt"
	"time"

	"gymgo/internal/socios"
)

// ErrPagoNoEncontrado se devuelve al buscar un número de pago que no existe.
var ErrPagoNoEncontrado = errors.New("pago no encontrado")

// BuscadorSocios es lo que la caja necesita del módulo de socios: encontrar
// a un socio por id. *socios.Registro la cumple.
type BuscadorSocios interface {
	Buscar(id int) (*socios.Socio, error)
}

// Caja registra los cobros del gimnasio.
//
//   - pagos:    []*Pago → TODOS los pagos en orden cronológico de registro. Es un
//     slice porque importa el orden y porque el id es posición+1, así que
//     buscar un pago por número es directo (pagos[id-1]) sin necesitar un mapa.
//   - porSocio: map[idSocio][]*Pago → índice para consultar el historial de un
//     socio sin recorrer todos los pagos del gimnasio.
type Caja struct {
	socios   BuscadorSocios
	pagos    []*Pago
	porSocio map[int][]*Pago
}

// NewCaja crea una caja sin pagos.
func NewCaja(socios BuscadorSocios) *Caja {
	return &Caja{
		socios:   socios,
		pagos:    []*Pago{},
		porSocio: make(map[int][]*Pago),
	}
}

// Registrar cobra un monto a un socio activo con el método indicado.
//
// El parámetro metodo es una interfaz: puede llegar Efectivo, Tarjeta,
// Transferencia o cualquier tipo futuro que implemente MetodoPago.
func (c *Caja) Registrar(idSocio int, monto float64, metodo MetodoPago, fecha time.Time) (*Pago, error) {
	socio, err := c.socios.Buscar(idSocio)
	if err != nil {
		return nil, fmt.Errorf("registrar pago: %w", err)
	}
	if !socio.Activo() {
		return nil, fmt.Errorf("registrar pago del socio %d: %w", idSocio, socios.ErrSocioInactivo)
	}

	pago, err := newPago(len(c.pagos)+1, idSocio, monto, metodo, fecha)
	if err != nil {
		return nil, fmt.Errorf("registrar pago del socio %d: %w", idSocio, err)
	}
	c.pagos = append(c.pagos, pago)
	c.porSocio[idSocio] = append(c.porSocio[idSocio], pago)
	return pago, nil
}

// Buscar devuelve un pago por su número.
func (c *Caja) Buscar(idPago int) (*Pago, error) {
	if idPago < 1 || idPago > len(c.pagos) {
		return nil, fmt.Errorf("buscar pago %d: %w", idPago, ErrPagoNoEncontrado)
	}
	return c.pagos[idPago-1], nil
}

// PagosDeSocio devuelve los pagos de un socio, del más antiguo al más reciente.
func (c *Caja) PagosDeSocio(idSocio int) []*Pago {
	pagos := c.porSocio[idSocio]
	copia := make([]*Pago, len(pagos))
	copy(copia, pagos)
	return copia
}

// TotalIngresos suma lo cobrado (monto más comisión) entre dos fechas, ambas incluidas.
func (c *Caja) TotalIngresos(desde, hasta time.Time) float64 {
	total := 0.0
	for _, pago := range c.pagos {
		if !pago.fecha.Before(desde) && !pago.fecha.After(hasta) {
			total += pago.Total()
		}
	}
	return total
}

// IngresosPorMetodo reparte los ingresos de un periodo según el método de pago.
// Es un map[método]total porque la clave es un texto y no importa el orden.
func (c *Caja) IngresosPorMetodo(desde, hasta time.Time) map[string]float64 {
	reparto := make(map[string]float64)
	for _, pago := range c.pagos {
		if !pago.fecha.Before(desde) && !pago.fecha.After(hasta) {
			reparto[pago.metodo] += pago.Total()
		}
	}
	return reparto
}

// Comprobante genera el comprobante de texto de un pago registrado.
func (c *Caja) Comprobante(idPago int) (string, error) {
	pago, err := c.Buscar(idPago)
	if err != nil {
		return "", err
	}
	socio, err := c.socios.Buscar(pago.idSocio)
	if err != nil {
		return "", fmt.Errorf("comprobante del pago %d: %w", idPago, err)
	}
	return pago.Comprobante(socio.Nombre()), nil
}
