package main

import "testing"

func listaBase() []Producto {
	return []Producto{
		{Nombre: "Leche", Precio: 10, Stock: 5},
		{Nombre: "Pan", Precio: 3.5, Stock: 2},
	}
}

func TestFicha(t *testing.T) {
	casos := []struct {
		producto Producto
		esperado string
	}{
		{Producto{Nombre: "Leche", Precio: 10, Stock: 5}, "Leche: Q10.00 (quedan 5)"},
		{Producto{Nombre: "Pan", Precio: 3.5, Stock: 2}, "Pan: Q3.50 (quedan 2)"},
	}
	for _, c := range casos {
		if obtenido := Ficha(c.producto); obtenido != c.esperado {
			t.Errorf("Ficha(%v) = %q; se esperaba %q", c.producto, obtenido, c.esperado)
		}
	}
}

func TestValorTotal(t *testing.T) {
	if obtenido := ValorTotal(listaBase()); obtenido != 57 {
		t.Errorf("ValorTotal(lista) = %v; se esperaba 57", obtenido)
	}
	if obtenido := ValorTotal(nil); obtenido != 0 {
		t.Errorf("ValorTotal(lista vacía) = %v; se esperaba 0", obtenido)
	}
}

func TestRespuesta(t *testing.T) {
	casos := []struct {
		nombre   string
		esperado string
	}{
		{"Pan", "Pan: Q3.50 (quedan 2)"},
		{"Café", "Lo sentimos, no tenemos Café"},
	}
	for _, c := range casos {
		if obtenido := Respuesta(listaBase(), c.nombre); obtenido != c.esperado {
			t.Errorf("Respuesta(lista, %q) = %q; se esperaba %q", c.nombre, obtenido, c.esperado)
		}
	}
}
