// Package gimnasio es la capa de servicio de GymGo: une los módulos del dominio
// (socios, membresías, clases, asistencia y pagos) y los hace SEGUROS PARA LA
// CONCURRENCIA. La capa HTTP (paquete api) solo habla con este paquete.
//
// # Por qué existe este paquete
//
// Un servidor HTTP en Go atiende cada solicitud en su propia goroutine, así
// que muchas solicitudes pueden ejecutarse al mismo tiempo. Los módulos del
// dominio guardan su estado en maps y slices normales, y esas estructuras NO
// son seguras para uso concurrente: si dos goroutines escriben a la vez en un
// map, Go detiene el programa con «fatal error: concurrent map writes». Peor
// aún sería un error silencioso, como vender un cupo de clase dos veces.
//
// # Estrategia de concurrencia
//
// Un único sync.RWMutex protege TODO el estado del gimnasio:
//   - Las operaciones que modifican datos (registrar, reservar, pagar…) toman
//     el candado de escritura (Lock): entra una sola a la vez.
//   - Las consultas (listar, buscar…) toman el candado de lectura (RLock):
//     muchas pueden leer a la vez, pero ninguna mientras alguien escribe.
//
// Se eligió UN candado global y no uno por módulo porque varias reglas cruzan
// módulos. Reservar una clase, por ejemplo, consulta las membresías y modifica
// la clase; con candados separados habría que tomarlos en un orden fijo para
// evitar bloqueos mutuos (deadlocks), y una consulta podría ver un estado a
// medias. La contrapartida es que las escrituras se atienden de una en una; para
// un gimnasio (decenas de operaciones por segundo) es más que suficiente, y se
// gana simplicidad y corrección demostrable con «go test -race».
//
// Los módulos del dominio NO se modifican ni llevan candados: siguen siendo
// simples y fáciles de probar. Toda la protección vive aquí, en un solo lugar.
//
// # Qué devuelve
//
// Los métodos devuelven DTOs (copias con etiquetas json), nunca punteros a las
// entidades internas. Así ningún código fuera de este paquete puede tocar el
// estado compartido sin pasar por el candado.
package gimnasio

import (
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"gymgo/internal/asistencia"
	"gymgo/internal/clases"
	"gymgo/internal/membresias"
	"gymgo/internal/pagos"
	"gymgo/internal/socios"
	"gymgo/internal/validacion"
)

// finDeLosTiempos sirve como «sin límite superior» en los filtros por fecha.
var finDeLosTiempos = time.Date(9999, time.December, 31, 23, 59, 59, 0, time.UTC)

// Servicio es el punto de entrada único al sistema de gestión.
// Es seguro usarlo desde varias goroutines a la vez.
type Servicio struct {
	mu    sync.RWMutex // protege TODOS los campos de abajo
	reloj func() time.Time

	registro *socios.Registro
	gestor   *membresias.Gestor
	agenda   *clases.Agenda
	control  *asistencia.Control
	caja     *pagos.Caja

	// metodos asocia el texto que llega por JSON con la implementación de la
	// interfaz pagos.MetodoPago. Se llena al crear el servicio y después solo
	// se lee, por eso no necesita candado propio.
	metodos map[string]pagos.MetodoPago
}

// NewServicio crea un gimnasio vacío. El reloj permite que las pruebas fijen
// la fecha «de hoy»; si es nil se usa time.Now.
func NewServicio(reloj func() time.Time) (*Servicio, error) {
	if reloj == nil {
		reloj = time.Now
	}
	tarjeta, err := pagos.NewTarjeta(3.5)
	if err != nil {
		return nil, err
	}
	transferencia, err := pagos.NewTransferencia(0.5)
	if err != nil {
		return nil, err
	}

	registro := socios.NewRegistro()
	gestor := membresias.NewGestor(registro)
	return &Servicio{
		reloj:    reloj,
		registro: registro,
		gestor:   gestor,
		agenda:   clases.NewAgenda(gestor),
		control:  asistencia.NewControl(gestor),
		caja:     pagos.NewCaja(registro),
		metodos: map[string]pagos.MetodoPago{
			"efectivo":      pagos.NewEfectivo(),
			"tarjeta":       tarjeta,
			"transferencia": transferencia,
		},
	}, nil
}

// ---------------------------------------------------------------------------
// Socios
// ---------------------------------------------------------------------------

// RegistrarSocio da de alta a un socio nuevo.
func (s *Servicio) RegistrarSocio(nombre, cedula, correo string) (SocioDTO, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	socio, err := s.registro.Registrar(nombre, cedula, correo, s.reloj())
	if err != nil {
		return SocioDTO{}, err
	}
	return aSocioDTO(socio), nil
}

