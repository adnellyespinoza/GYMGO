package membresias

import (
	"fmt"
	"time"
)

// Membresia es el plan que un socio tiene contratado y el periodo que cubre.
//
// Usa RECEPTOR PUNTERO porque Renovar modifica la fecha de fin. Por
// consistencia, todos sus métodos usan puntero (mezclar tipos de receptor en
// un mismo struct se considera mala práctica en Go).
type Membresia struct {
	idSocio int
	plan    Plan
	inicio  time.Time
	fin     time.Time
}

// NewMembresia crea una membresía que empieza en inicio y dura lo que dure el plan.
func NewMembresia(idSocio int, plan Plan, inicio time.Time) *Membresia {
	return &Membresia{
		idSocio: idSocio,
		plan:    plan,
		inicio:  inicio,
		fin:     inicio.AddDate(0, 0, plan.DuracionDias()),
	}
}

// IDSocio devuelve el socio dueño de la membresía.
func (m *Membresia) IDSocio() int { return m.idSocio }

// Plan devuelve el plan contratado.
func (m *Membresia) Plan() Plan { return m.plan }

// Inicio devuelve la fecha de inicio.
func (m *Membresia) Inicio() time.Time { return m.inicio }

// Fin devuelve la fecha de vencimiento.
func (m *Membresia) Fin() time.Time { return m.fin }

// Vigente indica si la fecha cae dentro del periodo de la membresía
// (el día de inicio y el de vencimiento cuentan como vigentes).
func (m *Membresia) Vigente(fecha time.Time) bool {
	return !fecha.Before(m.inicio) && !fecha.After(m.fin)
}

// Renovar extiende la membresía un periodo más y devuelve el nuevo
// vencimiento. Si todavía está vigente, el nuevo periodo se suma al final
// del actual (el socio no pierde los días que le quedan). Si ya venció,
// se cuenta desde hoy: renovar una membresía vencida hace meses no debe
// dejarla vencida otra vez.
func (m *Membresia) Renovar(hoy time.Time) time.Time {
	base := m.fin
	if hoy.After(m.fin) {
		base = hoy
		m.inicio = hoy
	}
	m.fin = base.AddDate(0, 0, m.plan.DuracionDias())
	return m.fin
}

// DiasRestantes devuelve cuántos días completos le quedan (0 si ya venció).
func (m *Membresia) DiasRestantes(hoy time.Time) int {
	if hoy.After(m.fin) {
		return 0
	}
	return int(m.fin.Sub(hoy).Hours() / 24)
}

// String permite imprimir la membresía con fmt.Println.
func (m *Membresia) String() string {
	return fmt.Sprintf("Membresía %q del socio #%d: %s → %s",
		m.plan.Nombre(), m.idSocio, m.inicio.Format("02/01/2006"), m.fin.Format("02/01/2006"))
}
