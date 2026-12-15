// Package catalogo gestiona los libros electrónicos del sistema.
package catalogo

import (
	"fmt"
	"strings"

	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/errores"
)

// Libro tiene campos privados (en minúscula): fuera del paquete solo se pueden
// leer con getters y modificar con métodos que validan. Esto es encapsulación.
type Libro struct {
	id     int
	titulo string
	autor  string
	genero string
	precio float64
}

// NuevoLibro es el único modo de crear un Libro válido desde otros paquetes.
func NuevoLibro(id int, titulo, autor, genero string, precio float64) (*Libro, error) {
	titulo = strings.TrimSpace(titulo)
	autor = strings.TrimSpace(autor)
	if titulo == "" {
		return nil, errores.Validacion("título", "no puede estar vacío")
	}
	if autor == "" {
		return nil, errores.Validacion("autor", "no puede estar vacío")
	}
	if precio < 0 {
		return nil, errores.Validacion("precio", "no puede ser negativo")
	}
	return &Libro{id: id, titulo: titulo, autor: autor, genero: strings.TrimSpace(genero), precio: precio}, nil
}

// Getters: solo lectura.
func (l *Libro) ID() int         { return l.id }
func (l *Libro) Titulo() string  { return l.titulo }
func (l *Libro) Autor() string   { return l.autor }
func (l *Libro) Genero() string  { return l.genero }
func (l *Libro) Precio() float64 { return l.precio }

// CambiarPrecio es el único modo de modificar el precio: valida antes de asignar.
func (l *Libro) CambiarPrecio(nuevo float64) error {
	if nuevo < 0 {
		return errores.Validacion("precio", "no puede ser negativo")
	}
	l.precio = nuevo
	return nil
}

// String permite imprimir un libro con fmt.Println (implementa fmt.Stringer).
func (l *Libro) String() string {
	return fmt.Sprintf("%d. %s - %s (%s) $%.2f", l.id, l.titulo, l.autor, l.genero, l.precio)
}

// Descuento es una interfaz: cualquier tipo con el método Aplicar sirve como
// descuento, sin que Libro tenga que conocer los tipos concretos (polimorfismo).
type Descuento interface {
	Aplicar(precio float64) float64
}

// SinDescuento devuelve el precio sin cambios.
type SinDescuento struct{}

func (SinDescuento) Aplicar(precio float64) float64 { return precio }

// descuentoPorcentual guarda el porcentaje en un campo privado.
type descuentoPorcentual struct {
	porcentaje float64
}

// NuevoDescuentoPorcentual valida que el porcentaje esté entre 0 y 100.
func NuevoDescuentoPorcentual(porcentaje float64) (Descuento, error) {
	if porcentaje < 0 || porcentaje > 100 {
		return nil, errores.Validacion("porcentaje", "debe estar entre 0 y 100")
	}
	return descuentoPorcentual{porcentaje: porcentaje}, nil
}

func (d descuentoPorcentual) Aplicar(precio float64) float64 {
	return precio * (1 - d.porcentaje/100)
}

// PrecioFinal funciona con cualquier Descuento.
func (l *Libro) PrecioFinal(d Descuento) float64 {
	return d.Aplicar(l.precio)
}

// Repositorio define QUÉ se puede hacer con los libros, no CÓMO se guardan.
// Hoy se guardan en memoria; más adelante podrían guardarse en un archivo
// o una base de datos sin cambiar el resto del programa.
type Repositorio interface {
	Guardar(titulo, autor, genero string, precio float64) (*Libro, error)
	BuscarPorID(id int) (*Libro, error)
	Listar() []*Libro
	Eliminar(id int) error
}

// RepositorioMemoria guarda los libros en un slice. Sus campos son privados.
type RepositorioMemoria struct {
	libros      []*Libro
	siguienteID int
}

// NuevoRepositorioMemoria devuelve un repositorio vacío listo para usar.
func NuevoRepositorioMemoria() *RepositorioMemoria {
	return &RepositorioMemoria{siguienteID: 1}
}

// Guardar valida el libro, rechaza duplicados (mismo título y autor) y le asigna un ID.
// Los errores se envuelven con %w para que quien llame pueda usar errors.Is / errors.As.
func (r *RepositorioMemoria) Guardar(titulo, autor, genero string, precio float64) (*Libro, error) {
	nuevo, err := NuevoLibro(r.siguienteID, titulo, autor, genero, precio)
	if err != nil {
		return nil, fmt.Errorf("guardar libro: %w", err)
	}
	for _, existente := range r.libros {
		if strings.EqualFold(existente.titulo, nuevo.titulo) && strings.EqualFold(existente.autor, nuevo.autor) {
			return nil, fmt.Errorf("guardar libro %q de %s: %w", nuevo.titulo, nuevo.autor, errores.ErrDuplicado)
		}
	}
	r.siguienteID++
	r.libros = append(r.libros, nuevo)
	return nuevo, nil
}

// BuscarPorID devuelve un apuntador al libro para poder modificarlo sin copiarlo.
func (r *RepositorioMemoria) BuscarPorID(id int) (*Libro, error) {
	for _, l := range r.libros {
		if l.id == id {
			return l, nil
		}
	}
	return nil, fmt.Errorf("libro con ID %d: %w", id, errores.ErrNoEncontrado)
}

// Listar devuelve una copia del slice para que nadie altere el orden interno.
func (r *RepositorioMemoria) Listar() []*Libro {
	copia := make([]*Libro, len(r.libros))
	copy(copia, r.libros)
	return copia
}

// Eliminar quita el libro del slice uniendo lo que hay antes y después de su posición.
func (r *RepositorioMemoria) Eliminar(id int) error {
	for i, l := range r.libros {
		if l.id == id {
			r.libros = append(r.libros[:i], r.libros[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("libro con ID %d: %w", id, errores.ErrNoEncontrado)
}