// ObtenerSocio devuelve un socio por id.
func (s *Servicio) ObtenerSocio(id int) (SocioDTO, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	socio, err := s.registro.Buscar(id)
	if err != nil {
		return SocioDTO{}, err
	}
	return aSocioDTO(socio), nil
}

// ListarSocios devuelve los socios activos, o todos si incluirBajas es true.
func (s *Servicio) ListarSocios(incluirBajas bool) []SocioDTO {
	s.mu.RLock()
	defer s.mu.RUnlock()

	origen := s.registro.ListarActivos()
	if incluirBajas {
		origen = s.registro.ListarTodos()
	}
	lista := make([]SocioDTO, 0, len(origen))
	for _, socio := range origen {
		lista = append(lista, aSocioDTO(socio))
	}
	return lista
}

// ActualizarSocio cambia el nombre y/o el correo. Un campo nil no se toca.
//
// La actualización es ATÓMICA: primero se validan los dos datos y solo si
// ambos son correctos se cambia alguno. Sin esto, un nombre válido con un
// correo inválido dejaría el nombre modificado a pesar del error.
func (s *Servicio) ActualizarSocio(id int, nombre, correo *string) (SocioDTO, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	socio, err := s.registro.Buscar(id)
	if err != nil {
		return SocioDTO{}, err
	}
	if nombre == nil && correo == nil {
		return SocioDTO{}, &validacion.ErrorCampo{Campo: "cuerpo", Motivo: "debe enviar al menos «nombre» o «correo»"}
	}
	if nombre != nil {
		if err := validacion.ValidarNombre(*nombre); err != nil {
			return SocioDTO{}, err
		}
	}
	if correo != nil {
		if err := validacion.ValidarCorreo(*correo); err != nil {
			return SocioDTO{}, err
		}
	}
	if nombre != nil {
		if err := socio.SetNombre(*nombre); err != nil {
			return SocioDTO{}, err
		}
	}
	if correo != nil {
		if err := socio.SetCorreo(*correo); err != nil {
			return SocioDTO{}, err
		}
	}
	return aSocioDTO(socio), nil
}

// DarDeBajaSocio marca al socio como inactivo y lo devuelve.
func (s *Servicio) DarDeBajaSocio(id int) (SocioDTO, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.registro.DarDeBaja(id); err != nil {
		return SocioDTO{}, err
	}
	socio, err := s.registro.Buscar(id)
	if err != nil {
		return SocioDTO{}, err
	}
	return aSocioDTO(socio), nil
}

// ReactivarSocio vuelve a activar a un socio dado de baja.
func (s *Servicio) ReactivarSocio(id int) (SocioDTO, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	socio, err := s.registro.Buscar(id)
	if err != nil {
		return SocioDTO{}, err
	}
	if err := socio.Reactivar(); err != nil {
		return SocioDTO{}, err
	}
	return aSocioDTO(socio), nil
}

// ---------------------------------------------------------------------------
// Planes y membresías
// ---------------------------------------------------------------------------

// CrearPlan agrega un plan al catálogo.
func (s *Servicio) CrearPlan(nombre string, precio float64, duracionDias int) (PlanDTO, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.gestor.CrearPlan(nombre, precio, duracionDias); err != nil {
		return PlanDTO{}, err
	}
	plan, err := s.gestor.Plan(nombre)
	if err != nil {
		return PlanDTO{}, err
	}
	return aPlanDTO(plan), nil
}

// ListarPlanes devuelve el catálogo ordenado por precio.
func (s *Servicio) ListarPlanes() []PlanDTO {
	s.mu.RLock()
	defer s.mu.RUnlock()

	origen := s.gestor.ListarPlanes()
	lista := make([]PlanDTO, 0, len(origen))
	for _, plan := range origen {
		lista = append(lista, aPlanDTO(plan))
	}
	return lista
}

