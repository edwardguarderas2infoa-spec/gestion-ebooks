package lectura

import "errors"

type Progreso struct {
	IDUsuario    int
	IDLibro      int
	PaginaActual int
	TotalPaginas int
	Terminado    bool
}

func Nuevo(idUsuario, idLibro, totalPaginas int) (Progreso, error) {
	if totalPaginas <= 0 {
		return Progreso{}, errors.New("el total de paginas debe ser mayor que cero")
	}
	return Progreso{IDUsuario: idUsuario, IDLibro: idLibro, TotalPaginas: totalPaginas}, nil
}

// Recibe un apuntador para modificar el progreso original.
func Actualizar(p *Progreso, pagina int) error {
	if pagina < 0 || pagina > p.TotalPaginas {
		return errors.New("la pagina esta fuera de rango")
	}
	p.PaginaActual = pagina
	p.Terminado = pagina == p.TotalPaginas
	return nil
}

// Funcion pura: solo calcula, no modifica nada.
func Porcentaje(p Progreso) float64 {
	if p.TotalPaginas == 0 {
		return 0
	}
	return float64(p.PaginaActual) / float64(p.TotalPaginas) * 100
}
