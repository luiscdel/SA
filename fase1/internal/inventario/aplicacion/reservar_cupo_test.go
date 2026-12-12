package aplicacion_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/inventario/adaptadores/memoria"
	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/inventario/aplicacion"
	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/inventario/dominio"
)

const (
	zonaID      = "zona-1"
	eventoID    = "evento-1"
	solicitudes = 200
)

type relojFijo struct{ t time.Time }

func (r relojFijo) Ahora() time.Time { return r.t }

type idsSecuenciales struct{ n atomic.Int64 }

func (g *idsSecuenciales) Nuevo() string { return fmt.Sprintf("reserva-%04d", g.n.Add(1)) }

func montar(capacidad int) (aplicacion.ReservarCupo, *memoria.Almacen) {
	alm := memoria.NuevoAlmacen(dominio.ZonaAforo{ID: zonaID, EventoID: eventoID, Nombre: "General", Capacidad: capacidad})
	cu := aplicacion.NuevoReservarCupo(alm, alm, alm,
		relojFijo{time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)}, &idsSecuenciales{},
		aplicacion.Config{TTL: 10 * time.Minute, MaxCuposPorReserva: 6})
	return cu, alm
}

// lanza n solicitudes a la vez, cada una de un comprador distinto, y cuenta resultados.
func rafaga(t *testing.T, cu aplicacion.ReservarCupo, n, cantidad int) (exitos, agotados, otros int) {
	t.Helper()
	var wg sync.WaitGroup
	var ok, ag, ot atomic.Int64
	inicio := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-inicio // todas arrancan juntas
			_, err := cu.Ejecutar(context.Background(), aplicacion.ReservarCupoCmd{
				CompradorID: fmt.Sprintf("u%03d", i), ZonaID: zonaID, Cantidad: cantidad,
				IdempotencyKey: fmt.Sprintf("k%03d", i),
			})
			switch {
			case err == nil:
				ok.Add(1)
			case errors.Is(err, dominio.ErrAforoAgotado):
				ag.Add(1)
			default:
				t.Errorf("error inesperado (no debe ser un 500): %v", err)
				ot.Add(1)
			}
		}(i)
	}
	close(inicio)
	wg.Wait()
	return int(ok.Load()), int(ag.Load()), int(ot.Load())
}

// Caso 1 del plan: capacidad 1, 200 solicitudes, exactamente 1 éxito.
func TestRafagaCapacidadUno(t *testing.T) {
	cu, alm := montar(1)
	exitos, agotados, otros := rafaga(t, cu, solicitudes, 1)

	if exitos != 1 || agotados != solicitudes-1 || otros != 0 {
		t.Fatalf("exitos=%d agotados=%d otros=%d", exitos, agotados, otros)
	}
	verificarEstado(t, alm, 1)
}

// Caso 2 del plan: capacidad N, exactamente N éxitos y reservados = N.
func TestRafagaCapacidadN(t *testing.T) {
	const n = 50
	cu, alm := montar(n)
	exitos, agotados, otros := rafaga(t, cu, solicitudes, 1)

	if exitos != n || agotados != solicitudes-n || otros != 0 {
		t.Fatalf("exitos=%d agotados=%d otros=%d", exitos, agotados, otros)
	}
	verificarEstado(t, alm, n)
}

// Con cantidad > 1 la suma reservada nunca puede pasar de la capacidad.
func TestRafagaConCantidadMayorAUno(t *testing.T) {
	cu, alm := montar(10)
	exitos, _, otros := rafaga(t, cu, solicitudes, 3) // caben 3 reservas de 3 cupos

	if exitos != 3 || otros != 0 {
		t.Fatalf("exitos=%d otros=%d", exitos, otros)
	}
	verificarEstado(t, alm, 9)
}

