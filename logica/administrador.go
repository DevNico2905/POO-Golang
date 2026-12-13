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
		fmt.Println("\n\tMenú")
		fmt.Println("\n1. Crear Bodega.")
		fmt.Println("2. Ingresar a Bodega.")
		fmt.Println("3. Salir del programa.")
		fmt.Print("\nSeleccione una opción: ")

		var opcion int
		fmt.Scan(&opcion)
		clearConsole()

		switch opcion {
		case 1:
			a.crearBodega()
		case 2:
			a.consultarBodega()
		case 3:
			fmt.Println("\n¡Hasta luego!\n")
			flag = false
		}
	}
}

func (a *Administrador) crearBodega() {
	fmt.Println("\n\tCrea tu bodega")
	fmt.Print("\nIngrese el nombre de la bodega: ")
	var NombreBodega string
	fmt.Scan(&NombreBodega)

	newBodega := bodega{}
	newBodega.SetNombreBodega(NombreBodega)
	newBodega.SetIdBodega(a.idBodega())

	a.listaBodegas = append(a.listaBodegas, newBodega)

	fmt.Printf("\n¡La Bodega '%s' ha sido creada exitosamente!", NombreBodega)
	fmt.Scanln()
	clearConsole()
}

func (a *Administrador) consultarBodega() {
	fmt.Print()
}

func clearConsole() {
	fmt.Print("\033[H\033[2J")
}

func (a *Administrador) idBodega() int {
	if len(a.listaBodegas) == 0 {
		return 1
	}

	maxID := a.listaBodegas[0].IdBodega
	for _, b := range a.listaBodegas[1:] {
		if b.IdBodega > maxID {
			maxID = b.IdBodega
		}
	}

	return maxID + 1
}