// Cotizar calcula el precio de varios periodos de un plan aplicando una
// política de descuento: "ninguno" (o vacío), "permanencia" o "promocional"
// (esta última usa el porcentaje indicado). Cada texto se convierte en una
// implementación distinta de la interfaz membresias.Descuento y la
// cotización se calcula igual para todas: eso es polimorfismo.
func (s *Servicio) Cotizar(nombrePlan string, periodos int, tipo string, porcentaje float64) (CotizacionDTO, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	plan, err := s.gestor.Plan(nombrePlan)
	if err != nil {
		return CotizacionDTO{}, err
	}

	var descuento membresias.Descuento
	switch strings.ToLower(strings.TrimSpace(tipo)) {
	case "", "ninguno":
		descuento = membresias.SinDescuento{}
	case "permanencia":
		descuento = membresias.DescuentoPorPermanencia{}
	case "promocional":
		promo, err := membresias.NewDescuentoPromocional("promoción", porcentaje)
		if err != nil {
			return CotizacionDTO{}, err
		}
		descuento = promo
	default:
		return CotizacionDTO{}, &validacion.ErrorCampo{Campo: "descuento", Motivo: "debe ser ninguno, permanencia o promocional"}
	}

	total, err := plan.Cotizar(periodos, descuento)
	if err != nil {
		return CotizacionDTO{}, err
	}
	sinDescuento, err := plan.Cotizar(periodos, nil)
	if err != nil {
		return CotizacionDTO{}, err
	}
	return CotizacionDTO{
		Plan:              plan.Nombre(),
		Periodos:          periodos,
		Descuento:         descuento.Nombre(),
		TotalSinDescuento: sinDescuento,
		Total:             total,
	}, nil
}

// AsignarMembresia contrata un plan para un socio. Si inicio es el valor cero
// se usa la fecha de hoy.
func (s *Servicio) AsignarMembresia(idSocio int, plan string, inicio time.Time) (MembresiaDTO, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Se comprueba primero que el socio exista para responder «no encontrado»
	// y no el mensaje genérico de «socio no disponible».
	if _, err := s.registro.Buscar(idSocio); err != nil {
		return MembresiaDTO{}, err
	}
	hoy := s.reloj()
	if inicio.IsZero() {
		inicio = hoy
	}
	membresia, err := s.gestor.Asignar(idSocio, plan, inicio)
	if err != nil {
		return MembresiaDTO{}, err
	}
	return aMembresiaDTO(membresia, hoy), nil
}

// ObtenerMembresia devuelve la membresía de un socio.
func (s *Servicio) ObtenerMembresia(idSocio int) (MembresiaDTO, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, err := s.registro.Buscar(idSocio); err != nil {
		return MembresiaDTO{}, err
	}
	membresia, err := s.gestor.Membresia(idSocio)
	if err != nil {
		return MembresiaDTO{}, err
	}
	return aMembresiaDTO(membresia, s.reloj()), nil
}

// RenovarMembresia extiende la membresía de un socio un periodo más.
func (s *Servicio) RenovarMembresia(idSocio int) (MembresiaDTO, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, err := s.registro.Buscar(idSocio); err != nil {
		return MembresiaDTO{}, err
	}
	hoy := s.reloj()
	membresia, err := s.gestor.Renovar(idSocio, hoy)
	if err != nil {
		return MembresiaDTO{}, err
	}
	return aMembresiaDTO(membresia, hoy), nil
}

// ---------------------------------------------------------------------------
// Clases
// ---------------------------------------------------------------------------

// CrearClase programa una clase nueva.
func (s *Servicio) CrearClase(nombre string, cupo int, horario time.Time) (ClaseDTO, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	clase, err := s.agenda.Crear(nombre, cupo, horario)
	if err != nil {
		return ClaseDTO{}, err
	}
	return aClaseDTO(clase), nil
}

// ListarClases devuelve las clases ordenadas por horario.
func (s *Servicio) ListarClases() []ClaseDTO {
	s.mu.RLock()
	defer s.mu.RUnlock()

	origen := s.agenda.Listar()
	lista := make([]ClaseDTO, 0, len(origen))
	for _, clase := range origen {
		lista = append(lista, aClaseDTO(clase))
	}
	return lista
}

// ObtenerClase devuelve una clase por id.
func (s *Servicio) ObtenerClase(id int) (ClaseDTO, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	clase, err := s.agenda.Buscar(id)
	if err != nil {
		return ClaseDTO{}, err
	}
	return aClaseDTO(clase), nil
}

// ReservarCupo inscribe a un socio en una clase.
//
// Es la operación donde se nota la concurrencia: «verificar que hay cupo» y
// «ocuparlo» deben ocurrir sin que otra solicitud se cuele en medio. Como todo
// el método corre dentro del Lock, 50 solicitudes simultáneas por 5 cupos
// producen exactamente 5 reservas, nunca 6.
func (s *Servicio) ReservarCupo(idClase, idSocio int) (ClaseDTO, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, err := s.registro.Buscar(idSocio); err != nil {
		return ClaseDTO{}, err
	}
	if err := s.agenda.Reservar(idClase, idSocio); err != nil {
		return ClaseDTO{}, err
	}
	clase, err := s.agenda.Buscar(idClase)
	if err != nil {
		return ClaseDTO{}, err
	}
	return aClaseDTO(clase), nil
}