func verificarEstado(t *testing.T, alm *memoria.Almacen, reservados int) {
	t.Helper()
	z, err := alm.Zona(zonaID)
	if err != nil {
		t.Fatal(err)
	}
	if z.Reservados != reservados || !z.InvarianteOK() {
		t.Fatalf("zona = %+v, quería reservados=%d", z, reservados)
	}
	// Cada reserva exitosa dejó exactamente un evento en la outbox.
	if got := len(alm.Eventos()); got != alm.TotalReservas() {
		t.Fatalf("eventos=%d reservas=%d: deben coincidir", got, alm.TotalReservas())
	}
}

// Un reintento secuencial con la misma clave devuelve la reserva original.
func TestIdempotencyKeyReintento(t *testing.T) {
	cu, alm := montar(10)
	cmd := aplicacion.ReservarCupoCmd{CompradorID: "u1", ZonaID: zonaID, Cantidad: 2, IdempotencyKey: "abc"}

	r1, err := cu.Ejecutar(context.Background(), cmd)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := cu.Ejecutar(context.Background(), cmd)
	if err != nil {
		t.Fatal(err)
	}
	if r1.ID != r2.ID {
		t.Fatalf("reserva_id distinto: %s vs %s", r1.ID, r2.ID)
	}
	if z, _ := alm.Zona(zonaID); z.Reservados != 2 {
		t.Fatalf("reservados = %d, quería 2 (el reintento no debe descontar aforo)", z.Reservados)
	}
	if len(alm.Eventos()) != 1 {
		t.Fatalf("eventos = %d, quería 1", len(alm.Eventos()))
	}
}

// Reintentos SIMULTÁNEOS con la misma clave: todos reciben la misma reserva, el
// aforo se descuenta una sola vez y las transacciones perdedoras hacen rollback.
func TestIdempotencyKeyConcurrente(t *testing.T) {
	cu, alm := montar(10)
	cmd := aplicacion.ReservarCupoCmd{CompradorID: "u1", ZonaID: zonaID, Cantidad: 3, IdempotencyKey: "misma"}

	ids := make(chan string, solicitudes)
	var wg sync.WaitGroup
	inicio := make(chan struct{})
	for i := 0; i < solicitudes; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-inicio
			r, err := cu.Ejecutar(context.Background(), cmd)
			if err != nil {
				t.Errorf("error: %v", err)
				return
			}
			ids <- r.ID
		}()
	}
	close(inicio)
	wg.Wait()
	close(ids)

	vistos := map[string]int{}
	for id := range ids {
		vistos[id]++
	}
	if len(vistos) != 1 {
		t.Fatalf("se crearon %d reservas distintas: %v", len(vistos), vistos)
	}
	if z, _ := alm.Zona(zonaID); z.Reservados != 3 {
		t.Fatalf("reservados = %d, quería 3 (rollback de las transacciones perdedoras)", z.Reservados)
	}
	if alm.TotalReservas() != 1 || len(alm.Eventos()) != 1 {
		t.Fatalf("reservas=%d eventos=%d, quería 1 y 1", alm.TotalReservas(), len(alm.Eventos()))
	}
}

