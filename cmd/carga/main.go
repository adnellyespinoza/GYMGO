// Carga es una herramienta de demostración de la concurrencia de GymGo.
//
// Lanza muchas solicitudes SIMULTÁNEAS contra un servidor en ejecución y
// comprueba que los datos queden correctos. Pensada para el video.
//
//	Terminal 1:   go run .
//	Terminal 2:   go run ./cmd/carga
//	              go run ./cmd/carga -socios 100 -cupo 10 -pagos 200
//
// Cada fase termina con OK si el sistema se comportó bien y con FALLO si algún
// dato quedó mal. El programa termina con código 1 si hubo algún fallo.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"
)

func main() {
	base := flag.String("url", "http://localhost:8080", "dirección del servidor GymGo")
	nSocios := flag.Int("socios", 60, "cantidad de socios que actúan a la vez")
	cupo := flag.Int("cupo", 10, "cupo de la clase por la que compiten los socios")
	nPagos := flag.Int("pagos", 100, "cantidad de pagos simultáneos de $10")
	flag.Parse()

	if *cupo >= *nSocios {
		fmt.Println("Para que haya competencia, -cupo debe ser menor que -socios.")
		os.Exit(2)
	}

	c := &cliente{base: *base, http: &http.Client{
		Timeout:   30 * time.Second,
		Transport: &http.Transport{MaxIdleConnsPerHost: 500},
	}}
	if codigo, _ := c.pedir("GET", "/salud", nil); codigo != http.StatusOK {
		fmt.Printf("No se pudo conectar con %s. ¿Está corriendo el servidor? (go run .)\n", *base)
		os.Exit(2)
	}

	fmt.Printf("Servidor: %s\n", *base)
	fmt.Printf("Socios simultáneos: %d | Cupo de la clase: %d | Pagos simultáneos: %d\n", *nSocios, *cupo, *nPagos)

	r := &resultados{}
	asegurarPlanMensual(c)
	desplazamiento := int(time.Now().UnixNano() % 900000) // para que las cédulas no choquen entre ejecuciones

	// ---- Fase 1: altas simultáneas -----------------------------------------
	titulo("Fase 1: %d altas de socios al mismo tiempo", *nSocios)
	var (
		mu  sync.Mutex
		ids = make([]int, 0, *nSocios)
	)
	codigos1 := paralelo(*nSocios, func(i int) int {
		codigo, cuerpo := c.pedir("POST", "/socios", map[string]string{
			"nombre": fmt.Sprintf("Socio Carga %d", i+1),
			"cedula": cedula(desplazamiento + i),
			"correo": fmt.Sprintf("carga%d@correo.com", i+1),
		})
		if codigo == http.StatusCreated {
			var socio struct {
				ID int `json:"id"`
			}
			if json.Unmarshal(cuerpo, &socio) == nil {
				mu.Lock()
				ids = append(ids, socio.ID)
				mu.Unlock()
			}
		}
		return codigo
	})
	mostrar(codigos1)
	sort.Ints(ids)
	r.comprobar("todas las altas respondieron 201", codigos1[http.StatusCreated] == *nSocios)
	r.comprobar("los ids son únicos (ningún id repetido)", sinRepetidos(ids))

	// ---- Fase 2: membresías simultáneas ------------------------------------
	titulo("Fase 2: %d membresías asignadas al mismo tiempo", len(ids))
	inicio := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	codigos2 := paralelo(len(ids), func(i int) int {
		codigo, _ := c.pedir("POST", fmt.Sprintf("/socios/%d/membresia", ids[i]), map[string]string{"plan": "mensual", "inicio": inicio})
		return codigo
	})
	mostrar(codigos2)
	r.comprobar("todas las membresías respondieron 201", codigos2[http.StatusCreated] == len(ids))

	// ---- Fase 3: competencia por el cupo de una clase ----------------------
	titulo("Fase 3: %d socios reservan A LA VEZ una clase de %d cupos", len(ids), *cupo)
	horario := time.Now().AddDate(0, 0, 1).Format(time.RFC3339)
	var clase struct {
		ID int `json:"id"`
	}
	_, cuerpo := c.pedir("POST", "/clases", map[string]any{"nombre": "Spinning (carga)", "cupo": *cupo, "horario": horario})
	_ = json.Unmarshal(cuerpo, &clase)
	codigos3 := paralelo(len(ids), func(i int) int {
		codigo, _ := c.pedir("POST", fmt.Sprintf("/clases/%d/reservas", clase.ID), map[string]int{"socio_id": ids[i]})
		return codigo
	})
	mostrar(codigos3)
	r.comprobar(fmt.Sprintf("exactamente %d reservas aceptadas (201)", *cupo), codigos3[http.StatusCreated] == *cupo)
	r.comprobar(fmt.Sprintf("las otras %d fueron rechazadas por falta de cupo (409)", len(ids)-*cupo), codigos3[http.StatusConflict] == len(ids)-*cupo)
	var claseFinal struct {
		Inscritos        []int `json:"inscritos"`
		CuposDisponibles int   `json:"cupos_disponibles"`
	}
	_, cuerpo = c.pedir("GET", fmt.Sprintf("/clases/%d", clase.ID), nil)
	_ = json.Unmarshal(cuerpo, &claseFinal)
	fmt.Printf("   La clase quedó con %d inscritos y %d cupos libres.\n", len(claseFinal.Inscritos), claseFinal.CuposDisponibles)
	r.comprobar("la clase no se sobrevendió (inscritos = cupo, sin repetidos)", len(claseFinal.Inscritos) == *cupo && claseFinal.CuposDisponibles == 0 && sinRepetidos(sorted(claseFinal.Inscritos)))

	// ---- Fase 4: pagos simultáneos -----------------------------------------
	titulo("Fase 4: %d pagos de $10 al mismo tiempo", *nPagos)
	antes := ingresosTotales(c)
	codigos4 := paralelo(*nPagos, func(i int) int {
		codigo, _ := c.pedir("POST", "/pagos", map[string]any{"socio_id": ids[i%len(ids)], "monto": 10, "metodo": "efectivo"})
		return codigo
	})
	mostrar(codigos4)
	despues := ingresosTotales(c)
	fmt.Printf("   Ingresos antes: $%.2f | después: $%.2f | diferencia: $%.2f (esperado: $%.2f)\n", antes, despues, despues-antes, float64(*nPagos)*10)
	r.comprobar("todos los pagos respondieron 201", codigos4[http.StatusCreated] == *nPagos)
	r.comprobar("la suma de ingresos aumentó exactamente lo cobrado (no se perdió ningún pago)", abs(despues-antes-float64(*nPagos)*10) < 0.005)

	// ---- Fase 5: la misma cédula a la vez ----------------------------------
	titulo("Fase 5: %d intentos de registrar la MISMA cédula a la vez", *nSocios)
	repetida := cedula(desplazamiento + *nSocios + 1)
	codigos5 := paralelo(*nSocios, func(i int) int {
		codigo, _ := c.pedir("POST", "/socios", map[string]string{
			"nombre": fmt.Sprintf("Intento Repetido %d", i+1),
			"cedula": repetida,
			"correo": fmt.Sprintf("repetido%d@correo.com", i+1),
		})
		return codigo
	})
	mostrar(codigos5)
	r.comprobar("solo uno fue aceptado (201)", codigos5[http.StatusCreated] == 1)
	r.comprobar("los demás fueron rechazados por cédula repetida (409)", codigos5[http.StatusConflict] == *nSocios-1)

	// ---- Resumen -------------------------------------------------------------
	fmt.Println()
	fmt.Println("==================== RESUMEN ====================")
	r.imprimir()
	if r.fallos > 0 {
		os.Exit(1)
	}
}

