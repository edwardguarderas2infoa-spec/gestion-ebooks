// Package reportes genera resúmenes a partir de los libros del catálogo.
package reportes

import (
	"sort"

	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/catalogo"
)

// TotalPorGenero cuenta cuántos libros hay de cada género usando un mapa.
func TotalPorGenero(libros []*catalogo.Libro) map[string]int {
	totales := make(map[string]int)
	for _, l := range libros {
		totales[l.Genero()]++
	}
	return totales
}

// MasCaros trabaja sobre una copia para no alterar el orden del catálogo original.
func MasCaros(libros []*catalogo.Libro, n int) []*catalogo.Libro {
	copia := make([]*catalogo.Libro, len(libros))
	copy(copia, libros)
	sort.Slice(copia, func(i, j int) bool { return copia[i].Precio() > copia[j].Precio() })
	if n > len(copia) {
		n = len(copia)
	}
	return copia[:n]
}

// MejorCalificados ordena por el promedio recibido (ID del libro -> calificación media).
func MejorCalificados(libros []*catalogo.Libro, promedios map[int]float64, n int) []*catalogo.Libro {
	copia := make([]*catalogo.Libro, len(libros))
	copy(copia, libros)
	sort.Slice(copia, func(i, j int) bool { return promedios[copia[i].ID()] > promedios[copia[j].ID()] })
	if n > len(copia) {
		n = len(copia)
	}
	return copia[:n]
}
