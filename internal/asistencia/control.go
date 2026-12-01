package asistencia

import (
	"fmt"
	"slices"
	"time"
)

// ValidadorMembresia es lo que el control de acceso necesita saber de las
// membresías (misma idea que en el paquete clases: interfaz mínima, del lado
// de quien la usa).
type ValidadorMembresia interface {
	Vigente(idSocio int, fecha time.Time) bool
}

// Control registra las entradas y salidas del gimnasio.
//
//   - abiertas:  map[idSocio]*Visita → quién está dentro AHORA. Al marcar salida
//     se busca por socio, y el mapa garantiza a la vez que nadie tenga dos
//     entradas abiertas.
//   - historial: map[idSocio][]*Visita → todas las visitas de cada socio, en el
//     orden en que ocurrieron (por eso un slice dentro del mapa).
type Control struct {
	membresias ValidadorMembresia
	abiertas   map[int]*Visita
	historial  map[int][]*Visita
}

// NewControl crea un control de asistencia sin visitas.
func NewControl(membresias ValidadorMembresia) *Control {
	return &Control{
		membresias: membresias,
		abiertas:   make(map[int]*Visita),
		historial:  make(map[int][]*Visita),
	}
}

// RegistrarEntrada anota el ingreso de un socio si su membresía está vigente
// y no tiene ya una visita sin cerrar.
func (c *Control) RegistrarEntrada(idSocio int, momento time.Time) (*Visita, error) {
	if !c.membresias.Vigente(idSocio, momento) {
		return nil, fmt.Errorf("entrada del socio %d: %w", idSocio, ErrAccesoDenegado)
	}
	if _, dentro := c.abiertas[idSocio]; dentro {
		return nil, fmt.Errorf("entrada del socio %d: %w", idSocio, ErrEntradaAbierta)
	}
	visita := newVisita(idSocio, momento)
	c.abiertas[idSocio] = visita
	c.historial[idSocio] = append(c.historial[idSocio], visita)
	return visita, nil
}

// RegistrarSalida cierra la visita abierta del socio y la devuelve.
func (c *Control) RegistrarSalida(idSocio int, momento time.Time) (*Visita, error) {
	visita, dentro := c.abiertas[idSocio]
	if !dentro {
		return nil, fmt.Errorf("salida del socio %d: %w", idSocio, ErrSinEntrada)
	}
	if err := visita.cerrar(momento); err != nil {
		return nil, fmt.Errorf("salida del socio %d: %w", idSocio, err)
	}
	delete(c.abiertas, idSocio)
	return visita, nil
}

// Contar devuelve cuántas visitas hizo el socio entre dos fechas (ambas incluidas).
func (c *Control) Contar(idSocio int, desde, hasta time.Time) int {
	total := 0
	for _, visita := range c.historial[idSocio] {
		if !visita.entrada.Before(desde) && !visita.entrada.After(hasta) {
			total++
		}
	}
	return total
}

// Historial devuelve una copia de las visitas del socio, de la más antigua a
// la más reciente. Es una copia del slice para no exponer el interno.
func (c *Control) Historial(idSocio int) []*Visita {
	return slices.Clone(c.historial[idSocio])
}

// Presentes devuelve cuántos socios están dentro del gimnasio ahora mismo.
func (c *Control) Presentes() int { return len(c.abiertas) }
