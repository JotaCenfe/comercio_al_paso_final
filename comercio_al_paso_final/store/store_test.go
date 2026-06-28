package store

import (
	"sync"
	"testing"

	"comercio-al-paso/models"
)

func TestCreateProducto(t *testing.T) {
	ds := NewDataStore()
	p, err := ds.CreateProducto(models.Producto{Nombre: "Pan", Categoria: "Panadería", Precio: 0.25, Stock: 20, StockMinimo: 5})
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if p.ID == 0 || p.Nombre != "Pan" {
		t.Fatalf("producto creado incorrectamente: %+v", p)
	}
}

func TestVentaDescuentaStock(t *testing.T) {
	ds := NewDataStore()
	antes, _ := ds.GetProducto(1)
	venta, err := ds.CreateVenta(1, []models.ItemVenta{{ProductoID: 1, Cantidad: 2}})
	if err != nil {
		t.Fatalf("no se esperaba error al crear venta: %v", err)
	}
	despues, _ := ds.GetProducto(1)
	if venta.Total <= 0 {
		t.Fatalf("total inválido: %v", venta.Total)
	}
	if despues.Stock != antes.Stock-2 {
		t.Fatalf("stock no fue descontado correctamente")
	}
}

func TestVentaSinStock(t *testing.T) {
	ds := NewDataStore()
	_, err := ds.CreateVenta(1, []models.ItemVenta{{ProductoID: 1, Cantidad: 9999}})
	if err != ErrInsufficientStock {
		t.Fatalf("se esperaba error de stock insuficiente, se obtuvo: %v", err)
	}
}

func TestVentasConcurrentes(t *testing.T) {
	ds := NewDataStore()
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = ds.CreateVenta(1, []models.ItemVenta{{ProductoID: 1, Cantidad: 1}})
		}()
	}
	wg.Wait()
	producto, _ := ds.GetProducto(1)
	if producto.Stock != 0 {
		t.Errorf("se esperaba stock 0 después de 10 ventas concurrentes, se obtuvo %d", producto.Stock)
	}
}
