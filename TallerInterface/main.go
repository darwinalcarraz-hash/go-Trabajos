package main

import "fmt"

type InformacionProducto interface {
	MostrarInfo() string
}

type ProductoBase struct {
	ID       int
	Nombre   string
	Precio   float64
	Cantidad int
}

func (p ProductoBase) MostrarInfo() string {
	return fmt.Sprintf("ID: %d | Nombre: %s | Precio: %.2f | Cantidad: %d",
		p.ID, p.Nombre, p.Precio, p.Cantidad)
}

type Electronico struct {
	ProductoBase
	GarantiaMeses int
}

func (e Electronico) MostrarInfo() string {
	return fmt.Sprintf("%s | Garantía: %d meses", e.ProductoBase.MostrarInfo(), e.GarantiaMeses)
}

type Alimento struct {
	ProductoBase
	FechaExpiracion string
}

func (a Alimento) MostrarInfo() string {
	return fmt.Sprintf("%s | Expira: %s", a.ProductoBase.MostrarInfo(), a.FechaExpiracion)
}

func NuevoProductoElectronico(id int, nombre string, precio float64, cantidad int, garantia int) Electronico {
	return Electronico{
		ProductoBase:  ProductoBase{ID: id, Nombre: nombre, Precio: precio, Cantidad: cantidad},
		GarantiaMeses: garantia,
	}
}

func NuevoProductoAlimento(id int, nombre string, precio float64, cantidad int, fechaExp string) Alimento {
	return Alimento{
		ProductoBase:    ProductoBase{ID: id, Nombre: nombre, Precio: precio, Cantidad: cantidad},
		FechaExpiracion: fechaExp,
	}
}

type Inventario struct {
	productos []InformacionProducto
}

func (inv *Inventario) AgregarProducto(p InformacionProducto) {
	inv.productos = append(inv.productos, p)
}

func (inv Inventario) ListarProductos() {
	if len(inv.productos) == 0 {
		fmt.Println("Inventario vacío.")
		return
	}
	fmt.Println("=== LISTA DE PRODUCTOS ===")
	for i, p := range inv.productos {
		fmt.Printf("%d. %s\n", i+1, p.MostrarInfo())
	}
}

func main() {
	inv := &Inventario{}

	inv.AgregarProducto(NuevoProductoElectronico(1, "Laptop", 3500.50, 10, 24))
	inv.AgregarProducto(NuevoProductoAlimento(2, "Leche", 4.25, 50, "2026-12-01"))

	inv.ListarProductos()
}
