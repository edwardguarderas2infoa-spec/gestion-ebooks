go
package main

import "fmt"

func main() {
	var opcion int
	for {
		fmt.Println("\n=== Gestión de libros electrónicos ===")
		fmt.Println("1. Catálogo  2. Usuarios  3. Biblioteca  0. Salir")
		fmt.Print("Opción: ")
		fmt.Scan(&opcion)
		if opcion == 0 {
			fmt.Println("Hasta pronto")
			break
		}
		fmt.Println("Módulo en desarrollo (opción", opcion, ")")
	}
}
