package catalogo

import "errors"

type Libro struct {
	ID     int
	Titulo string
	Autor  string
	Genero string
	Precio float64
}

var libros []Libro
var siguienteID = 1

func Agregar(titulo, autor, genero string, precio float64) (Libro, error) {
	if titulo == "" || autor == "" {
		return Libro{}, errors.New("el titulo y el autor son obligatorios")
	}
	if precio < 0 {
		return Libro{}, errors.New("el precio no puede ser negativo")
	}
	l := Libro{siguienteID, titulo, autor, genero, precio}
	siguienteID++
	libros = append(libros, l)
	return l, nil
}

func Listar() []Libro {
	copia := make([]Libro, len(libros))
	copy(copia, libros)
	return copia
}

// Devuelve un apuntador al libro para poder modificarlo sin copiarlo.
func BuscarPorID(id int) (*Libro, error) {
	for i := range libros {
		if libros[i].ID == id {
			return &libros[i], nil
		}
	}
	return nil, errors.New("libro no encontrado")
}

func ActualizarPrecio(id int, precio float64) error {
	l, err := BuscarPorID(id)
	if err != nil {
		return err
	}
	if precio < 0 {
		return errors.New("el precio no puede ser negativo")
	}
	l.Precio = precio
	return nil
}

func Eliminar(id int) error {
	for i, l := range libros {
		if l.ID == id {
			libros = append(libros[:i], libros[i+1:]...)
			return nil
		}
	}
	return errors.New("libro no encontrado")
}
