package main

import (
	"errors"
	"fmt"
)

var ErrSinStock = errors.New("stock insuficiente")

// Un tipo propio: por dentro es un float64.
type Monto float64

type Producto struct {
	Nombre string
	Precio float64
	Stock  int
}

/*
EJERCICIO 1 — método con receptor por valor
ConDescuento devuelve el monto con el «porcentaje» de descuento aplicado.
Solo lee y calcula: el monto original no cambia.
Ej: Monto(100).ConDescuento(10) -> 90
Ej: Monto(250).ConDescuento(20) -> 200
*/
func (m Monto) ConDescuento(porcentaje float64) Monto {
	c := Monto(porcentaje)
	conDescuento := m * (c / 100)
	return m - conDescuento
}

/*
EJERCICIO 2 — método con receptor por puntero
Reponer suma «cantidad» al «Stock» del producto original.
Ej: leche := Producto{"Leche", 10, 5}; leche.Reponer(3) -> leche.Stock queda en 8
*/
func (p *Producto) Reponer(cantidad int) {
	p.Stock = p.Stock + cantidad
}

/*
EJERCICIO 3 — método por puntero que devuelve un error
Vender descuenta «cantidad» del «Stock».
Si se piden más unidades de las que hay, devuelve ErrSinStock
y el «Stock» NO cambia.
Si todo va bien, descuenta y devuelve nil.
Ej: Stock 5, Vender(3) -> nil (queda 2)
Ej: Stock 5, Vender(9) -> ErrSinStock (sigue en 5)
*/
func (p *Producto) Vender(cantidad int) error {
	if cantidad > p.Stock {
		return ErrSinStock
	}
	p.Stock = p.Stock - cantidad
	return nil
}

/*
EJERCICIO 4 — el método String()
String devuelve el monto con signo $ y dos decimales.
Con este método, fmt.Println imprime el monto así, sin que usted lo llame.
Ej: Monto(1500).String() -> "$1500.00"
Ej: fmt.Println(Monto(9.5)) -> $9.50
*/
func (m Monto) String() string {
	return fmt.Sprintf("$%.2f", m)
}

func main() {
	fmt.Println("Respuesta de ejercicio 1:", Monto(100).ConDescuento(10))

	leche := Producto{Nombre: "Leche", Precio: 10, Stock: 5}
	leche.Reponer(3)
	fmt.Println("Respuesta de ejercicio 2:", leche.Stock)

	fmt.Println("Respuesta de ejercicio 3:", leche.Vender(2), leche.Stock)
	fmt.Println("Respuesta de ejercicio 3:", leche.Vender(99), leche.Stock)

	fmt.Println("Respuesta de ejercicio 4:", Monto(1500))
}
