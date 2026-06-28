package models

import "time"

// Producto representa un artículo disponible en el comercio.
type Producto struct {
	ID          int     `json:"id"`
	Nombre      string  `json:"nombre"`
	Categoria   string  `json:"categoria"`
	Precio      float64 `json:"precio"`
	Stock       int     `json:"stock"`
	StockMinimo int     `json:"stock_minimo"`
}

// Cliente representa al comprador registrado.
type Cliente struct {
	ID       int    `json:"id"`
	Nombre   string `json:"nombre"`
	Cedula   string `json:"cedula"`
	Telefono string `json:"telefono"`
}

// ItemVenta representa un producto dentro de una venta.
type ItemVenta struct {
	ProductoID int     `json:"producto_id"`
	Nombre     string  `json:"nombre,omitempty"`
	Cantidad   int     `json:"cantidad"`
	Precio     float64 `json:"precio"`
	Subtotal   float64 `json:"subtotal"`
}

// Venta representa una transacción de compra.
type Venta struct {
	ID        int         `json:"id"`
	ClienteID int         `json:"cliente_id"`
	Items     []ItemVenta `json:"items"`
	Total     float64     `json:"total"`
	Fecha     time.Time   `json:"fecha"`
	Estado    string      `json:"estado"`
}

// ReporteResume información útil para la administración del negocio.
type Reporte struct {
	TotalProductos     int        `json:"total_productos"`
	TotalClientes      int        `json:"total_clientes"`
	TotalVentas        int        `json:"total_ventas"`
	IngresosTotales    float64    `json:"ingresos_totales"`
	ProductosBajoStock []Producto `json:"productos_bajo_stock"`
}

// ErrorResponse estandariza respuestas de error en JSON.
type ErrorResponse struct {
	Error string `json:"error"`
}