// CancelarReserva libera el cupo de un socio y devuelve la clase actualizada.
func (s *Servicio) CancelarReserva(idClase, idSocio int) (ClaseDTO, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.agenda.Cancelar(idClase, idSocio); err != nil {
		return ClaseDTO{}, err
	}
	clase, err := s.agenda.Buscar(idClase)
	if err != nil {
		return ClaseDTO{}, err
	}
	return aClaseDTO(clase), nil
}

// ---------------------------------------------------------------------------
// Asistencia
// ---------------------------------------------------------------------------

// RegistrarEntrada anota el ingreso de un socio. Si momento es el valor cero
// se usa la hora actual.
func (s *Servicio) RegistrarEntrada(idSocio int, momento time.Time) (VisitaDTO, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, err := s.registro.Buscar(idSocio); err != nil {
		return VisitaDTO{}, err
	}
	if momento.IsZero() {
		momento = s.reloj()
	}
	visita, err := s.control.RegistrarEntrada(idSocio, momento)
	if err != nil {
		return VisitaDTO{}, err
	}
	return aVisitaDTO(visita), nil
}

// RegistrarSalida cierra la visita abierta de un socio. Si momento es el valor
// cero se usa la hora actual.
func (s *Servicio) RegistrarSalida(idSocio int, momento time.Time) (VisitaDTO, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, err := s.registro.Buscar(idSocio); err != nil {
		return VisitaDTO{}, err
	}
	if momento.IsZero() {
		momento = s.reloj()
	}
	visita, err := s.control.RegistrarSalida(idSocio, momento)
	if err != nil {
		return VisitaDTO{}, err
	}
	return aVisitaDTO(visita), nil
}

// Asistencias devuelve las visitas de un socio cuya entrada cae entre desde y
// hasta (ambas incluidas). Una fecha cero significa «sin límite».
func (s *Servicio) Asistencias(idSocio int, desde, hasta time.Time) (AsistenciaDTO, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, err := s.registro.Buscar(idSocio); err != nil {
		return AsistenciaDTO{}, err
	}
	if hasta.IsZero() {
		hasta = finDeLosTiempos
	}
	visitas := make([]VisitaDTO, 0)
	for _, visita := range s.control.Historial(idSocio) {
		if !visita.Entrada().Before(desde) && !visita.Entrada().After(hasta) {
			visitas = append(visitas, aVisitaDTO(visita))
		}
	}
	return AsistenciaDTO{
		SocioID: idSocio,
		Total:   s.control.Contar(idSocio, desde, hasta),
		Visitas: visitas,
	}, nil
}

// Presentes devuelve cuántos socios están dentro del gimnasio ahora mismo.
func (s *Servicio) Presentes() PresentesDTO {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return PresentesDTO{Presentes: s.control.Presentes()}
}

// ---------------------------------------------------------------------------
// Pagos
// ---------------------------------------------------------------------------

// MetodosPago lista los métodos aceptados con la comisión que cobrarían sobre
// $100. La comisión se obtiene llamando a la interfaz pagos.MetodoPago, sin
// distinguir si el método es Efectivo, Tarjeta o Transferencia.
func (s *Servicio) MetodosPago() []MetodoPagoDTO {
	// metodos no cambia después de NewServicio, así que no necesita candado.
	lista := make([]MetodoPagoDTO, 0, len(s.metodos))
	for _, metodo := range s.metodos {
		lista = append(lista, MetodoPagoDTO{
			Nombre:           metodo.Nombre(),
			ComisionSobre100: redondear(metodo.Comision(100)),
		})
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].Nombre < lista[j].Nombre })
	return lista
}

// RegistrarPago cobra un monto a un socio con el método indicado
// ("efectivo", "tarjeta" o "transferencia"). Si fecha es el valor cero se usa
// la fecha actual.
func (s *Servicio) RegistrarPago(idSocio int, monto float64, metodo string, fecha time.Time) (PagoDTO, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	implementacion, existe := s.metodos[strings.ToLower(strings.TrimSpace(metodo))]
	if !existe {
		return PagoDTO{}, &validacion.ErrorCampo{Campo: "metodo", Motivo: "debe ser efectivo, tarjeta o transferencia"}
	}
	if fecha.IsZero() {
		fecha = s.reloj()
	}
	pago, err := s.caja.Registrar(idSocio, monto, implementacion, fecha)
	if err != nil {
		return PagoDTO{}, err
	}
	return aPagoDTO(pago), nil
}