// La misma clave de DOS compradores distintos no colisiona.
func TestIdempotencyKeyEsPorComprador(t *testing.T) {
	cu, _ := montar(10)
	a, err := cu.Ejecutar(context.Background(), aplicacion.ReservarCupoCmd{CompradorID: "u1", ZonaID: zonaID, Cantidad: 1, IdempotencyKey: "k"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := cu.Ejecutar(context.Background(), aplicacion.ReservarCupoCmd{CompradorID: "u2", ZonaID: zonaID, Cantidad: 1, IdempotencyKey: "k"})
	if err != nil {
		t.Fatal(err)
	}
	if a.ID == b.ID {
		t.Fatal("compradores distintos no pueden compartir reserva")
	}
}

func TestValidaciones(t *testing.T) {
	cu, alm := montar(10)
	largo := string(make([]byte, 129))
	casos := map[string]struct {
		cmd    aplicacion.ReservarCupoCmd
		quiero error
	}{
		"sin comprador":          {aplicacion.ReservarCupoCmd{ZonaID: zonaID, Cantidad: 1, IdempotencyKey: "k"}, dominio.ErrArgumentoInvalido},
		"sin zona":               {aplicacion.ReservarCupoCmd{CompradorID: "u", Cantidad: 1, IdempotencyKey: "k"}, dominio.ErrArgumentoInvalido},
		"sin clave":              {aplicacion.ReservarCupoCmd{CompradorID: "u", ZonaID: zonaID, Cantidad: 1}, dominio.ErrArgumentoInvalido},
		"clave muy larga":        {aplicacion.ReservarCupoCmd{CompradorID: "u", ZonaID: zonaID, Cantidad: 1, IdempotencyKey: largo}, dominio.ErrArgumentoInvalido},
		"cantidad cero":          {aplicacion.ReservarCupoCmd{CompradorID: "u", ZonaID: zonaID, Cantidad: 0, IdempotencyKey: "k"}, dominio.ErrCantidadInvalida},
		"cantidad sobre el tope": {aplicacion.ReservarCupoCmd{CompradorID: "u", ZonaID: zonaID, Cantidad: 7, IdempotencyKey: "k"}, dominio.ErrCantidadInvalida},
		"zona inexistente":       {aplicacion.ReservarCupoCmd{CompradorID: "u", ZonaID: "no-existe", Cantidad: 1, IdempotencyKey: "k"}, dominio.ErrZonaNoEncontrada},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			_, err := cu.Ejecutar(context.Background(), c.cmd)
			if !errors.Is(err, c.quiero) {
				t.Fatalf("err = %v, quería %v", err, c.quiero)
			}
		})
	}
	if z, _ := alm.Zona(zonaID); z.Reservados != 0 || alm.TotalReservas() != 0 {
		t.Fatal("una solicitud inválida no debe dejar rastro")
	}
}

func TestReservaTrasLiberarVuelveAHaberCupo(t *testing.T) {
	// Complementa la compensación: tras liberar, el cupo se puede volver a vender.
	z := dominio.ZonaAforo{Capacidad: 1}
	if err := z.Reservar(1); err != nil {
		t.Fatal(err)
	}
	if err := z.Reservar(1); !errors.Is(err, dominio.ErrAforoAgotado) {
		t.Fatalf("err = %v", err)
	}
	if err := z.LiberarReservados(1); err != nil {
		t.Fatal(err)
	}
	if err := z.Reservar(1); err != nil {
		t.Fatalf("tras liberar debe haber cupo: %v", err)
	}
}

func TestDisponibilidadYObtenerReserva(t *testing.T) {
	cu, alm := montar(5)
	r, err := cu.Ejecutar(context.Background(), aplicacion.ReservarCupoCmd{CompradorID: "u", ZonaID: zonaID, Cantidad: 2, IdempotencyKey: "k"})
	if err != nil {
		t.Fatal(err)
	}

	disp := aplicacion.NuevoObtenerDisponibilidad(alm)
	zonas, err := disp.Ejecutar(context.Background(), eventoID)
	if err != nil || len(zonas) != 1 || zonas[0].Disponibles() != 3 {
		t.Fatalf("zonas=%+v err=%v", zonas, err)
	}
	if _, err := disp.Ejecutar(context.Background(), "otro"); !errors.Is(err, dominio.ErrEventoNoEncontrado) {
		t.Fatalf("err = %v", err)
	}
	if _, err := disp.Ejecutar(context.Background(), ""); !errors.Is(err, dominio.ErrArgumentoInvalido) {
		t.Fatalf("err = %v", err)
	}

	obt := aplicacion.NuevoObtenerReserva(alm)
	got, err := obt.Ejecutar(context.Background(), r.ID)
	if err != nil || got.ID != r.ID || got.EventoID != eventoID {
		t.Fatalf("got=%+v err=%v", got, err)
	}
	if _, err := obt.Ejecutar(context.Background(), "no-existe"); !errors.Is(err, dominio.ErrReservaNoEncontrada) {
		t.Fatalf("err = %v", err)
	}
}
