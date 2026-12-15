// Package api expone los módulos del sistema como servicios web (net/http)
// que reciben y devuelven JSON (encoding/json).
package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"sync"

	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/biblioteca"
	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/busqueda"
	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/catalogo"
	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/errores"
	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/lectura"
	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/reportes"
	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/resenas"
	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/usuarios"
)

// maxCuerpo limita el tamaño de lo que se acepta del cliente (1 MB).
// Sin este límite, un cliente malicioso podría enviar cuerpos enormes y agotar la memoria.
const maxCuerpo = 1 << 20

// Servidor agrupa los módulos y el candado que protege el estado compartido.
// net/http atiende cada petición en su propia goroutine: sin el Mutex, dos
// peticiones simultáneas modificarían los mismos slices y mapas a la vez
// (condición de carrera).
type Servidor struct {
	mu         sync.Mutex
	libros     catalogo.Repositorio
	usuarios   *usuarios.Registro
	biblioteca *biblioteca.Biblioteca
	resenas    *resenas.Registro
	lectura    *lectura.Seguimiento
}

func NuevoServidor() *Servidor {
	repo := catalogo.NuevoRepositorioMemoria()
	reg := usuarios.NuevoRegistro()
	bib := biblioteca.Nueva(repo, reg)
	return &Servidor{
		libros:     repo,
		usuarios:   reg,
		biblioteca: bib,
		resenas:    resenas.Nuevo(bib),
		lectura:    lectura.NuevoSeguimiento(),
	}
}

// Sembrar carga dos libros de ejemplo para la demostración.
func (s *Servidor) Sembrar() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.libros.Guardar("Cien años de soledad", "García Márquez", "Novela", 12.5)
	s.libros.Guardar("El Principito", "Saint-Exupéry", "Fábula", 8.0)
}

// Manejador registra las rutas. Desde Go 1.22 el patrón incluye el método HTTP
// y las partes variables entre llaves, como {id}.
func (s *Servidor) Manejador() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /libros", s.listarLibros)
	mux.HandleFunc("POST /libros", s.crearLibro)
	mux.HandleFunc("GET /libros/buscar", s.buscarLibros)
	mux.HandleFunc("GET /libros/{id}", s.obtenerLibro)
	mux.HandleFunc("PUT /libros/{id}/precio", s.cambiarPrecio)
	mux.HandleFunc("DELETE /libros/{id}", s.eliminarLibro)
	mux.HandleFunc("GET /libros/{id}/promedio", s.promedioLibro)
	mux.HandleFunc("POST /usuarios", s.registrarUsuario)
	mux.HandleFunc("GET /usuarios/{id}", s.obtenerUsuario)
	mux.HandleFunc("GET /usuarios/{id}/biblioteca", s.bibliotecaDeUsuario)
	mux.HandleFunc("POST /biblioteca", s.adquirirLibro)
	mux.HandleFunc("POST /resenas", s.resenarLibro)
	mux.HandleFunc("POST /lectura", s.registrarLectura)
	mux.HandleFunc("GET /reportes/generos", s.reporteGeneros)
	return mux
}

// ---------- Formatos JSON (DTO) ----------
// Los campos de Libro y Usuario son privados, y encoding/json solo ve campos
// públicos. Por eso se convierten a estas estructuras antes de responder:
// el modelo sigue encapsulado y la API decide qué datos se publican.

type libroJSON struct {
	ID     int     `json:"id"`
	Titulo string  `json:"titulo"`
	Autor  string  `json:"autor"`
	Genero string  `json:"genero"`
	Precio float64 `json:"precio"`
}

func aLibroJSON(l *catalogo.Libro) libroJSON {
	return libroJSON{l.ID(), l.Titulo(), l.Autor(), l.Genero(), l.Precio()}
}

func aListaJSON(libros []*catalogo.Libro) []libroJSON {
	lista := make([]libroJSON, 0, len(libros)) // [] y no null cuando está vacía
	for _, l := range libros {
		lista = append(lista, aLibroJSON(l))
	}
	return lista
}

