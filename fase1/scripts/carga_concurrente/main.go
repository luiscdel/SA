package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/inventario/adaptadores/memoria"
	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/inventario/aplicacion"
	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/inventario/dominio"
)

const (
	zonaID      = "zona-carga"
	eventoID    = "evento-carga"
	solicitudes = 200
)

type reloj struct{}

func (reloj) Ahora() time.Time { return time.Now().UTC() }

type generadorIDs struct{ n atomic.Int64 }

func (g *generadorIDs) Nuevo() string {
	return fmt.Sprintf("reserva-carga-%04d", g.n.Add(1))
}

func main() {
	capacidad := flag.Int("capacidad", 1, "cupos disponibles en la zona")
	cantidad := flag.Int("cantidad", 1, "cupos solicitados por cada comprador")
	flag.Parse()

	if *capacidad < 0 {
		fmt.Fprintln(os.Stderr, "capacidad debe ser mayor o igual a cero")
		os.Exit(2)
	}
	if *cantidad < 1 {
		fmt.Fprintln(os.Stderr, "cantidad debe ser mayor a cero")
		os.Exit(2)
	}

	almacen := memoria.NuevoAlmacen(dominio.ZonaAforo{
		ID: zonaID, EventoID: eventoID, Nombre: "Carga", Capacidad: *capacidad,
	})
	casoUso := aplicacion.NuevoReservarCupo(
		almacen, almacen, almacen, reloj{}, &generadorIDs{}, aplicacion.Config{
			TTL: 10 * time.Minute, MaxCuposPorReserva: 6,
		},
	)

	inicio := make(chan struct{})
	var wg sync.WaitGroup
	var exitosos, agotados, otros atomic.Int64

	for i := 0; i < solicitudes; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-inicio
			_, err := casoUso.Ejecutar(context.Background(), aplicacion.ReservarCupoCmd{
				CompradorID:    fmt.Sprintf("comprador-%03d", i),
				ZonaID:         zonaID,
				Cantidad:       *cantidad,
				IdempotencyKey: fmt.Sprintf("carga-%03d", i),
			})
			switch {
			case err == nil:
				exitosos.Add(1)
			case errors.Is(err, dominio.ErrAforoAgotado):
				agotados.Add(1)
			default:
				otros.Add(1)
				fmt.Fprintf(os.Stderr, "error inesperado: %v\n", err)
			}
		}(i)
	}

	close(inicio)
	wg.Wait()

	zona, err := almacen.Zona(zonaID)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	exitosEsperados := (*capacidad) / (*cantidad)
	if exitosEsperados > solicitudes {
		exitosEsperados = solicitudes
	}

	exitos := exitosos.Load()
	fmt.Printf("capacidad=%d cantidad=%d exitos=%d agotados=%d otros=%d reservados=%d reservas=%d eventos=%d\n",
		*capacidad, *cantidad, exitos, agotados.Load(), otros.Load(), zona.Reservados,
		almacen.TotalReservas(), len(almacen.Eventos()))

	if int(exitos) != exitosEsperados || agotados.Load()+exitos+otros.Load() != solicitudes || otros.Load() != 0 {
		fmt.Fprintf(os.Stderr, "falló la carga: se esperaban %d éxitos\n", exitosEsperados)
		os.Exit(1)
	}
	if zona.Reservados != exitosEsperados*(*cantidad) || !zona.InvarianteOK() {
		fmt.Fprintln(os.Stderr, "falló el invariante de aforo")
		os.Exit(1)
	}
	if len(almacen.Eventos()) != almacen.TotalReservas() {
		fmt.Fprintln(os.Stderr, "reservas y eventos en outbox no coinciden")
		os.Exit(1)
	}
}
