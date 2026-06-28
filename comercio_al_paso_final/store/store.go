package store

import (
	"errors"
	"strings"
	"sync"
	"time"

	"comercio-al-paso/models"
)

var (
	ErrNotFound          = errors.New("registro no encontrado")
	ErrInvalidData       = errors.New("datos inválidos")
	ErrInsufficientStock = errors.New("stock insuficiente")
)

// DataStore encapsula el almacenamiento en memoria y protege los datos con mutex.
type DataStore struct {
	mu             sync.RWMutex
	productos      map[int]models.Producto
	clientes       map[int]models.Cliente
	ventas         map[int]models.Venta
	nextProductoID int
	nextClienteID  int
	nextVentaID    int
}

func NewDataStore() *DataStore {
	ds := &DataStore{
		productos:      map[int]models.Producto{},
		clientes:       map[int]models.Cliente{},
		ventas:         map[int]models.Venta{},
		nextProductoID: 1,
		nextClienteID:  1,
		nextVentaID:    1,
	}
	ds.seed()
	return ds
}

func (ds *DataStore) seed() {
	ds.CreateProducto(models.Producto{Nombre: "Audífonos Bluetooth", Categoria: "Tecnología", Precio: 18.50, Stock: 10, StockMinimo: 3})
	ds.CreateProducto(models.Producto{Nombre: "Mouse Gamer", Categoria: "Tecnología", Precio: 15.75, Stock: 8, StockMinimo: 2})
	ds.CreateProducto(models.Producto{Nombre: "Teclado Mecánico", Categoria: "Tecnología", Precio: 35.00, Stock: 5, StockMinimo: 2})
	ds.CreateProducto(models.Producto{Nombre: "Memoria USB 64GB", Categoria: "Tecnología", Precio: 9.99, Stock: 15, StockMinimo: 4})
	ds.CreateProducto(models.Producto{Nombre: "Cargador Tipo C", Categoria: "Accesorios", Precio: 12.25, Stock: 12, StockMinimo: 3})
	ds.CreateCliente(models.Cliente{Nombre: "Cliente General", Cedula: "9999999999", Telefono: "0000000000"})
}

func (ds *DataStore) CreateProducto(p models.Producto) (models.Producto, error) {
	if strings.TrimSpace(p.Nombre) == "" || p.Precio <= 0 || p.Stock < 0 {
		return models.Producto{}, ErrInvalidData
	}
	ds.mu.Lock()
	defer ds.mu.Unlock()
	p.ID = ds.nextProductoID
	ds.nextProductoID++
	ds.productos[p.ID] = p
	return p, nil
}

func (ds *DataStore) ListProductos() []models.Producto {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	productos := make([]models.Producto, 0, len(ds.productos))
	for _, p := range ds.productos {
		productos = append(productos, p)
	}
	return productos
}

func (ds *DataStore) GetProducto(id int) (models.Producto, error) {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	p, ok := ds.productos[id]
	if !ok {
		return models.Producto{}, ErrNotFound
	}
	return p, nil
}

func (ds *DataStore) UpdateProducto(id int, p models.Producto) (models.Producto, error) {
	if strings.TrimSpace(p.Nombre) == "" || p.Precio <= 0 || p.Stock < 0 {
		return models.Producto{}, ErrInvalidData
	}
	ds.mu.Lock()
	defer ds.mu.Unlock()
	if _, ok := ds.productos[id]; !ok {
		return models.Producto{}, ErrNotFound
	}
	p.ID = id
	ds.productos[id] = p
	return p, nil
}

func (ds *DataStore) DeleteProducto(id int) error {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	if _, ok := ds.productos[id]; !ok {
		return ErrNotFound
	}
	delete(ds.productos, id)
	return nil
}

func (ds *DataStore) ReabastecerProducto(id, cantidad int) (models.Producto, error) {
	if cantidad <= 0 {
		return models.Producto{}, ErrInvalidData
	}
	ds.mu.Lock()
	defer ds.mu.Unlock()
	p, ok := ds.productos[id]
	if !ok {
		return models.Producto{}, ErrNotFound
	}
	p.Stock += cantidad
	ds.productos[id] = p
	return p, nil
}

func (ds *DataStore) CreateCliente(c models.Cliente) (models.Cliente, error) {
	if strings.TrimSpace(c.Nombre) == "" {
		return models.Cliente{}, ErrInvalidData
	}
	ds.mu.Lock()
	defer ds.mu.Unlock()
	c.ID = ds.nextClienteID
	ds.nextClienteID++
	ds.clientes[c.ID] = c
	return c, nil
}

func (ds *DataStore) ListClientes() []models.Cliente {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	clientes := make([]models.Cliente, 0, len(ds.clientes))
	for _, c := range ds.clientes {
		clientes = append(clientes, c)
	}
	return clientes
}

func (ds *DataStore) CreateVenta(clienteID int, items []models.ItemVenta) (models.Venta, error) {
	if len(items) == 0 {
		return models.Venta{}, ErrInvalidData
	}
	ds.mu.Lock()
	defer ds.mu.Unlock()
	if _, ok := ds.clientes[clienteID]; !ok {
		return models.Venta{}, ErrNotFound
	}

	ventaItems := make([]models.ItemVenta, 0, len(items))
	total := 0.0
	for _, item := range items {
		p, ok := ds.productos[item.ProductoID]
		if !ok {
			return models.Venta{}, ErrNotFound
		}
		if item.Cantidad <= 0 {
			return models.Venta{}, ErrInvalidData
		}
		if p.Stock < item.Cantidad {
			return models.Venta{}, ErrInsufficientStock
		}
	}

	for _, item := range items {
		p := ds.productos[item.ProductoID]
		p.Stock -= item.Cantidad
		ds.productos[p.ID] = p
		subtotal := float64(item.Cantidad) * p.Precio
		total += subtotal
		ventaItems = append(ventaItems, models.ItemVenta{ProductoID: p.ID, Nombre: p.Nombre, Cantidad: item.Cantidad, Precio: p.Precio, Subtotal: subtotal})
	}

	venta := models.Venta{ID: ds.nextVentaID, ClienteID: clienteID, Items: ventaItems, Total: total, Fecha: time.Now(), Estado: "PROCESADA"}
	ds.nextVentaID++
	ds.ventas[venta.ID] = venta
	return venta, nil
}

func (ds *DataStore) ListVentas() []models.Venta {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	ventas := make([]models.Venta, 0, len(ds.ventas))
	for _, v := range ds.ventas {
		ventas = append(ventas, v)
	}
	return ventas
}

func (ds *DataStore) Reporte() models.Reporte {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	ingresos := 0.0
	for _, v := range ds.ventas {
		ingresos += v.Total
	}
	bajoStock := []models.Producto{}
	for _, p := range ds.productos {
		if p.Stock <= p.StockMinimo {
			bajoStock = append(bajoStock, p)
		}
	}
	return models.Reporte{TotalProductos: len(ds.productos), TotalClientes: len(ds.clientes), TotalVentas: len(ds.ventas), IngresosTotales: ingresos, ProductosBajoStock: bajoStock}
}
