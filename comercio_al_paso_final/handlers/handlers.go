package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"comercio-al-paso/models"
	"comercio-al-paso/store"
)

type API struct {
	DS *store.DataStore
}

type ventaRequest struct {
	ClienteID int                `json:"cliente_id"`
	Items     []models.ItemVenta `json:"items"`
}

type reabastecerRequest struct {
	Cantidad int `json:"cantidad"`
}

func (api *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", api.home)
	mux.HandleFunc("/health", api.health)
	mux.HandleFunc("/productos", api.productos)
	mux.HandleFunc("/productos/", api.productoByID)
	mux.HandleFunc("/clientes", api.clientes)
	mux.HandleFunc("/ventas", api.ventas)
	mux.HandleFunc("/reportes/resumen", api.reporte)
	mux.HandleFunc("/simulacion/concurrencia", api.simulacionConcurrencia)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, models.ErrorResponse{Error: msg})
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(dst)
}

func idFromPath(path, prefix string) (int, error) {
	idText := strings.TrimPrefix(path, prefix)
	idText = strings.Trim(idText, "/")
	if strings.Contains(idText, "/") {
		idText = strings.Split(idText, "/")[0]
	}
	return strconv.Atoi(idText)
}

func (api *API) home(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"sistema":   "Comercio al Paso",
		"version":   "1.0",
		"servicios": []string{"GET /health", "GET /productos", "POST /productos", "GET /productos/{id}", "PUT /productos/{id}", "DELETE /productos/{id}", "POST /productos/{id}/reabastecer", "GET /clientes", "POST /clientes", "GET /ventas", "POST /ventas", "GET /reportes/resumen", "POST /simulacion/concurrencia"},
	})
}

func (api *API) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"estado": "ok"})
}

func (api *API) productos(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, api.DS.ListProductos())
	case http.MethodPost:
		var p models.Producto
		if err := decodeJSON(r, &p); err != nil {
			writeError(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		created, err := api.DS.CreateProducto(p)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, created)
	default:
		writeError(w, http.StatusMethodNotAllowed, "método no permitido")
	}
}

func (api *API) productoByID(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/reabastecer") {
		api.reabastecer(w, r)
		return
	}
	id, err := idFromPath(r.URL.Path, "/productos/")
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	switch r.Method {
	case http.MethodGet:
		p, err := api.DS.GetProducto(id)
		if err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, p)
	case http.MethodPut:
		var p models.Producto
		if err := decodeJSON(r, &p); err != nil {
			writeError(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		updated, err := api.DS.UpdateProducto(id, p)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, updated)
	case http.MethodDelete:
		if err := api.DS.DeleteProducto(id); err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"mensaje": "producto eliminado"})
	default:
		writeError(w, http.StatusMethodNotAllowed, "método no permitido")
	}
}

func (api *API) reabastecer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "método no permitido")
		return
	}
	id, err := idFromPath(strings.TrimSuffix(r.URL.Path, "/reabastecer"), "/productos/")
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	var req reabastecerRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	p, err := api.DS.ReabastecerProducto(id, req.Cantidad)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (api *API) clientes(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, api.DS.ListClientes())
	case http.MethodPost:
		var c models.Cliente
		if err := decodeJSON(r, &c); err != nil {
			writeError(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		created, err := api.DS.CreateCliente(c)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, created)
	default:
		writeError(w, http.StatusMethodNotAllowed, "método no permitido")
	}
}

func (api *API) ventas(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, api.DS.ListVentas())
	case http.MethodPost:
		var req ventaRequest
		if err := decodeJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		venta, err := api.DS.CreateVenta(req.ClienteID, req.Items)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, venta)
	default:
		writeError(w, http.StatusMethodNotAllowed, "método no permitido")
	}
}

func (api *API) reporte(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "método no permitido")
		return
	}
	writeJSON(w, http.StatusOK, api.DS.Reporte())
}

// simulacionConcurrencia demuestra concurrencia procesando varias ventas al mismo tiempo.
func (api *API) simulacionConcurrencia(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "método no permitido")
		return
	}
	var wg sync.WaitGroup
	resultados := make(chan string, 5)
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			_, err := api.DS.CreateVenta(1, []models.ItemVenta{{ProductoID: 1, Cantidad: 1}})
			if err != nil {
				resultados <- "venta concurrente " + strconv.Itoa(n) + ": " + err.Error()
				return
			}
			resultados <- "venta concurrente " + strconv.Itoa(n) + ": procesada"
		}(i + 1)
	}
	wg.Wait()
	close(resultados)
	res := []string{}
	for msg := range resultados {
		res = append(res, msg)
	}
	writeJSON(w, http.StatusOK, map[string]any{"resultados": res, "reporte": api.DS.Reporte()})
}
