// Package busqueda filtra libros con criterios combinables (programación funcional).
package busqueda

import (
	"strings"

	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/catalogo"
)

// Criterio es una función que dice si un libro cumple una condición.
type Criterio func(*catalogo.Libro) bool

// Filtrar es una función de orden superior: recibe criterios (funciones) y
// devuelve los libros que cumplen TODOS. Con break se deja de evaluar un libro
// en cuanto falla un criterio; con continue se pasa al siguiente libro.
func Filtrar(libros []*catalogo.Libro, criterios ...Criterio) []*catalogo.Libro {
	var resultado []*catalogo.Libro
	for _, l := range libros {
		cumple := true
		for _, c := range criterios {
			if !c(l) {
				cumple = false
				break
			}
		}
		if !cumple {
			continue
		}
		resultado = append(resultado, l)
	}
	return resultado
}

// Cada función siguiente es una closure: "recuerda" el texto o el valor recibido.
func PorTitulo(texto string) Criterio {
	return func(l *catalogo.Libro) bool {
		return strings.Contains(strings.ToLower(l.Titulo()), strings.ToLower(texto))
	}
}

func PorAutor(texto string) Criterio {
	return func(l *catalogo.Libro) bool {
		return strings.Contains(strings.ToLower(l.Autor()), strings.ToLower(texto))
	}
}

func PorGenero(genero string) Criterio {
	return func(l *catalogo.Libro) bool {
		return strings.EqualFold(l.Genero(), genero)
	}
}

func PrecioMaximo(max float64) Criterio {
	return func(l *catalogo.Libro) bool {
		return l.Precio() <= max
	}
}
