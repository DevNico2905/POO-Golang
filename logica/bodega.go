package logica

type bodega struct {
	IdBodega     int
	NombreBodega string
	inventario   []producto
}

func (b *bodega) SetIdBodega(id int) {
	b.IdBodega = id
}

func (b *bodega) SetNombreBodega(nombre string) {
	b.NombreBodega = nombre
}

func (b *bodega) SetInventario(inventario []producto) {
	b.inventario = inventario
}

func (b *bodega) GetIdBodega() int {
	return b.IdBodega
}

func (b *bodega) GetNombreBodega() string {
	return b.NombreBodega
}

func (b *bodega) GetInventario() []producto {
	return b.inventario
}
