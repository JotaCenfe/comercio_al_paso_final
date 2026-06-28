# comercio_al_paso_final

# Sistema Web Comercio al Paso

## Descripción del proyecto

El proyecto **Sistema Web Comercio al Paso** es una aplicación web desarrollada en el lenguaje de programación **Go**, orientada a la gestión básica de un comercio pequeño o emprendimiento de venta rápida.

El sistema permite administrar productos, clientes, ventas, inventario y reportes mediante servicios web de tipo REST. La información se intercambia en formato **JSON**, permitiendo que el sistema pueda ser probado desde el navegador, Postman, Thunder Client u otra herramienta similar.

Este proyecto fue desarrollado como parte de la asignatura **Programación Orientada a Objetos**, integrando conceptos de estructuras, paquetes, servicios web, pruebas unitarias y concurrencia.

---

## Objetivo general

Desarrollar una aplicación web para la gestión de un comercio al paso, utilizando Go, servicios REST, JSON, programación orientada a objetos y concurrencia, con la finalidad de administrar productos, clientes, ventas, inventario y reportes de manera organizada y funcional.

---

## Funcionalidades principales

El sistema permite realizar las siguientes operaciones:

* Consultar el estado del servidor.
* Listar productos disponibles.
* Registrar nuevos productos.
* Consultar productos por ID.
* Actualizar información de productos.
* Eliminar productos.
* Reabastecer stock de productos.
* Listar clientes.
* Registrar clientes.
* Listar ventas.
* Registrar ventas.
* Descontar automáticamente el stock al realizar una venta.
* Generar un reporte resumen de ventas e inventario.
* Ejecutar una simulación de concurrencia.

---

## Productos de ejemplo

El sistema trabaja con productos tecnológicos de ejemplo:

* Audífonos Bluetooth.
* Mouse Gamer.
* Teclado Mecánico.
* Memoria USB 64GB.
* Cargador Tipo C.

---

## Tecnologías utilizadas

* **Go**: lenguaje principal de programación.
* **net/http**: creación del servidor web y manejo de rutas.
* **encoding/json**: serialización y deserialización de datos JSON.
* **Goroutines**: manejo de concurrencia.
* **WaitGroup**: sincronización de procesos concurrentes.
* **Mutex / RWMutex**: protección de datos compartidos.
* **Testing**: pruebas unitarias.
* **GitHub**: repositorio del proyecto.
* **Visual Studio Code**: entorno de desarrollo.

---

## Estructura del proyecto

```text
comercio_al_paso_final/
│
├── main.go
├── go.mod
├── README.md
│
├── models/
│   └── models.go
│
├── store/
│   ├── store.go
│   └── store_test.go
│
├── handlers/
│   └── handlers.go
│
└── services/
```

---

## Descripción de carpetas y archivos

### `main.go`

Contiene el punto de inicio del sistema. En este archivo se inicializa el servidor web y se configura la ejecución en el puerto `8080`.

### `models/`

Contiene las estructuras principales del sistema, como producto, cliente, venta e ítem de venta.

### `store/`

Contiene la lógica de almacenamiento en memoria, control de inventario, registro de ventas, reportes y manejo de concurrencia.

### `handlers/`

Contiene los manejadores HTTP encargados de recibir las solicitudes, procesarlas y devolver respuestas en formato JSON.

### `services/`

Carpeta destinada a la organización de servicios o lógica complementaria del sistema, en caso de requerirse ampliaciones futuras.

---

## Servicios web implementados

| Método | Ruta                          | Descripción                               |
| ------ | ----------------------------- | ----------------------------------------- |
| GET    | `/health`                     | Verifica el estado del servidor           |
| GET    | `/productos`                  | Lista todos los productos                 |
| POST   | `/productos`                  | Registra un nuevo producto                |
| GET    | `/productos/{id}`             | Consulta un producto por ID               |
| PUT    | `/productos/{id}`             | Actualiza un producto existente           |
| DELETE | `/productos/{id}`             | Elimina un producto                       |
| POST   | `/productos/{id}/reabastecer` | Reabastece el stock de un producto        |
| GET    | `/clientes`                   | Lista todos los clientes                  |
| POST   | `/clientes`                   | Registra un nuevo cliente                 |
| GET    | `/ventas`                     | Lista todas las ventas                    |
| POST   | `/ventas`                     | Registra una nueva venta                  |
| GET    | `/reportes/resumen`           | Muestra el resumen de ventas e inventario |
| POST   | `/simulacion/concurrencia`    | Ejecuta una simulación de concurrencia    |

