// Package biblioteca gestiona los libros que ha adquirido cada lector.
package biblioteca

import (
	"fmt"
	"time"

	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/catalogo"
	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/errores"
	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/usuarios"
)

// Interfaces pequeñas: Biblioteca solo pide lo que necesita (buscar por ID).
// catalogo.Repositorio y usuarios.Registro las cumplen automáticamente,
// porque en Go una interfaz se cumple con tener los métodos (sin escribir "implements").
type BuscadorLibros interface {
	BuscarPorID(id int) (*catalogo.Libro, error)
}

type BuscadorUsuarios interface {
	BuscarPorID(id int) (*usuarios.Usuario, error)
}

type adquisicion struct {
	idUsuario int
	idLibro   int
	fecha     time.Time
}

type Biblioteca struct {
	libros        BuscadorLibros
	usuarios      BuscadorUsuarios
	adquisiciones []adquisicion
}

// Nueva recibe interfaces, no tipos concretos: se pueden cambiar sin tocar este código.
func Nueva(libros BuscadorLibros, usuarios BuscadorUsuarios) *Biblioteca {
	return &Biblioteca{libros: libros, usuarios: usuarios}
}

// TieneLibro indica si el usuario ya adquirió el libro.
func (b *Biblioteca) TieneLibro(idUsuario, idLibro int) bool {
	for _, a := range b.adquisiciones {
		if a.idUsuario == idUsuario && a.idLibro == idLibro {
			return true
		}
	}
	return false
}

// Adquirir comprueba en orden: que exista el usuario, que exista el libro y que
// no lo tenga ya. Cada error conserva su causa original gracias a %w.
func (b *Biblioteca) Adquirir(idUsuario, idLibro int) error {
	if _, err := b.usuarios.BuscarPorID(idUsuario); err != nil {
		return fmt.Errorf("adquirir libro: %w", err)
	}
	if _, err := b.libros.BuscarPorID(idLibro); err != nil {
		return fmt.Errorf("adquirir libro: %w", err)
	}
	if b.TieneLibro(idUsuario, idLibro) {
		return fmt.Errorf("el usuario %d ya tiene el libro %d: %w", idUsuario, idLibro, errores.ErrDuplicado)
	}
	b.adquisiciones = append(b.adquisiciones, adquisicion{idUsuario, idLibro, time.Now()})
	return nil
}

// LibrosDeUsuario devuelve los libros del lector. Si algún libro ya no existe
// en el catálogo se omite con continue en lugar de detener todo el recorrido.
func (b *Biblioteca) LibrosDeUsuario(idUsuario int) []*catalogo.Libro {
	var resultado []*catalogo.Libro
	for _, a := range b.adquisiciones {
		if a.idUsuario != idUsuario {
			continue
		}
		libro, err := b.libros.BuscarPorID(a.idLibro)
		if err != nil {
			continue
		}
		resultado = append(resultado, libro)
	}
	return resultado
}
