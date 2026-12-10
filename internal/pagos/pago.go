package pagos

import (
	"fmt"
	"time"

	"gymgo/internal/validacion"
)

// Pago es un cobro ya registrado. Una vez creado no cambia: un pago es un
// hecho contable, por eso el struct no tiene setters, solo métodos de lectura.
//
// Guarda el NOMBRE del método (string) y no el método en sí: así el
// historial no cambia si mañana se modifica la comisión de la tarjeta.
type Pago struct {
	id       int
	idSocio  int
	monto    float64
	comision float64
	metodo   string
	fecha    time.Time
}

// newPago crea un pago calculando la comisión con el método recibido.
// Es privado: los pagos solo se crean a través de Caja.Registrar.
func newPago(id, idSocio int, monto float64, metodo MetodoPago, fecha time.Time) (*Pago, error) {
	if err := validacion.ValidarDecimalEnRango("monto", monto, 0.01, validacion.MontoMaximoPago); err != nil {
		return nil, err
	}
	if metodo == nil {
		return nil, ErrMetodoInvalido
	}
	return &Pago{
		id:       id,
		idSocio:  idSocio,
		monto:    monto,
		comision: metodo.Comision(monto), // llamada polimórfica: depende del método
		metodo:   metodo.Nombre(),
		fecha:    fecha,
	}, nil
}

// ID devuelve el número de pago.
func (p *Pago) ID() int { return p.id }

// IDSocio devuelve el socio que pagó.
func (p *Pago) IDSocio() int { return p.idSocio }

// Monto devuelve el valor del servicio sin comisión.
func (p *Pago) Monto() float64 { return p.monto }

// Comision devuelve el recargo cobrado por el método de pago.
func (p *Pago) Comision() float64 { return p.comision }

// Total devuelve lo que realmente pagó el socio: monto más comisión.
func (p *Pago) Total() float64 { return p.monto + p.comision }

// Metodo devuelve el nombre del método usado.
func (p *Pago) Metodo() string { return p.metodo }

// Fecha devuelve la fecha del pago.
func (p *Pago) Fecha() time.Time { return p.fecha }

// Comprobante arma el texto del comprobante. Recibe el nombre del socio
// porque Pago solo guarda su id y no conoce el módulo de socios.
func (p *Pago) Comprobante(nombreSocio string) string {
	return fmt.Sprintf(
		"COMPROBANTE DE PAGO N.º %04d\n"+
			"Socio:    %s\n"+
			"Fecha:    %s\n"+
			"Método:   %s\n"+
			"Monto:    %s\n"+
			"Comisión: %s\n"+
			"Total:    %s",
		p.id, nombreSocio, p.fecha.Format("02/01/2006"), p.metodo,
		validacion.FormatearMoneda(p.monto),
		validacion.FormatearMoneda(p.comision),
		validacion.FormatearMoneda(p.Total()),
	)
}

// String permite imprimir el pago con fmt.Println.
func (p *Pago) String() string {
	return fmt.Sprintf("Pago #%d del socio #%d: %s por %s", p.id, p.idSocio,
		validacion.FormatearMoneda(p.Total()), p.metodo)
}
