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
	return fmt.Sprintf(
		"ID:       %d\nNombre:   %s\nPrecio:   $%.2f\nCantidad: %d unidades",
		p.ID, p.Nombre, p.Precio, p.Cantidad,
	)
}

type Electronico struct {
	ProductoBase
	GarantiaMeses int
}

func (e Electronico) MostrarInfo() string {
	return fmt.Sprintf(
		"%s\nGarantía: %d meses",
		e.ProductoBase.MostrarInfo(), e.GarantiaMeses,
	)
}

type Alimento struct {
	ProductoBase
	FechaExpiracion string
}

func (a Alimento) MostrarInfo() string {
	return fmt.Sprintf(
		"%s\nExpira:   %s",
		a.ProductoBase.MostrarInfo(), a.FechaExpiracion,
	)
}

func NuevoProductoElectronico(id int, nombre string, precio float64, cantidad int, garantia int) Electronico {
	return Electronico{
		ProductoBase: ProductoBase{
			ID:       id,
			Nombre:   nombre,
			Precio:   precio,
			Cantidad: cantidad,
		},
		GarantiaMeses: garantia,
	}
}

func NuevoProductoAlimento(id int, nombre string, precio float64, cantidad int, fechaExp string) Alimento {
	return Alimento{
		ProductoBase: ProductoBase{
			ID:       id,
			Nombre:   nombre,
			Precio:   precio,
			Cantidad: cantidad,
		},
		FechaExpiracion: fechaExp,
	}
}

type Inventario struct {
	Productos []InformacionProducto
}

func NuevoInventario() Inventario {
	return Inventario{
		Productos: []InformacionProducto{},
	}
}

func (inv *Inventario) AgregarProducto(p InformacionProducto) {
	inv.Productos = append(inv.Productos, p)
	fmt.Println("Producto agregado correctamente.")
}

func (inv Inventario) ListarProductos() {
	if len(inv.Productos) == 0 {
		fmt.Println("El inventario está vacío.")
		return
	}
	fmt.Println("===== INVENTARIO =====")
	for _, p := range inv.Productos {
		fmt.Println(p.MostrarInfo())
		fmt.Println("----------------------")
	}
}

func main() {
	inventario := NuevoInventario()

	laptop := NuevoProductoElectronico(1, "Laptop", 850.50, 10, 24)
	mouse := NuevoProductoElectronico(2, "Mouse", 15.99, 50, 12)
	leche := NuevoProductoAlimento(3, "Leche", 1.25, 100, "2026-12-15")
	pan := NuevoProductoAlimento(4, "Pan", 0.50, 200, "2026-11-30")

	inventario.AgregarProducto(laptop)
	inventario.AgregarProducto(mouse)
	inventario.AgregarProducto(leche)
	inventario.AgregarProducto(pan)

	fmt.Println()
	inventario.ListarProductos()
}
