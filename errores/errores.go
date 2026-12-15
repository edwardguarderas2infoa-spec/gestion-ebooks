// Package errores centraliza los errores del sistema para que todos los módulos
// los reporten de la misma forma y main pueda reconocerlos con errors.Is y errors.As.
package errores

import (
	"errors"
	"fmt"
)

// Errores "centinela": valores fijos que se comparan con errors.Is.
var (
	ErrNoEncontrado = errors.New("recurso no encontrado")
	ErrDuplicado    = errors.New("el recurso ya existe")
	ErrNoPermitido  = errors.New("operación no permitida")
)

// ErrValidacion es un error personalizado: además del mensaje guarda
// qué campo falló y por qué. Se recupera con errors.As.
type ErrValidacion struct {
	Campo  string
	Motivo string
}

// Error implementa la interfaz error (un solo método: Error() string).
func (e *ErrValidacion) Error() string {
	return fmt.Sprintf("campo %q no válido: %s", e.Campo, e.Motivo)
}

// Validacion crea un *ErrValidacion y lo devuelve como error.
func Validacion(campo, motivo string) error {
	return &ErrValidacion{Campo: campo, Motivo: motivo}
}
