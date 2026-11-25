package main

import (
	"errors"
	"fmt"
	"testing"
)

func TestConDescuento(t *testing.T) {
	casos := []struct {
		monto      Monto
		porcentaje float64
		esperado   Monto
	}{
		{100, 10, 90},
		{250, 20, 200},
		{80, 0, 80},
	}
	for _, c := range casos {
		obtenido := c.monto.ConDescuento(c.porcentaje)
		if obtenido != c.esperado {
			t.Errorf("Monto(%v).ConDescuento(%v) = %v, se esperaba %v", float64(c.monto), c.porcentaje, float64(obtenido), float64(c.esperado))
		}
	}
}

func TestReponer(t *testing.T) {
	leche := Producto{Nombre: "Leche", Precio: 10, Stock: 5}
	leche.Reponer(3)
	if leche.Stock != 8 {
		t.Errorf("con Stock 5, Reponer(3) dejó Stock en %d; se esperaba 8", leche.Stock)
	}
}

func TestVender(t *testing.T) {
	casos := []struct {
		stock, cantidad int
		errEsperado     error
		stockEsperado   int
	}{
		{5, 3, nil, 2},
		{5, 5, nil, 0},
		{5, 9, ErrSinStock, 5},
	}
	for _, c := range casos {
		p := Producto{Nombre: "Leche", Precio: 10, Stock: c.stock}
		err := p.Vender(c.cantidad)
		if !errors.Is(err, c.errEsperado) {
			t.Errorf("con Stock %d, Vender(%d) devolvió el error %v; se esperaba %v", c.stock, c.cantidad, err, c.errEsperado)
		}
		if p.Stock != c.stockEsperado {
			t.Errorf("con Stock %d, Vender(%d) dejó Stock en %d; se esperaba %d", c.stock, c.cantidad, p.Stock, c.stockEsperado)
		}
	}
}

func TestString(t *testing.T) {
	if obtenido := Monto(1500).String(); obtenido != "$1500.00" {
		t.Errorf("Monto(1500).String() = %q, se esperaba %q", obtenido, "$1500.00")
	}
	if obtenido := fmt.Sprint(Monto(9.5)); obtenido != "$9.50" {
		t.Errorf("fmt imprimió Monto(9.5) como %q, se esperaba %q", obtenido, "$9.50")
	}
}
