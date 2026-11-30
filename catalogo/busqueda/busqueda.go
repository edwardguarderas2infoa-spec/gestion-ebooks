package busqueda

import (
	"strings"

	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/catalogo"
)

// Un criterio es una funcion que dice si un libro cumple una condicion.
type Criterio func(catalogo.Libro) bool

// Funcion de orden superior: recibe criterios y los aplica a la lista.
func Filtrar(libros []catalogo.Libro, criterios ...Criterio) []catalogo.Libro {
	var resultado []catalogo.Libro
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

// Closures: cada funcion crea un criterio reutilizable.
func PorTitulo(texto string) Criterio {
	return func(l catalogo.Libro) bool {
		return strings.Contains(strings.ToLower(l.Titulo), strings.ToLower(texto))
	}
}

func PorAutor(texto string) Criterio {
	return func(l catalogo.Libro) bool {
		return strings.Contains(strings.ToLower(l.Autor), strings.ToLower(texto))
	}
}

func PorGenero(genero string) Criterio {
	return func(l catalogo.Libro) bool {
		return strings.EqualFold(l.Genero, genero)
	}
}

func PrecioMaximo(max float64) Criterio {
	return func(l catalogo.Libro) bool {
		return l.Precio <= max
	}
}
