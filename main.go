// GymGo — Sistema de gestión de gimnasio como aplicación web.
//
// Inicia un servidor HTTP con los servicios JSON del sistema.
//
//	go run .                 # escucha en :8080
//	go run . -addr :9000     # otro puerto
//	PORT=9000 go run .       # también se puede con la variable de entorno PORT
//
// La demostración por consola de la Etapa 2 sigue disponible en cmd/demo.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gymgo/internal/api"
	"gymgo/internal/gimnasio"
)

func main() {
	direccion := flag.String("addr", direccionPorDefecto(), "dirección donde escucha el servidor")
	flag.Parse()

	servicio, err := gimnasio.NewServicio(nil)
	if err != nil {
		log.Fatalf("no se pudo crear el servicio: %v", err)
	}
	sembrarPlanes(servicio)

	servidor := &http.Server{
		Addr:    *direccion,
		Handler: api.NuevoServidor(servicio, log.Default()),
		// Los tiempos límite protegen al servidor de clientes lentos o malintencionados
		// que dejarían conexiones abiertas para siempre.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Al recibir Ctrl+C (o una señal de terminación) se deja de aceptar
	// conexiones nuevas y se espera a que terminen las solicitudes en curso.
	ctx, detener := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer detener()
	go func() {
		<-ctx.Done()
		log.Println("apagando el servidor…")
		limite, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelar()
		if err := servidor.Shutdown(limite); err != nil {
			log.Printf("error al apagar: %v", err)
		}
	}()

	log.Printf("GymGo escuchando en http://localhost%s (Ctrl+C para detener)", puerto(*direccion))
	if err := servidor.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("el servidor se detuvo con error: %v", err)
	}
	log.Println("servidor detenido")
}

// direccionPorDefecto usa la variable PORT si existe y, si no, el puerto 8080.
func direccionPorDefecto() string {
	if puerto := os.Getenv("PORT"); puerto != "" {
		return ":" + puerto
	}
	return ":8080"
}

// puerto devuelve la dirección tal como se escribe tras «localhost».
func puerto(direccion string) string {
	if len(direccion) > 0 && direccion[0] == ':' {
		return direccion
	}
	return ":" + direccion
}

// sembrarPlanes crea los planes iniciales para que el sistema sea utilizable
// desde la primera solicitud.
func sembrarPlanes(servicio *gimnasio.Servicio) {
	planes := []struct {
		nombre string
		precio float64
		dias   int
	}{
		{"mensual", 30, 30},
		{"trimestral", 80, 90},
		{"anual", 300, 365},
	}
	for _, p := range planes {
		if _, err := servicio.CrearPlan(p.nombre, p.precio, p.dias); err != nil {
			log.Fatalf("no se pudo crear el plan %q: %v", p.nombre, err)
		}
	}
}
