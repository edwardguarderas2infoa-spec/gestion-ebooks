package resenas

import "errors"

type Resena struct {
	IDUsuario    int
	IDLibro      int
	Calificacion int
	Comentario   string
}

var resenas []Resena

func Agregar(idUsuario, idLibro, calificacion int, comentario string) error {
	if calificacion < 1 || calificacion > 5 {
		return errors.New("la calificacion debe estar entre 1 y 5")
	}
	resenas = append(resenas, Resena{idUsuario, idLibro, calificacion, comentario})
	return nil
}

func Promedio(idLibro int) float64 {
	suma, cantidad := 0, 0
	for _, r := range resenas {
		if r.IDLibro == idLibro {
			suma += r.Calificacion
			cantidad++
		}
	}
	if cantidad == 0 {
		return 0
	}
	return float64(suma) / float64(cantidad)
}