// ObtenerPago devuelve un pago por su número.
func (s *Servicio) ObtenerPago(id int) (PagoDTO, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	pago, err := s.caja.Buscar(id)
	if err != nil {
		return PagoDTO{}, err
	}
	return aPagoDTO(pago), nil
}

// PagosDeSocio devuelve el historial de pagos de un socio.
func (s *Servicio) PagosDeSocio(idSocio int) ([]PagoDTO, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, err := s.registro.Buscar(idSocio); err != nil {
		return nil, err
	}
	origen := s.caja.PagosDeSocio(idSocio)
	lista := make([]PagoDTO, 0, len(origen))
	for _, pago := range origen {
		lista = append(lista, aPagoDTO(pago))
	}
	return lista, nil
}

// Comprobante devuelve el comprobante de texto de un pago.
func (s *Servicio) Comprobante(idPago int) (ComprobanteDTO, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	texto, err := s.caja.Comprobante(idPago)
	if err != nil {
		return ComprobanteDTO{}, err
	}
	return ComprobanteDTO{PagoID: idPago, Texto: texto}, nil
}

// Ingresos suma lo cobrado entre dos fechas y lo reparte por método de pago.
// Una fecha cero significa «sin límite».
func (s *Servicio) Ingresos(desde, hasta time.Time) IngresosDTO {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if hasta.IsZero() {
		hasta = finDeLosTiempos
	}
	reparto := make(map[string]float64)
	for metodo, total := range s.caja.IngresosPorMetodo(desde, hasta) {
		reparto[metodo] = redondear(total)
	}
	return IngresosDTO{
		Total:     redondear(s.caja.TotalIngresos(desde, hasta)),
		PorMetodo: reparto,
	}
}

// ---------------------------------------------------------------------------
// Conversión de entidades a DTO. Se llaman siempre con el candado tomado.
// ---------------------------------------------------------------------------

func aSocioDTO(socio *socios.Socio) SocioDTO {
	return SocioDTO{
		ID:        socio.ID(),
		Nombre:    socio.Nombre(),
		Cedula:    socio.Cedula(),
		Correo:    socio.Correo(),
		Activo:    socio.Activo(),
		FechaAlta: socio.FechaAlta(),
	}
}

func aPlanDTO(plan membresias.Plan) PlanDTO {
	return PlanDTO{Nombre: plan.Nombre(), Precio: plan.Precio(), DuracionDias: plan.DuracionDias()}
}

func aMembresiaDTO(m *membresias.Membresia, hoy time.Time) MembresiaDTO {
	return MembresiaDTO{
		SocioID:       m.IDSocio(),
		Plan:          m.Plan().Nombre(),
		Inicio:        m.Inicio(),
		Fin:           m.Fin(),
		Vigente:       m.Vigente(hoy),
		DiasRestantes: m.DiasRestantes(hoy),
	}
}

func aClaseDTO(clase *clases.Clase) ClaseDTO {
	inscritos := clase.Inscritos()
	if inscritos == nil {
		inscritos = []int{} // que el JSON muestre [] y no null
	}
	return ClaseDTO{
		ID:               clase.ID(),
		Nombre:           clase.Nombre(),
		Horario:          clase.Horario(),
		CupoMaximo:       clase.CupoMaximo(),
		CuposDisponibles: clase.CuposDisponibles(),
		Inscritos:        inscritos,
	}
}

func aVisitaDTO(visita *asistencia.Visita) VisitaDTO {
	dto := VisitaDTO{
		SocioID:          visita.IDSocio(),
		Entrada:          visita.Entrada(),
		Abierta:          visita.Abierta(),
		DuracionSegundos: int64(visita.Duracion().Seconds()),
	}
	if !visita.Abierta() {
		salida := visita.Salida()
		dto.Salida = &salida
	}
	return dto
}

func aPagoDTO(pago *pagos.Pago) PagoDTO {
	return PagoDTO{
		ID:       pago.ID(),
		SocioID:  pago.IDSocio(),
		Monto:    redondear(pago.Monto()),
		Comision: redondear(pago.Comision()),
		Total:    redondear(pago.Total()),
		Metodo:   pago.Metodo(),
		Fecha:    pago.Fecha(),
	}
}

// redondear deja un valor con dos decimales para que el JSON no muestre
// restos de punto flotante como 31.049999999999997.
func redondear(valor float64) float64 {
	return math.Round(valor*100) / 100
}
