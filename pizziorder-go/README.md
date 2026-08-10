# PizziOrder Pro

Sistema desarrollado **100 % en Go** para la gestión de clientes, productos y pedidos de una pizzería.

## Objetivo

Aplicar los contenidos estudiados en las Unidades 1, 2 y 3 de programación en Go, con énfasis en:

- structs y métodos;
- funciones, condicionales, ciclos y slices;
- encapsulación;
- métodos setter;
- manejo de errores;
- creación e implementación de interfaces;
- polimorfismo mediante interfaces;
- organización modular mediante paquetes.

## Estructura del proyecto

```text
pizziorder-go/
├── go.mod
├── main.go
├── models/
│   ├── cliente.go
│   ├── producto.go
│   ├── pedido.go
│   └── detalle_pedido.go
├── clientes/
│   ├── cliente_service.go
│   └── cliente_utils.go
├── productos/
│   ├── producto_service.go
│   └── producto_utils.go
├── pedidos/
│   ├── pedido_service.go
│   └── pedido_utils.go
├── reportes/
│   └── reporte_service.go
└── utilidades/
    ├── input.go
    ├── validaciones.go
    └── mensajes.go
```

## Descripción de carpetas

- **main.go:** punto de entrada y menú principal.
- **models/:** estructuras principales y aplicación de encapsulación, setters e interfaces.
- **clientes/:** registro, búsqueda, actualización y listado de clientes.
- **productos/:** CRUD de productos y catálogo inicial.
- **pedidos/:** creación, confirmación, consulta, cambio de estado y ticket.
- **reportes/:** estadísticas del negocio y consultas equivalentes a reportes.
- **utilidades/:** entrada de datos, validaciones y mensajes reutilizables.

## Diseño y conceptos implementados

### Encapsulación
Los atributos de `Cliente`, `Producto`, `Pedido` y `DetallePedido` comienzan en minúscula, por lo que no son accesibles directamente desde otros paquetes.

### Métodos setter
Se incluyen métodos como:

- `SetNombre()`
- `SetTelefono()`
- `SetCategoria()`
- `SetPrecio()`
- `SetEstado()`

Estos métodos validan la información antes de modificar los atributos.

### Manejo de errores
Las operaciones inválidas devuelven valores del tipo `error`. Ejemplos: precio negativo, cantidad cero, cliente inexistente, producto inexistente y estado no permitido.

### Interfaces
Se definen las interfaces `Calculable`, `Describible` y `Preparacion`.

### Polimorfismo
Las funciones `mostrarDescripcion`, `mostrarTotal` y `mostrarTiempo` reciben interfaces, permitiendo trabajar con diferentes estructuras sin depender directamente de un tipo concreto.

## Plus creativo

- **Pizzi Insights:** total de ventas, ticket promedio y producto estrella.
- **Pizzi Suggest:** recomendación automática de una pizza.
- **Cliente frecuente:** 5 % de descuento desde el cuarto pedido.
- **Ticket digital:** resumen visual del pedido.
- **Estados:** Recibido, En preparación, Listo y Entregado.
- **Tiempo estimado:** cálculo automático según las unidades solicitadas.

## Cómo ejecutar

1. Instalar Go.
2. Abrir una terminal en la carpeta `pizziorder-go`.
3. Ejecutar:

```bash
go run .
```

No se requieren librerías externas ni una base de datos.

## Descripción técnica

PizziOrder Pro está desarrollado exclusivamente en Go y organizado mediante paquetes para mantener un código modular, claro y fácil de mantener. El sistema integra principios de encapsulación, validación, manejo de errores e interfaces dentro de sus funcionalidades reales.