---

## Requisitos para ejecutar el proyecto

Para ejecutar el sistema se necesita tener instalado:

* Go.
* Visual Studio Code u otro editor de código.
* Navegador web.
* Opcionalmente Postman o Thunder Client para probar servicios `POST`, `PUT` y `DELETE`.

---

## Cómo ejecutar el proyecto

1. Clonar o descargar este repositorio.

2. Abrir la carpeta del proyecto en Visual Studio Code.

3. Abrir una terminal en la raíz del proyecto.

4. Ejecutar el siguiente comando:

```bash
go run .
```

5. Si el servidor inicia correctamente, aparecerá un mensaje similar a:

```text
Servidor Comercio al Paso iniciado en http://localhost:8080
```

6. Abrir el navegador e ingresar a:

```text
http://localhost:8080
```

---

## Rutas principales para probar en navegador

Las siguientes rutas pueden probarse directamente desde el navegador:

```text
http://localhost:8080
http://localhost:8080/health
http://localhost:8080/productos
http://localhost:8080/clientes
http://localhost:8080/ventas
http://localhost:8080/reportes/resumen
```

---

## Ejemplo de registro de venta

Para registrar una venta se puede utilizar Postman o Thunder Client con el método `POST` en la siguiente ruta:

```text
http://localhost:8080/ventas
```

Cuerpo JSON de ejemplo:

```json
{
  "cliente_id": 1,
  "items": [
    {
      "producto_id": 1,
      "cantidad": 2
    },
    {
      "producto_id": 2,
      "cantidad": 1
    }
  ]
}
```

Al registrar la venta, el sistema descuenta automáticamente el stock de los productos vendidos.

---

## Pruebas unitarias

Para ejecutar las pruebas unitarias del proyecto se debe usar el siguiente comando:

```bash
go test ./...
```

Este comando permite validar la lógica principal del sistema, especialmente las funciones relacionadas con productos, ventas, inventario y almacenamiento.

---

## Aplicación de programación orientada a objetos

El proyecto aplica programación orientada a objetos en Go mediante:

* Uso de estructuras para representar entidades del sistema.
* Separación de responsabilidades mediante paquetes.
* Encapsulación de la lógica en el paquete `store`.
* Métodos y funciones asociadas al comportamiento del sistema.
* Organización modular para facilitar mantenimiento y escalabilidad.

---

## Aplicación de concurrencia

El sistema incorpora concurrencia para simular solicitudes simultáneas, principalmente en el registro de ventas. Para ello se utilizan:

* Goroutines.
* WaitGroup.
* Canales.
* Mutex / RWMutex.

Esto permite demostrar cómo Go puede manejar varias operaciones al mismo tiempo, protegiendo los datos compartidos del sistema, como el inventario.

---

## Evidencias del funcionamiento

Durante la demostración del proyecto se evidencian los siguientes puntos:

* Ejecución correcta del servidor.
* Consulta de productos en formato JSON.
* Consulta de clientes.
* Consulta de ventas.
* Registro de una venta.
* Descuento automático de stock.
* Consulta del reporte resumen.
* Simulación de concurrencia.
* Ejecución de pruebas unitarias.

---

## Visualización futura del sistema

En futuras versiones, el sistema podría incorporar:

* Base de datos MySQL o PostgreSQL.
* Interfaz gráfica web.
* Autenticación de usuarios.
* Roles de administrador y vendedor.
* Reportes en PDF o Excel.
* Facturación electrónica.
* Notificaciones de bajo stock.
* Despliegue en la nube.
* Versión móvil.

---

## Conclusión

El Sistema Web Comercio al Paso integra los conocimientos de la asignatura Programación Orientada a Objetos mediante una aplicación funcional desarrollada en Go. El proyecto demuestra el uso de estructuras, paquetes, servicios REST, JSON, pruebas unitarias y concurrencia, permitiendo administrar las operaciones básicas de un comercio pequeño de manera organizada y escalable.

---

## Autor

**Jorge Claudio**
Proyecto final de Programación Orientada a Objetos
Fecha: 28 de junio de 2026
