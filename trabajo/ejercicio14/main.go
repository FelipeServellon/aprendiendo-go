package main

import (
	"errors"
	"fmt"
)

var ErrNoEncontrado = errors.New("producto no encontrado")
var ErrDuplicado = errors.New("el producto ya existe")

type Producto struct {
	Nombre string
	Precio float64
	Stock  int
}

/*
EJERCICIO 1
TotalStock devuelve cuántas unidades hay en total entre todos los «productos».
Ej: [{Leche 10 5} {Pan 3 2}] -> 7
Ej: lista vacía -> 0
*/
func TotalStock(productos []Producto) int {
	c := 0

	for _, v := range productos {
		c = c + v.Stock
	}

	return c
}

/*
EJERCICIO 2
Existe devuelve true si «nombre» está en el «catalogo», false si no.
Ej: catalogo {"Leche": 10}, Existe(catalogo, "Leche") -> true
Ej: catalogo {"Leche": 10}, Existe(catalogo, "Café") -> false
Ej: catalogo {"Agua": 0}, Existe(catalogo, "Agua") -> true
*/
func Existe(catalogo map[string]float64, nombre string) bool {

	_, existe := catalogo[nombre]
	if existe {
		return true
	}
	return false
}

/*
EJERCICIO 3
BuscarProducto devuelve el producto de la lista que tenga ese «nombre» y nil.
Si no lo encuentra, devuelve un producto vacío y ErrNoEncontrado.
Ej: BuscarProducto(lista, "Pan") -> {Pan 3 2}, nil
Ej: BuscarProducto(lista, "Café") -> { 0 0}, ErrNoEncontrado
*/
func BuscarProducto(productos []Producto, nombre string) (Producto, error) {

	for _, e := range productos {

		if e.Nombre == nombre {
			return e, nil
		}

	}
	return Producto{"", 0, 0}, ErrNoEncontrado
}

/*
EJERCICIO 4
Agregar añade «nuevo» al final de «productos» y devuelve la lista nueva y nil.
Si ya hay un producto con el mismo «Nombre», devuelve «productos» sin cambios
y ErrDuplicado.
Ej: Agregar([{Leche 10 5}], {Pan 3 2}) -> [{Leche 10 5} {Pan 3 2}], nil
Ej: Agregar([{Leche 10 5}], {Leche 12 1}) -> [{Leche 10 5}], ErrDuplicado
*/
func Agregar(productos []Producto, nuevo Producto) ([]Producto, error) {
	for _, n := range productos {
		if nuevo.Nombre == n.Nombre {
			return productos, ErrDuplicado
		}
	}
	productos = append(productos, nuevo)
	return productos, nil
}

func main() {
	lista := []Producto{
		{Nombre: "Leche", Precio: 10, Stock: 5},
		{Nombre: "Pan", Precio: 3, Stock: 2},
	}
	catalogo := map[string]float64{"Leche": 10}

	fmt.Println("Respuesta de ejercicio 1:", TotalStock(lista))
	fmt.Println("Respuesta de ejercicio 2:", Existe(catalogo, "Leche"), Existe(catalogo, "Café"))
	fmt.Println("Respuesta de ejercicio 3:")
	fmt.Println(BuscarProducto(lista, "Pan"))
	fmt.Println(BuscarProducto(lista, "Café"))
	fmt.Println("Respuesta de ejercicio 4:")
	fmt.Println(Agregar(lista, Producto{Nombre: "Café", Precio: 25, Stock: 4}))
	fmt.Println(Agregar(lista, Producto{Nombre: "Leche", Precio: 12, Stock: 1}))
}
