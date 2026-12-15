package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/api"
	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/biblioteca"
	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/busqueda"
	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/catalogo"
	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/errores"
	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/reportes"
	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/resenas"
	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/usuarios"
)

// leer muestra una pregunta y devuelve la línea escrita (permite espacios).
func leer(lector *bufio.Reader, pregunta string) string {
	fmt.Print(pregunta)
	texto, _ := lector.ReadString('\n')
	return strings.TrimSpace(texto)
}

// leerEntero convierte el texto a int; si no es un número devuelve un error de validación.
func leerEntero(lector *bufio.Reader, pregunta string) (int, error) {
	n, err := strconv.Atoi(leer(lector, pregunta))
	if err != nil {
		return 0, errores.Validacion("número", "debe ser un entero")
	}
	return n, nil
}

// mostrarError traduce cada tipo de error a un mensaje claro para el usuario.
// errors.As busca un error personalizado dentro de la cadena de errores envueltos;
// errors.Is compara contra los errores centinela.
func mostrarError(err error) {
	var ev *errores.ErrValidacion
	switch {
	case errors.As(err, &ev):
		fmt.Printf("Dato inválido (%s): %s\n", ev.Campo, ev.Motivo)
	case errors.Is(err, errores.ErrNoEncontrado):
		fmt.Println("No encontrado:", err)
	case errors.Is(err, errores.ErrDuplicado):
		fmt.Println("Ya existe:", err)
	case errors.Is(err, errores.ErrNoPermitido):
		fmt.Println("No permitido:", err)
	default:
		fmt.Println("Error:", err)
	}
}

func mostrar(libros []*catalogo.Libro) {
	if len(libros) == 0 {
		fmt.Println("No hay libros para mostrar")
		return
	}
	for _, l := range libros {
		fmt.Println(l) // usa el método String() del libro
	}
}

// servirWeb inicia los servicios web. Los timeouts protegen al servidor de
// clientes lentos o maliciosos que dejan conexiones abiertas (ataque Slowloris).
func servirWeb() {
	servidor := api.NuevoServidor()
	servidor.Sembrar()
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           servidor.Manejador(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	fmt.Println("Servicios web en http://localhost:8080 (Ctrl + C para detener)")
	log.Fatal(srv.ListenAndServe())
}

func main() {
	// "go run . web" inicia los servicios web; "go run ." abre el menú de consola.
	if len(os.Args) > 1 && os.Args[1] == "web" {
		servirWeb()
		return
	}
	lector := bufio.NewReader(os.Stdin)

	// repo se declara con el tipo interfaz: main no depende de que sea en memoria.
	var repo catalogo.Repositorio = catalogo.NuevoRepositorioMemoria()
	registro := usuarios.NuevoRegistro()
	bib := biblioteca.Nueva(repo, registro)
	opiniones := resenas.Nuevo(bib)

	repo.Guardar("Cien años de soledad", "García Márquez", "Novela", 12.5)
	repo.Guardar("El Principito", "Saint-Exupéry", "Fábula", 8.0)

	for {
		fmt.Println("\n=== Gestión de libros electrónicos ===")
		fmt.Println("1. Listar libros")
		fmt.Println("2. Agregar libro")
		fmt.Println("3. Buscar por género")
		fmt.Println("4. Ver precio con descuento")
		fmt.Println("5. Registrar usuario")
		fmt.Println("6. Adquirir libro")
		fmt.Println("7. Reseñar libro")
		fmt.Println("8. Reportes")
		fmt.Println("0. Salir")

		switch leer(lector, "Opción: ") {
		case "1":
			mostrar(repo.Listar())
		case "2":
			titulo := leer(lector, "Título: ")
			autor := leer(lector, "Autor: ")
			genero := leer(lector, "Género: ")
			precio, err := strconv.ParseFloat(leer(lector, "Precio: "), 64)
			if err != nil {
				mostrarError(errores.Validacion("precio", "debe ser un número"))
				continue
			}
			libro, err := repo.Guardar(titulo, autor, genero, precio)
			if err != nil {
				mostrarError(err)
				continue
			}
			fmt.Println("Libro agregado:", libro)
		case "3":
			genero := leer(lector, "Género: ")
			mostrar(busqueda.Filtrar(repo.Listar(), busqueda.PorGenero(genero)))
		case "4":
			id, err := leerEntero(lector, "ID del libro: ")
			if err != nil {
				mostrarError(err)
				continue
			}
			pct, err := leerEntero(lector, "Porcentaje de descuento (0-100): ")
			if err != nil {
				mostrarError(err)
				continue
			}
			libro, err := repo.BuscarPorID(id)
			if err != nil {
				mostrarError(err)
				continue
			}
			descuento, err := catalogo.NuevoDescuentoPorcentual(float64(pct))
			if err != nil {
				mostrarError(err)
				continue
			}
			fmt.Printf("Precio: $%.2f | con descuento: $%.2f\n", libro.Precio(), libro.PrecioFinal(descuento))
		case "5":
			u, err := registro.Registrar(leer(lector, "Nombre: "), leer(lector, "Correo: "))
			if err != nil {
				mostrarError(err)
				continue
			}
			fmt.Println("Usuario registrado con ID", u.ID())
		case "6":
			idU, err := leerEntero(lector, "ID del usuario: ")
			if err != nil {
				mostrarError(err)
				continue
			}
			idL, err := leerEntero(lector, "ID del libro: ")
			if err != nil {
				mostrarError(err)
				continue
			}
			if err := bib.Adquirir(idU, idL); err != nil {
				mostrarError(err)
				continue
			}
			fmt.Println("Libro adquirido")
		case "7":
			idU, err := leerEntero(lector, "ID del usuario: ")
			if err != nil {
				mostrarError(err)
				continue
			}
			idL, err := leerEntero(lector, "ID del libro: ")
			if err != nil {
				mostrarError(err)
				continue
			}
			nota, err := leerEntero(lector, "Calificación (1-5): ")
			if err != nil {
				mostrarError(err)
				continue
			}
			if err := opiniones.Agregar(idU, idL, nota, leer(lector, "Comentario: ")); err != nil {
				mostrarError(err)
				continue
			}
			fmt.Println("Reseña guardada")
		case "8":
			todos := repo.Listar()
			totales := reportes.TotalPorGenero(todos)
			generos := make([]string, 0, len(totales))
			for g := range totales {
				generos = append(generos, g)
			}
			sort.Strings(generos) // los mapas no tienen orden: se ordenan las claves
			fmt.Println("Libros por género:")
			for _, g := range generos {
				fmt.Printf(" - %s: %d\n", g, totales[g])
			}
			promedios := make(map[int]float64)
			for _, l := range todos {
				promedios[l.ID()] = opiniones.Promedio(l.ID())
			}
			fmt.Println("Mejor calificados:")
			for _, l := range reportes.MejorCalificados(todos, promedios, 3) {
				fmt.Printf(" - %s (%.1f)\n", l.Titulo(), promedios[l.ID()])
			}
		case "0":
			fmt.Println("Hasta pronto")
			return
		default:
			fmt.Println("Opción no válida")
		}
	}
}
