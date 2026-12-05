package eventos

import (
	"encoding/json"
	"testing"
)

func TestCatalogoVacioDevuelveArregloJSON(t *testing.T) {
	var almacen Almacen

	datos, err := json.Marshal(almacen.Listar())
	if err != nil {
		t.Fatal(err)
	}
	if string(datos) != "[]" {
		t.Fatalf("listado vacío: se esperaba [], se obtuvo %s", datos)
	}
}

func TestCrearYListarEvento(t *testing.T) {
	var almacen Almacen
	solicitud := CrearEventoSolicitud{
		Nombre: "Concierto USAC",
		Fecha:  "2026-12-05",
	}

	creado, err := almacen.Crear(solicitud)
	if err != nil {
		t.Fatal(err)
	}
	if creado.ID == "" || creado.Estado != "activo" ||
		creado.Nombre != solicitud.Nombre || creado.Fecha != solicitud.Fecha {
		t.Fatalf("evento creado con datos inesperados: %+v", creado)
	}

	lista := almacen.Listar()
	if len(lista) != 1 || lista[0] != creado {
		t.Fatalf("se esperaba únicamente el evento creado, se obtuvo %+v", lista)
	}

	lista[0].Estado = "cancelado"
	if almacen.Listar()[0].Estado != "activo" {
		t.Fatal("modificar el listado alteró el evento almacenado")
	}
}

func TestCrearRechazaDatosInvalidos(t *testing.T) {
	casos := []CrearEventoSolicitud{
		{Nombre: "", Fecha: "2026-12-05"},
		{Nombre: "Concierto USAC", Fecha: "2026-02-30"},
	}

	for _, solicitud := range casos {
		var almacen Almacen
		if _, err := almacen.Crear(solicitud); err == nil {
			t.Errorf("se esperaba un error para %+v", solicitud)
		}
		if len(almacen.Listar()) != 0 {
			t.Errorf("se guardó un evento inválido: %+v", solicitud)
		}
	}
}

func TestCancelarConservaElEventoYRespetaElID(t *testing.T) {
	var almacen Almacen

	primero, err := almacen.Crear(CrearEventoSolicitud{
		Nombre: "Concierto USAC",
		Fecha:  "2026-12-05",
	})
	if err != nil {
		t.Fatal(err)
	}

	segundo, err := almacen.Crear(CrearEventoSolicitud{
		Nombre: "Festival",
		Fecha:  "2026-12-06",
	})
	if err != nil {
		t.Fatal(err)
	}

	esperado := segundo
	esperado.Estado = "cancelado"

	for intento := 1; intento <= 2; intento++ {
		cancelado, encontrado := almacen.Cancelar(segundo.ID)
		if !encontrado || cancelado != esperado {
			t.Fatalf("cancelación %d: se esperaba %+v, se obtuvo %+v (encontrado=%t)",
				intento, esperado, cancelado, encontrado)
		}
	}

	consultado, encontrado := almacen.Obtener(segundo.ID)
	if !encontrado || consultado != esperado {
		t.Fatalf("consulta después de cancelar: %+v (encontrado=%t)", consultado, encontrado)
	}

	lista := almacen.Listar()
	if len(lista) != 2 || lista[0] != primero || lista[1] != esperado {
		t.Fatalf("listado inesperado después de cancelar: %+v", lista)
	}
}

func TestIDInexistenteConservaElCatalogo(t *testing.T) {
	var almacen Almacen

	original, err := almacen.Crear(CrearEventoSolicitud{
		Nombre: "Concierto USAC",
		Fecha:  "2026-12-05",
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, encontrado := almacen.Obtener("inexistente"); encontrado {
		t.Fatal("Obtener indicó que existe un ID desconocido")
	}
	if _, encontrado := almacen.Cancelar("inexistente"); encontrado {
		t.Fatal("Cancelar indicó que existe un ID desconocido")
	}

	lista := almacen.Listar()
	if len(lista) != 1 || lista[0] != original {
		t.Fatalf("intentar cancelar un ID desconocido modificó el catálogo: %+v", lista)
	}
}
