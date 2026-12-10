// Package clases modela las clases grupales (spinning, yoga, funcional…) y
// la agenda donde se programan y reservan.
package clases

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"gymgo/internal/validacion"
)

// Errores del módulo (se comparan con errors.Is).
var (
	ErrClaseNoEncontrada   = errors.New("clase no encontrada")
	ErrCupoAgotado         = errors.New("la clase no tiene cupos disponibles")
	ErrYaInscrito          = errors.New("el socio ya tiene un cupo en esta clase")
	ErrSinReserva          = errors.New("el socio no tiene reserva en esta clase")
	ErrSinMembresiaVigente = errors.New("el socio no tiene membresía vigente para la fecha de la clase")
	ErrCupoInsuficiente    = errors.New("el nuevo cupo es menor que los socios ya inscritos")
)

// Clase es una sesión grupal con horario y cupo limitado.
//
// inscritos es un SLICE de ids (no un mapa) porque el orden de inscripción
// importa —quien reservó primero— y la cantidad por clase es pequeña (decenas),
// por lo que recorrerlo para buscar a un socio no cuesta nada.
type Clase struct {
	id         int
	nombre     string
	cupoMaximo int
	horario    time.Time
	inscritos  []int
}

// NewClase crea una clase sin inscritos validando nombre y cupo.
func NewClase(id int, nombre string, cupo int, horario time.Time) (*Clase, error) {
	if err := validacion.ValidarEnteroPositivo("id", id); err != nil {
		return nil, err
	}
	if err := validacion.ValidarTexto("nombre de la clase", nombre); err != nil {
		return nil, err
	}
	if err := validacion.ValidarEnteroEnRango("cupo", cupo, 1, validacion.CupoMaximoClase); err != nil {
		return nil, err
	}
	return &Clase{
		id:         id,
		nombre:     strings.TrimSpace(nombre),
		cupoMaximo: cupo,
		horario:    horario,
		inscritos:  []int{},
	}, nil
}

// ID devuelve el identificador de la clase.
func (c *Clase) ID() int { return c.id }

// Nombre devuelve el nombre de la clase.
func (c *Clase) Nombre() string { return c.nombre }

// CupoMaximo devuelve la capacidad total de la clase.
func (c *Clase) CupoMaximo() int { return c.cupoMaximo }

// Horario devuelve la fecha y hora de la clase.
func (c *Clase) Horario() time.Time { return c.horario }

// SetNombre cambia el nombre de la clase validándolo.
func (c *Clase) SetNombre(nombre string) error {
	if err := validacion.ValidarTexto("nombre de la clase", nombre); err != nil {
		return err
	}
	c.nombre = strings.TrimSpace(nombre)
	return nil
}

// SetCupo cambia la capacidad. No puede quedar por debajo de los socios que
// ya reservaron, porque dejaría a alguien inscrito sin lugar.
func (c *Clase) SetCupo(cupo int) error {
	if err := validacion.ValidarEnteroEnRango("cupo", cupo, 1, validacion.CupoMaximoClase); err != nil {
		return err
	}
	if cupo < len(c.inscritos) {
		return ErrCupoInsuficiente
	}
	c.cupoMaximo = cupo
	return nil
}

// Reservar inscribe a un socio. Esta regla no verifica la membresía (eso lo
// hace Agenda): Clase solo conoce sus propios cupos.
func (c *Clase) Reservar(idSocio int) error {
	if slices.Contains(c.inscritos, idSocio) {
		return ErrYaInscrito
	}
	if len(c.inscritos) >= c.cupoMaximo {
		return ErrCupoAgotado
	}
	c.inscritos = append(c.inscritos, idSocio)
	return nil
}

// Cancelar libera el cupo de un socio.
func (c *Clase) Cancelar(idSocio int) error {
	posicion := slices.Index(c.inscritos, idSocio)
	if posicion == -1 {
		return ErrSinReserva
	}
	c.inscritos = slices.Delete(c.inscritos, posicion, posicion+1)
	return nil
}

// CuposDisponibles devuelve cuántos lugares libres quedan.
func (c *Clase) CuposDisponibles() int { return c.cupoMaximo - len(c.inscritos) }

// Inscritos devuelve una COPIA de los ids inscritos. Si devolviera el slice
// interno, quien lo reciba podría modificarlo y saltarse las reglas de
// Reservar y Cancelar: sería romper la encapsulación.
func (c *Clase) Inscritos() []int { return slices.Clone(c.inscritos) }

// String permite imprimir la clase con fmt.Println.
func (c *Clase) String() string {
	return fmt.Sprintf("Clase #%d %s — %s — %d/%d cupos ocupados",
		c.id, c.nombre, c.horario.Format("02/01/2006 15:04"), len(c.inscritos), c.cupoMaximo)
}
