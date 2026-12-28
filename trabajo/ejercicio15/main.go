package main

import (
	"errors"
	"fmt"
)

var ErrNoEncontrado = errors.New("producto no encontrado")

type Producto struct {
	Nombre string
	Precio float64
	Stock  int
}

// Ya resuelta: no hay que modificarla.
func BuscarProducto(productos []Producto, nombre string) (Producto, error) {
	for _, p := range productos {
		if p.Nombre == nombre {
			return p, nil
		}
	}
	return Producto{}, ErrNoEncontrado
}

/*
EJERCICIO 1
Ficha devuelve un texto que presenta el producto «p» a una persona.
El precio lleva una Q delante y siempre dos decimales.
Ej: Ficha({Leche 10 5}) -> "Leche: Q10.00 (quedan 5)"
Ej: Ficha({Pan 3.5 2}) -> "Pan: Q3.50 (quedan 2)"
*/
func Ficha(p Producto) string {
	return ""
}

/*
EJERCICIO 2
ValorTotal devuelve cuánto dinero suma todo lo que hay en «productos»,
contando todas las unidades de cada uno.
Ej: [{Leche 10 5} {Pan 3.5 2}] -> 57
Ej: lista vacía -> 0
*/
func ValorTotal(productos []Producto) float64 {
	return 0
}

/*
EJERCICIO 3
Respuesta devuelve lo que se le diría a un cliente que pregunta por «nombre».
Si el producto está en la lista, devuelve su ficha.
Si no está, devuelve una disculpa que mencione lo que buscaba.
Ej: Respuesta(lista, "Pan") -> "Pan: Q3.50 (quedan 2)"
Ej: Respuesta(lista, "Café") -> "Lo sentimos, no tenemos Café"
*/
func Respuesta(productos []Producto, nombre string) string {
	return ""
}

/*
EJERCICIO 4
Este no tiene test: se revisa mirando la pantalla con go run.
Complete main para que imprima un reporte del inventario que cualquier
persona entienda sin saber programar. Las palabras y el diseño los elige usted.
El reporte debe mostrar:
- cada producto de «lista», uno por línea
- el valor total del inventario, con Q y dos decimales
- qué pasa cuando un cliente pregunta por Pan y cuando pregunta por Café
No deben aparecer llaves { } ni la palabra <nil>.
*/
func main() {
	lista := []Producto{
		{Nombre: "Leche", Precio: 10, Stock: 5},
		{Nombre: "Pan", Precio: 3.5, Stock: 2},
	}

	fmt.Println(lista)
}