// ---------------------------------------------------------------------------
// Cliente HTTP y utilidades
// ---------------------------------------------------------------------------

type cliente struct {
	base string
	http *http.Client
}

// pedir envía una petición y devuelve el código y el cuerpo de la respuesta.
func (c *cliente) pedir(metodo, ruta string, cuerpo any) (int, []byte) {
	var lector io.Reader
	if cuerpo != nil {
		datos, err := json.Marshal(cuerpo)
		if err != nil {
			return 0, nil
		}
		lector = bytes.NewReader(datos)
	}
	peticion, err := http.NewRequest(metodo, c.base+ruta, lector)
	if err != nil {
		return 0, nil
	}
	respuesta, err := c.http.Do(peticion)
	if err != nil {
		return 0, []byte(err.Error())
	}
	defer respuesta.Body.Close()
	datos, _ := io.ReadAll(respuesta.Body)
	return respuesta.StatusCode, datos
}

// paralelo lanza n goroutines que arrancan TODAS a la vez (barrera de salida)
// y devuelve cuántas respuestas hubo de cada código de estado.
func paralelo(n int, tarea func(i int) int) map[int]int {
	var (
		cuentas = make(map[int]int)
		mu      sync.Mutex
		listas  sync.WaitGroup
		fin     sync.WaitGroup
		salida  = make(chan struct{})
	)
	for i := 0; i < n; i++ {
		listas.Add(1)
		fin.Add(1)
		go func(i int) {
			defer fin.Done()
			listas.Done()
			<-salida
			codigo := tarea(i)
			mu.Lock()
			cuentas[codigo]++
			mu.Unlock()
		}(i)
	}
	listas.Wait()
	close(salida)
	fin.Wait()
	return cuentas
}

