package logica

import (
	"fmt"
)

type Administrador struct {
	listaProductos []producto
	listaBodegas   []bodega
}

func (a *Administrador) Orquestador() {
	flag := true

	for flag {
		fmt.Println("\tMenú")
		fmt.Println("\n1. Crear Bodega.")
		fmt.Println("2. Ingresar a Bodega.")
		fmt.Println("3. Salir del programa.")
		fmt.Print("\nSeleccione una opción: ")

		var opcion int
		fmt.Scan(&opcion)

		switch opcion {
		case 1:
			a.crearBodega()
		case 2:
			a.consultarBodega()
		case 3:
			flag = false
		}
	}
}

func (a *Administrador) crearBodega() {
	fmt.Print()
}

func (a *Administrador) consultarBodega() {
	fmt.Print()
}
