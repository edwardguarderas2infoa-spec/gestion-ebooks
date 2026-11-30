package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/busqueda"
	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/catalogo"
)

func leer(lector *bufio.Reader, pregunta string) string {
	fmt.Print(pregunta)
	texto, _ := lector.ReadString('\n')
	return strings.TrimSpace(texto)
}

func mostrar(libros []catalogo.Libro) {
	if len(libros) == 0 {
		fmt.Println("No hay libros para mostrar")
		return
	}
	for _, l := range libros {
		fmt.Printf("%d. %s - %s (%s) $%.2f\n", l.ID, l.Titulo, l.Autor, l.Genero, l.Precio)
	}
}

func main() {
	lector := bufio.NewReader(os.Stdin)

	catalogo.Agregar("Cien años de soledad", "García Márquez", "Novela", 12.5)
	catalogo.Agregar("El Principito", "Saint-Exupéry", "Fábula", 8.0)

	for {
		fmt.Println("\n=== Gestión de libros electrónicos ===")
		fmt.Println("1. Listar libros")
		fmt.Println("2. Agregar libro")
		fmt.Println("3. Buscar por género")
		fmt.Println("0. Salir")

		switch leer(lector, "Opción: ") {
		case "1":
			mostrar(catalogo.Listar())
		case "2":
			titulo := leer(lector, "Título: ")
			autor := leer(lector, "Autor: ")
			genero := leer(lector, "Género: ")
			precio, err := strconv.ParseFloat(leer(lector, "Precio: "), 64)
			if err != nil {
				fmt.Println("Precio no válido")
				continue
			}
			if _, err = catalogo.Agregar(titulo, autor, genero, precio); err != nil {
				fmt.Println("Error:", err)
				continue
			}
			fmt.Println("Libro agregado")
		case "3":
			genero := leer(lector, "Género: ")
			mostrar(busqueda.Filtrar(catalogo.Listar(), busqueda.PorGenero(genero)))
		case "0":
			fmt.Println("Hasta pronto")
			return
		default:
			fmt.Println("Opción no válida")
		}
	}
}
