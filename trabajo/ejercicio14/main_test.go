package main

import (
	"errors"
	"testing"
)

func listaBase() []Producto {
	return []Producto{
		{Nombre: "Leche", Precio: 10, Stock: 5},
		{Nombre: "Pan", Precio: 3, Stock: 2},
	}
}

func TestTotalStock(t *testing.T) {
	if obtenido := TotalStock(listaBase()); obtenido != 7 {
		t.Errorf("TotalStock(Leche 5, Pan 2) = %d; se esperaba 7", obtenido)
	}
	if obtenido := TotalStock(nil); obtenido != 0 {
		t.Errorf("TotalStock(lista vacía) = %d; se esperaba 0", obtenido)
	}
}

func TestExiste(t *testing.T) {
	catalogo := map[string]float64{"Leche": 10, "Agua": 0}
	casos := []struct {
		nombre   string
		esperado bool
	}{
		{"Leche", true},
		{"Café", false},
		{"Agua", true},
	}
	for _, c := range casos {
		if obtenido := Existe(catalogo, c.nombre); obtenido != c.esperado {
			t.Errorf("Existe(catalogo, %q) = %v; se esperaba %v", c.nombre, obtenido, c.esperado)
		}
	}
}

func TestBuscarProducto(t *testing.T) {
	p, err := BuscarProducto(listaBase(), "Pan")
	if err != nil || p != (Producto{Nombre: "Pan", Precio: 3, Stock: 2}) {
		t.Errorf("BuscarProducto(lista, \"Pan\") = %v, %v; se esperaba {Pan 3 2}, nil", p, err)
	}
	p, err = BuscarProducto(listaBase(), "Café")
	if !errors.Is(err, ErrNoEncontrado) || p != (Producto{}) {
		t.Errorf("BuscarProducto(lista, \"Café\") = %v, %v; se esperaba { 0 0}, producto no encontrado", p, err)
	}
}

func TestAgregar(t *testing.T) {
	lista, err := Agregar(listaBase(), Producto{Nombre: "Café", Precio: 25, Stock: 4})
	if err != nil || len(lista) != 3 || lista[2].Nombre != "Café" {
		t.Errorf("Agregar(lista, Café) = %v, %v; se esperaba la lista con Café al final y nil", lista, err)
	}
	lista, err = Agregar(listaBase(), Producto{Nombre: "Leche", Precio: 12, Stock: 1})
	if !errors.Is(err, ErrDuplicado) || len(lista) != 2 || lista[0].Precio != 10 {
		t.Errorf("Agregar(lista, Leche) = %v, %v; se esperaba la lista sin cambios y ErrDuplicado", lista, err)
	}
}
