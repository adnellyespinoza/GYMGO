package gimnasio

import "time"

// Los structs de este archivo son la representación PÚBLICA de las entidades
// (DTO: Data Transfer Object). Existen por una razón concreta: las entidades
// del dominio (Socio, Clase, Pago…) tienen todos sus campos privados, y
// encoding/json NO serializa campos no exportados. En lugar de volver públicos
// los campos del dominio (y perder la encapsulación), el servicio copia los
// datos a estos structs, que sí tienen etiquetas `json:"..."`.
//
// Hay una ventaja adicional para la concurrencia: un DTO es una COPIA. Una vez
// que el servicio suelta su candado, el manejador HTTP trabaja con datos que
// ningún otro hilo puede modificar.

// SocioDTO es la vista JSON de un socio.
type SocioDTO struct {
	ID        int       `json:"id"`
	Nombre    string    `json:"nombre"`
	Cedula    string    `json:"cedula"`
	Correo    string    `json:"correo"`
	Activo    bool      `json:"activo"`
	FechaAlta time.Time `json:"fecha_alta"`
}

// PlanDTO es la vista JSON de un plan.
type PlanDTO struct {
	Nombre       string  `json:"nombre"`
	Precio       float64 `json:"precio"`
	DuracionDias int     `json:"duracion_dias"`
}

// CotizacionDTO es el resultado de cotizar un plan con una política de descuento.
type CotizacionDTO struct {
	Plan              string  `json:"plan"`
	Periodos          int     `json:"periodos"`
	Descuento         string  `json:"descuento"`
	TotalSinDescuento float64 `json:"total_sin_descuento"`
	Total             float64 `json:"total"`
}

// MembresiaDTO es la vista JSON de la membresía de un socio.
type MembresiaDTO struct {
	SocioID       int       `json:"socio_id"`
	Plan          string    `json:"plan"`
	Inicio        time.Time `json:"inicio"`
	Fin           time.Time `json:"fin"`
	Vigente       bool      `json:"vigente"`
	DiasRestantes int       `json:"dias_restantes"`
}

// ClaseDTO es la vista JSON de una clase y sus inscritos.
type ClaseDTO struct {
	ID               int       `json:"id"`
	Nombre           string    `json:"nombre"`
	Horario          time.Time `json:"horario"`
	CupoMaximo       int       `json:"cupo_maximo"`
	CuposDisponibles int       `json:"cupos_disponibles"`
	Inscritos        []int     `json:"inscritos"`
}

// VisitaDTO es la vista JSON de una visita al gimnasio.
type VisitaDTO struct {
	SocioID          int        `json:"socio_id"`
	Entrada          time.Time  `json:"entrada"`
	Salida           *time.Time `json:"salida,omitempty"`
	Abierta          bool       `json:"abierta"`
	DuracionSegundos int64      `json:"duracion_segundos"`
}

// AsistenciaDTO resume las visitas de un socio en un periodo.
type AsistenciaDTO struct {
	SocioID int         `json:"socio_id"`
	Total   int         `json:"total"`
	Visitas []VisitaDTO `json:"visitas"`
}

// PresentesDTO indica cuántos socios están dentro del gimnasio.
type PresentesDTO struct {
	Presentes int `json:"presentes"`
}

// PagoDTO es la vista JSON de un pago.
type PagoDTO struct {
	ID       int       `json:"id"`
	SocioID  int       `json:"socio_id"`
	Monto    float64   `json:"monto"`
	Comision float64   `json:"comision"`
	Total    float64   `json:"total"`
	Metodo   string    `json:"metodo"`
	Fecha    time.Time `json:"fecha"`
}

// ComprobanteDTO contiene el comprobante de texto de un pago.
type ComprobanteDTO struct {
	PagoID int    `json:"pago_id"`
	Texto  string `json:"texto"`
}

// IngresosDTO resume lo cobrado en un periodo.
type IngresosDTO struct {
	Total     float64            `json:"total"`
	PorMetodo map[string]float64 `json:"por_metodo"`
}

// MetodoPagoDTO describe un método de pago aceptado. La comisión se calcula
// llamando a la interfaz pagos.MetodoPago, sin saber qué tipo concreto es.
type MetodoPagoDTO struct {
	Nombre           string  `json:"nombre"`
	ComisionSobre100 float64 `json:"comision_sobre_100"`
}
