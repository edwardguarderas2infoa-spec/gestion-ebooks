// Package resenas gestiona las calificaciones y comentarios de los libros.
package resenas

import (
	"fmt"

	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/errores"
)

// Verificador la cumple biblioteca.Biblioteca (tiene el método TieneLibro).
// Así este paquete no necesita importar a biblioteca.
type Verificador interface {
	TieneLibro(idUsuario, idLibro int) bool
}

// resena es privado: nadie fuera del paquete puede crear reseñas inválidas.
type resena struct {
	idUsuario    int
	idLibro      int
	calificacion int
	comentario   string
}

type Registro struct {
	verificador Verificador
	resenas     []resena
}

func Nuevo(v Verificador) *Registro {
	return &Registro{verificador: v}
}

// Agregar aplica dos reglas: la calificación va de 1 a 5 y solo reseña
// quien tiene el libro en su biblioteca.
func (r *Registro) Agregar(idUsuario, idLibro, calificacion int, comentario string) error {
	if calificacion < 1 || calificacion > 5 {
		return errores.Validacion("calificación", "debe estar entre 1 y 5")
	}
	if !r.verificador.TieneLibro(idUsuario, idLibro) {
		return fmt.Errorf("el usuario %d no tiene el libro %d: %w", idUsuario, idLibro, errores.ErrNoPermitido)
	}
	r.resenas = append(r.resenas, resena{idUsuario, idLibro, calificacion, comentario})
	return nil
}

// Promedio devuelve 0 si el libro no tiene reseñas (evita dividir entre cero).
func (r *Registro) Promedio(idLibro int) float64 {
	suma, cantidad := 0, 0
	for _, rs := range r.resenas {
		if rs.idLibro == idLibro {
			suma += rs.calificacion
			cantidad++
		}
	}
	if cantidad == 0 {
		return 0
	}
	return float64(suma) / float64(cantidad)
}