type usuarioJSON struct {
	ID       int    `json:"id"`
	Nombre   string `json:"nombre"`
	Correo   string `json:"correo"`
	Registro string `json:"registro"`
}

// ---------- Utilidades ----------

func escribirJSON(w http.ResponseWriter, estado int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(estado)
	json.NewEncoder(w).Encode(valor)
}

// escribirError traduce los errores del sistema a códigos HTTP. Es el mismo
// criterio de main.go (errors.Is / errors.As), ahora con respuestas web.
func escribirError(w http.ResponseWriter, err error) {
	var ev *errores.ErrValidacion
	estado := http.StatusInternalServerError
	switch {
	case errors.As(err, &ev):
		estado = http.StatusBadRequest // 400
	case errors.Is(err, errores.ErrNoEncontrado):
		estado = http.StatusNotFound // 404
	case errors.Is(err, errores.ErrDuplicado):
		estado = http.StatusConflict // 409
	case errors.Is(err, errores.ErrNoPermitido):
		estado = http.StatusForbidden // 403
	}
	mensaje := err.Error()
	if estado == http.StatusInternalServerError {
		mensaje = "error interno del servidor" // no se filtran detalles internos
	}
	escribirJSON(w, estado, map[string]string{"error": mensaje})
}

// leerJSON limita el tamaño del cuerpo y rechaza campos desconocidos.
func leerJSON(w http.ResponseWriter, r *http.Request, destino any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxCuerpo)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return errores.Validacion("cuerpo", "JSON inválido o con campos desconocidos")
	}
	return nil
}

func idDeRuta(r *http.Request, nombre string) (int, error) {
	id, err := strconv.Atoi(r.PathValue(nombre))
	if err != nil || id <= 0 {
		return 0, errores.Validacion(nombre, "debe ser un entero positivo")
	}
	return id, nil
}

// ---------- Servicios de libros ----------

// GET /libros
func (s *Servidor) listarLibros(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	escribirJSON(w, http.StatusOK, aListaJSON(s.libros.Listar()))
}

// POST /libros
func (s *Servidor) crearLibro(w http.ResponseWriter, r *http.Request) {
	var datos struct {
		Titulo string  `json:"titulo"`
		Autor  string  `json:"autor"`
		Genero string  `json:"genero"`
		Precio float64 `json:"precio"`
	}
	if err := leerJSON(w, r, &datos); err != nil {
		escribirError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	libro, err := s.libros.Guardar(datos.Titulo, datos.Autor, datos.Genero, datos.Precio)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, aLibroJSON(libro))
}

// GET /libros/{id}
func (s *Servidor) obtenerLibro(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		escribirError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	libro, err := s.libros.BuscarPorID(id)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aLibroJSON(libro))
}

// PUT /libros/{id}/precio
func (s *Servidor) cambiarPrecio(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		escribirError(w, err)
		return
	}
	var datos struct {
		Precio float64 `json:"precio"`
	}
	if err := leerJSON(w, r, &datos); err != nil {
		escribirError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	libro, err := s.libros.BuscarPorID(id)
	if err != nil {
		escribirError(w, err)
		return
	}
	if err := libro.CambiarPrecio(datos.Precio); err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aLibroJSON(libro))
}

