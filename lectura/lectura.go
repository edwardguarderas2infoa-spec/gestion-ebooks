// Package lectura controla el avance de lectura de un libro.
package lectura

import "github.com/edwardguarderas2infoa-spec/gestion-ebooks/errores"

// Progreso tiene campos privados para que la página nunca quede fuera de rango.
type Progreso struct {
	idUsuario    int
	idLibro      int
	paginaActual int
	totalPaginas int
}

func NuevoProgreso(idUsuario, idLibro, totalPaginas int) (*Progreso, error) {
	if totalPaginas <= 0 {
		return nil, errores.Validacion("total de páginas", "debe ser mayor que cero")
	}
	return &Progreso{idUsuario: idUsuario, idLibro: idLibro, totalPaginas: totalPaginas}, nil
}

func (p *Progreso) PaginaActual() int { return p.paginaActual }
func (p *Progreso) TotalPaginas() int { return p.totalPaginas }

// Actualizar usa receptor por apuntador (*Progreso) para modificar el original.
func (p *Progreso) Actualizar(pagina int) error {
	if pagina < 0 || pagina > p.totalPaginas {
		return errores.Validacion("página", "está fuera del rango del libro")
	}
	p.paginaActual = pagina
	return nil
}

// Porcentaje convierte los enteros a float64 antes de dividir; si no, la
// división entera daría 0 para cualquier avance menor al 100 %.
func (p *Progreso) Porcentaje() float64 {
	return float64(p.paginaActual) / float64(p.totalPaginas) * 100
}

func (p *Progreso) Terminado() bool {
	return p.paginaActual == p.totalPaginas
}