func mostrar(cuentas map[int]int) {
	codigos := make([]int, 0, len(cuentas))
	for codigo := range cuentas {
		codigos = append(codigos, codigo)
	}
	sort.Ints(codigos)
	fmt.Print("   Respuestas:")
	for _, codigo := range codigos {
		fmt.Printf("  %d x código %d", cuentas[codigo], codigo)
	}
	fmt.Println()
}

func titulo(formato string, args ...any) {
	fmt.Printf("\n>>> "+formato+"\n", args...)
}

// resultados acumula las comprobaciones para el resumen final.
type resultados struct {
	lineas []string
	fallos int
}

func (r *resultados) comprobar(descripcion string, correcto bool) {
	estado := "OK   "
	if !correcto {
		estado = "FALLO"
		r.fallos++
	}
	linea := fmt.Sprintf("[%s] %s", estado, descripcion)
	r.lineas = append(r.lineas, linea)
	fmt.Println("   " + linea)
}

func (r *resultados) imprimir() {
	for _, linea := range r.lineas {
		fmt.Println(linea)
	}
	fmt.Println()
	if r.fallos == 0 {
		fmt.Printf("Todas las comprobaciones pasaron (%d de %d).\n", len(r.lineas), len(r.lineas))
		return
	}
	fmt.Printf("FALLARON %d de %d comprobaciones.\n", r.fallos, len(r.lineas))
}

func asegurarPlanMensual(c *cliente) {
	codigo, _ := c.pedir("POST", "/planes", map[string]any{"nombre": "mensual", "precio": 30, "duracion_dias": 30})
	if codigo != http.StatusCreated && codigo != http.StatusConflict {
		fmt.Printf("No se pudo preparar el plan mensual (código %d).\n", codigo)
		os.Exit(2)
	}
}

func ingresosTotales(c *cliente) float64 {
	_, cuerpo := c.pedir("GET", "/reportes/ingresos", nil)
	var ingresos struct {
		Total float64 `json:"total"`
	}
	_ = json.Unmarshal(cuerpo, &ingresos)
	return ingresos.Total
}

func sinRepetidos(ordenados []int) bool {
	for i := 1; i < len(ordenados); i++ {
		if ordenados[i] == ordenados[i-1] {
			return false
		}
	}
	return true
}

func sorted(valores []int) []int {
	copia := append([]int(nil), valores...)
	sort.Ints(copia)
	return copia
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// cedula genera una cédula ecuatoriana válida (provincia 09) para el número n:
// prefijo 09, n con ceros a la izquierda y dígito verificador módulo 10.
func cedula(n int) string {
	base := fmt.Sprintf("09%07d", n)
	suma := 0
	for i := 0; i < 9; i++ {
		valor := int(base[i] - '0')
		if i%2 == 0 {
			valor *= 2
			if valor > 9 {
				valor -= 9
			}
		}
		suma += valor
	}
	return fmt.Sprintf("%s%d", base, (10-suma%10)%10)
}
