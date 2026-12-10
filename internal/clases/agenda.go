package clases

import (
	"fmt"
	"sort"
	"time"
)

// ValidadorMembresia es lo que la agenda necesita saber de las membresías:
// si un socio puede usar el gimnasio en una fecha. Igual que en el módulo de
// membresías, la interfaz vive del lado de quien la usa. membresias.Gestor la
// cumple sin importar este paquete.
type ValidadorMembresia interface {
	Vigente(idSocio int, fecha time.Time) bool
}

// Agenda programa clases y gestiona las reservas de los socios.
//
// Guarda las clases en un map[id]*Clase porque se consultan por id en cada
// reserva. Cuando hay que mostrarlas en orden se construye un slice.
type Agenda struct {
	clases      map[int]*Clase
	membresias  ValidadorMembresia
	siguienteID int
}

// NewAgenda crea una agenda vacía.
func NewAgenda(membresias ValidadorMembresia) *Agenda {
	return &Agenda{
		clases:      make(map[int]*Clase),
		membresias:  membresias,
		siguienteID: 1,
	}
}

// Crear programa una clase nueva.
func (a *Agenda) Crear(nombre string, cupo int, horario time.Time) (*Clase, error) {
	clase, err := NewClase(a.siguienteID, nombre, cupo, horario)
	if err != nil {
		return nil, fmt.Errorf("crear clase: %w", err)
	}
	a.clases[clase.id] = clase
	a.siguienteID++
	return clase, nil
}

// Buscar devuelve la clase con ese id o ErrClaseNoEncontrada.
func (a *Agenda) Buscar(id int) (*Clase, error) {
	clase, existe := a.clases[id]
	if !existe {
		return nil, fmt.Errorf("buscar clase %d: %w", id, ErrClaseNoEncontrada)
	}
	return clase, nil
}

// Reservar inscribe a un socio en una clase. Primero comprueba que la
// membresía esté vigente EL DÍA DE LA CLASE (no hoy): alguien con membresía
// que vence mañana no puede reservar una clase de la próxima semana.
func (a *Agenda) Reservar(idClase, idSocio int) error {
	clase, err := a.Buscar(idClase)
	if err != nil {
		return err
	}
	if !a.membresias.Vigente(idSocio, clase.horario) {
		return fmt.Errorf("reservar %q para el socio %d: %w", clase.nombre, idSocio, ErrSinMembresiaVigente)
	}
	if err := clase.Reservar(idSocio); err != nil {
		return fmt.Errorf("reservar %q para el socio %d: %w", clase.nombre, idSocio, err)
	}
	return nil
}

// Cancelar libera la reserva de un socio.
func (a *Agenda) Cancelar(idClase, idSocio int) error {
	clase, err := a.Buscar(idClase)
	if err != nil {
		return err
	}
	if err := clase.Cancelar(idSocio); err != nil {
		return fmt.Errorf("cancelar reserva en %q del socio %d: %w", clase.nombre, idSocio, err)
	}
	return nil
}

// Listar devuelve las clases ordenadas por horario (y por id si coinciden).
func (a *Agenda) Listar() []*Clase {
	lista := make([]*Clase, 0, len(a.clases))
	for _, clase := range a.clases {
		lista = append(lista, clase)
	}
	sort.Slice(lista, func(i, j int) bool {
		if lista[i].horario.Equal(lista[j].horario) {
			return lista[i].id < lista[j].id
		}
		return lista[i].horario.Before(lista[j].horario)
	})
	return lista
}