// DELETE /libros/{id}
func (s *Servidor) eliminarLibro(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		escribirError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.libros.Eliminar(id); err != nil {
		escribirError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GET /libros/buscar?titulo=&autor=&genero=&max=
// Cada parámetro presente agrega un criterio (closure); Filtrar los combina todos.
func (s *Servidor) buscarLibros(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var criterios []busqueda.Criterio
	if v := q.Get("titulo"); v != "" {
		criterios = append(criterios, busqueda.PorTitulo(v))
	}
	if v := q.Get("autor"); v != "" {
		criterios = append(criterios, busqueda.PorAutor(v))
	}
	if v := q.Get("genero"); v != "" {
		criterios = append(criterios, busqueda.PorGenero(v))
	}
	if v := q.Get("max"); v != "" {
		max, err := strconv.ParseFloat(v, 64)
		if err != nil {
			escribirError(w, errores.Validacion("max", "debe ser un número"))
			return
		}
		criterios = append(criterios, busqueda.PrecioMaximo(max))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	escribirJSON(w, http.StatusOK, aListaJSON(busqueda.Filtrar(s.libros.Listar(), criterios...)))
}

// GET /libros/{id}/promedio
func (s *Servidor) promedioLibro(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		escribirError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.libros.BuscarPorID(id); err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"libro_id": id, "promedio": s.resenas.Promedio(id)})
}

// ---------- Servicios de usuarios y biblioteca ----------

// POST /usuarios
func (s *Servidor) registrarUsuario(w http.ResponseWriter, r *http.Request) {
	var datos struct {
		Nombre string `json:"nombre"`
		Correo string `json:"correo"`
	}
	if err := leerJSON(w, r, &datos); err != nil {
		escribirError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u, err := s.usuarios.Registrar(datos.Nombre, datos.Correo)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, usuarioJSON{u.ID(), u.Nombre(), u.Correo(), u.Registro().Format("2006-01-02T15:04:05Z07:00")})
}

// GET /usuarios/{id}
func (s *Servidor) obtenerUsuario(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		escribirError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u, err := s.usuarios.BuscarPorID(id)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, usuarioJSON{u.ID(), u.Nombre(), u.Correo(), u.Registro().Format("2006-01-02T15:04:05Z07:00")})
}

// POST /biblioteca
func (s *Servidor) adquirirLibro(w http.ResponseWriter, r *http.Request) {
	var datos struct {
		UsuarioID int `json:"usuario_id"`
		LibroID   int `json:"libro_id"`
	}
	if err := leerJSON(w, r, &datos); err != nil {
		escribirError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.biblioteca.Adquirir(datos.UsuarioID, datos.LibroID); err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, map[string]string{"mensaje": "libro adquirido"})
}

// GET /usuarios/{id}/biblioteca
func (s *Servidor) bibliotecaDeUsuario(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		escribirError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.usuarios.BuscarPorID(id); err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aListaJSON(s.biblioteca.LibrosDeUsuario(id)))
}

// ---------- Reseñas, lectura y reportes ----------

// POST /resenas
func (s *Servidor) resenarLibro(w http.ResponseWriter, r *http.Request) {
	var datos struct {
		UsuarioID    int    `json:"usuario_id"`
		LibroID      int    `json:"libro_id"`
		Calificacion int    `json:"calificacion"`
		Comentario   string `json:"comentario"`
	}
	if err := leerJSON(w, r, &datos); err != nil {
		escribirError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.resenas.Agregar(datos.UsuarioID, datos.LibroID, datos.Calificacion, datos.Comentario); err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, map[string]string{"mensaje": "reseña guardada"})
}

// POST /lectura
func (s *Servidor) registrarLectura(w http.ResponseWriter, r *http.Request) {
	var datos struct {
		UsuarioID    int `json:"usuario_id"`
		LibroID      int `json:"libro_id"`
		TotalPaginas int `json:"total_paginas"`
		PaginaActual int `json:"pagina_actual"`
	}
	if err := leerJSON(w, r, &datos); err != nil {
		escribirError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.biblioteca.TieneLibro(datos.UsuarioID, datos.LibroID) {
		escribirError(w, errores.ErrNoPermitido)
		return
	}
	p, err := s.lectura.Actualizar(datos.UsuarioID, datos.LibroID, datos.TotalPaginas, datos.PaginaActual)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{
		"pagina_actual": p.PaginaActual(),
		"total_paginas": p.TotalPaginas(),
		"porcentaje":    p.Porcentaje(),
		"terminado":     p.Terminado(),
	})
}

// GET /reportes/generos
func (s *Servidor) reporteGeneros(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	escribirJSON(w, http.StatusOK, reportes.TotalPorGenero(s.libros.Listar()))
}
