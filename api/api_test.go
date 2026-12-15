package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// hacer envía una petición al manejador sin abrir un puerto real (httptest).
func hacer(t *testing.T, h http.Handler, metodo, ruta string, cuerpo any) *httptest.ResponseRecorder {
	t.Helper()
	var entrada bytes.Buffer
	if cuerpo != nil {
		if err := json.NewEncoder(&entrada).Encode(cuerpo); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(metodo, ruta, &entrada)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func esperar(t *testing.T, rec *httptest.ResponseRecorder, estado int) {
	t.Helper()
	if rec.Code != estado {
		t.Fatalf("estado esperado %d, se obtuvo %d (%s)", estado, rec.Code, rec.Body.String())
	}
}

func TestCrearYListarLibros(t *testing.T) {
	h := NuevoServidor().Manejador()
	esperar(t, hacer(t, h, "POST", "/libros", map[string]any{"titulo": "Dune", "autor": "Herbert", "genero": "Ficción", "precio": 15}), 201)
	rec := hacer(t, h, "GET", "/libros", nil)
	esperar(t, rec, 200)
	var libros []libroJSON
	json.Unmarshal(rec.Body.Bytes(), &libros)
	if len(libros) != 1 || libros[0].Titulo != "Dune" {
		t.Fatalf("lista inesperada: %+v", libros)
	}
}

func TestListaVaciaEsArregloNoNull(t *testing.T) {
	h := NuevoServidor().Manejador()
	rec := hacer(t, h, "GET", "/libros", nil)
	if got := rec.Body.String(); got != "[]\n" {
		t.Fatalf("se esperaba [] y se obtuvo %q", got)
	}
}

func TestErroresDeValidacionDuplicadoYNoEncontrado(t *testing.T) {
	h := NuevoServidor().Manejador()
	libro := map[string]any{"titulo": "Dune", "autor": "Herbert", "genero": "Ficción", "precio": 15}
	esperar(t, hacer(t, h, "POST", "/libros", map[string]any{"titulo": "X", "autor": "Y", "precio": -5}), 400)
	esperar(t, hacer(t, h, "POST", "/libros", libro), 201)
	esperar(t, hacer(t, h, "POST", "/libros", libro), 409)
	esperar(t, hacer(t, h, "GET", "/libros/99", nil), 404)
	esperar(t, hacer(t, h, "GET", "/libros/abc", nil), 400)
}

func TestJSONConCamposDesconocidosSeRechaza(t *testing.T) {
	h := NuevoServidor().Manejador()
	esperar(t, hacer(t, h, "POST", "/libros", map[string]any{"titulo": "A", "autor": "B", "hack": true}), 400)
}

func TestCambiarPrecioYEliminar(t *testing.T) {
	s := NuevoServidor()
	s.Sembrar()
	h := s.Manejador()
	esperar(t, hacer(t, h, "PUT", "/libros/1/precio", map[string]any{"precio": 20}), 200)
	esperar(t, hacer(t, h, "PUT", "/libros/1/precio", map[string]any{"precio": -1}), 400)
	esperar(t, hacer(t, h, "DELETE", "/libros/2", nil), 204)
	esperar(t, hacer(t, h, "DELETE", "/libros/2", nil), 404)
}

func TestBuscarConCriteriosCombinados(t *testing.T) {
	s := NuevoServidor()
	s.Sembrar()
	h := s.Manejador()
	rec := hacer(t, h, "GET", "/libros/buscar?genero=novela&max=20", nil)
	esperar(t, rec, 200)
	var libros []libroJSON
	json.Unmarshal(rec.Body.Bytes(), &libros)
	if len(libros) != 1 || libros[0].ID != 1 {
		t.Fatalf("resultado inesperado: %+v", libros)
	}
	esperar(t, hacer(t, h, "GET", "/libros/buscar?max=abc", nil), 400)
}

// Escenario de aceptación: un lector completo, de punta a punta.
func TestFlujoCompletoDeUnLector(t *testing.T) {
	s := NuevoServidor()
	s.Sembrar()
	h := s.Manejador()

	esperar(t, hacer(t, h, "POST", "/usuarios", map[string]any{"nombre": "Edward", "correo": "ed@mail.com"}), 201)
	esperar(t, hacer(t, h, "POST", "/usuarios", map[string]any{"nombre": "Otro", "correo": "ed@mail.com"}), 409)

	// Reseñar sin tener el libro no está permitido.
	esperar(t, hacer(t, h, "POST", "/resenas", map[string]any{"usuario_id": 1, "libro_id": 1, "calificacion": 5, "comentario": "x"}), 403)

	esperar(t, hacer(t, h, "POST", "/biblioteca", map[string]any{"usuario_id": 1, "libro_id": 1}), 201)
	esperar(t, hacer(t, h, "POST", "/biblioteca", map[string]any{"usuario_id": 1, "libro_id": 1}), 409)
	esperar(t, hacer(t, h, "POST", "/biblioteca", map[string]any{"usuario_id": 9, "libro_id": 1}), 404)

	esperar(t, hacer(t, h, "POST", "/resenas", map[string]any{"usuario_id": 1, "libro_id": 1, "calificacion": 4, "comentario": "bueno"}), 201)
	esperar(t, hacer(t, h, "POST", "/resenas", map[string]any{"usuario_id": 1, "libro_id": 1, "calificacion": 9, "comentario": "x"}), 400)

	rec := hacer(t, h, "GET", "/libros/1/promedio", nil)
	esperar(t, rec, 200)
	var prom struct{ Promedio float64 }
	json.Unmarshal(rec.Body.Bytes(), &prom)
	if prom.Promedio != 4 {
		t.Fatalf("promedio esperado 4, se obtuvo %v", prom.Promedio)
	}

	rec = hacer(t, h, "POST", "/lectura", map[string]any{"usuario_id": 1, "libro_id": 1, "total_paginas": 200, "pagina_actual": 50})
	esperar(t, rec, 200)
	var lec struct{ Porcentaje float64 }
	json.Unmarshal(rec.Body.Bytes(), &lec)
	if lec.Porcentaje != 25 {
		t.Fatalf("porcentaje esperado 25, se obtuvo %v", lec.Porcentaje)
	}
	esperar(t, hacer(t, h, "POST", "/lectura", map[string]any{"usuario_id": 1, "libro_id": 1, "total_paginas": 200, "pagina_actual": 500}), 400)
	esperar(t, hacer(t, h, "POST", "/lectura", map[string]any{"usuario_id": 1, "libro_id": 2, "total_paginas": 100, "pagina_actual": 5}), 403)

	rec = hacer(t, h, "GET", "/usuarios/1/biblioteca", nil)
	esperar(t, rec, 200)
	var suyos []libroJSON
	json.Unmarshal(rec.Body.Bytes(), &suyos)
	if len(suyos) != 1 {
		t.Fatalf("se esperaba 1 libro, hay %d", len(suyos))
	}

	esperar(t, hacer(t, h, "GET", "/usuarios/1", nil), 200)
	esperar(t, hacer(t, h, "GET", "/usuarios/7", nil), 404)
	esperar(t, hacer(t, h, "GET", "/reportes/generos", nil), 200)
}

// Prueba de concurrencia: 50 peticiones simultáneas. Con "go test -race" falla
// si falta el Mutex; con el Mutex, los 50 libros se guardan sin pérdidas.
func TestPeticionesConcurrentes(t *testing.T) {
	h := NuevoServidor().Manejador()
	var grupo sync.WaitGroup
	for i := 0; i < 50; i++ {
		grupo.Add(1)
		go func(n int) {
			defer grupo.Done()
			hacer(t, h, "POST", "/libros", map[string]any{"titulo": fmt.Sprintf("Libro %d", n), "autor": "Autor", "genero": "Prueba", "precio": 1})
			hacer(t, h, "GET", "/libros", nil)
		}(i)
	}
	grupo.Wait()
	rec := hacer(t, h, "GET", "/libros", nil)
	var libros []libroJSON
	json.Unmarshal(rec.Body.Bytes(), &libros)
	if len(libros) != 50 {
		t.Fatalf("se esperaban 50 libros, hay %d", len(libros))
	}
}
