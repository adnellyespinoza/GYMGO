// Package asistencia controla las visitas de los socios al gimnasio: cuándo
// entran, cuándo salen y cuántas veces han venido.
package asistencia

import (
	"errors"
	"fmt"
	"time"
)

// Errores del módulo (se comparan con errors.Is).
var (
	ErrAccesoDenegado = errors.New("acceso denegado: el socio no tiene membresía vigente")
	ErrEntradaAbierta = errors.New("el socio ya registró su entrada y no ha marcado salida")
	ErrSinEntrada     = errors.New("el socio no tiene una entrada registrada")
	ErrSalidaAnterior = errors.New("la salida no puede ser anterior a la entrada")
)

// Visita es una ida al gimnasio: desde que el socio entra hasta que sale.
// Mientras no marque salida, la visita está abierta.
type Visita struct {
	idSocio int
	entrada time.Time
	salida  time.Time
	abierta bool
}

// newVisita crea una visita abierta. No se exporta porque solo Control debe
// poder abrir visitas: así se garantiza que pasaron por la validación de acceso.
func newVisita(idSocio int, entrada time.Time) *Visita {
	return &Visita{idSocio: idSocio, entrada: entrada, abierta: true}
}

// IDSocio devuelve el socio de la visita.
func (v *Visita) IDSocio() int { return v.idSocio }

// Entrada devuelve la hora de ingreso.
func (v *Visita) Entrada() time.Time { return v.entrada }

// Salida devuelve la hora de salida (cero si la visita sigue abierta).
func (v *Visita) Salida() time.Time { return v.salida }

// Abierta indica si el socio todavía está dentro.
func (v *Visita) Abierta() bool { return v.abierta }

// Duracion devuelve cuánto tiempo estuvo el socio (cero si sigue dentro).
func (v *Visita) Duracion() time.Duration {
	if v.abierta {
		return 0
	}
	return v.salida.Sub(v.entrada)
}

// cerrar registra la salida. Es privado: se llama solo desde Control.
func (v *Visita) cerrar(salida time.Time) error {
	if salida.Before(v.entrada) {
		return ErrSalidaAnterior
	}
	v.salida = salida
	v.abierta = false
	return nil
}

// String permite imprimir la visita con fmt.Println.
func (v *Visita) String() string {
	if v.abierta {
		return fmt.Sprintf("Visita del socio #%d: entró %s (sigue dentro)", v.idSocio, v.entrada.Format("02/01 15:04"))
	}
	return fmt.Sprintf("Visita del socio #%d: %s → %s (%s)", v.idSocio,
		v.entrada.Format("02/01 15:04"), v.salida.Format("15:04"), v.Duracion())
}
