# 🍕 PizziOrder Pro

Sistema integral de gestión para pizzería desarrollado **100 % en Go
(Golang)** como proyecto final de la asignatura. Integra los contenidos
estudiados durante las 8 semanas: fundamentos de Go, organización
modular, encapsulación, setters, manejo de errores, interfaces,
polimorfismo, concurrencia, goroutines, canales, servicios web,
serialización JSON y testing.

## 👥 Datos del grupo

-   **Integrante(s):** Lissette Guilindro
-   **Asignatura:** Programación en Go
-   **Proyecto:** PizziOrder Pro
-   **Fecha:** 23 de agosto de 2026

## 🎯 Objetivo

Desarrollar una aplicación modular y funcional que permita administrar
clientes, productos y pedidos de una pizzería, aplicando los conceptos
del lenguaje Go y exponiendo las principales funcionalidades mediante
una API REST con intercambio de datos en formato JSON.

## 💡 Criterio de selección del proyecto

Se seleccionó una pizzería porque representa un escenario real que
integra varias necesidades de software: registro de clientes, catálogo
de productos, creación y seguimiento de pedidos, validaciones, cálculos,
reportes y comunicación entre procesos. Esto permite demostrar de forma
práctica los conceptos estudiados durante la asignatura dentro de un
mismo sistema.

## ⚙️ Funcionalidades principales

-   Gestión de clientes: registro, consulta y actualización.
-   Gestión de productos: catálogo, registro, actualización y
    eliminación.
-   Creación y consulta de pedidos.
-   Cálculo automático de subtotales, descuentos y total.
-   Estados del pedido: Recibido, En preparación, Listo y Entregado.
-   Ticket digital y tiempo estimado de preparación.
-   Cliente frecuente con 5 % de descuento desde el cuarto pedido.
-   **Pizzi Insights:** ventas, ticket promedio y producto estrella.
-   **Pizzi Suggest:** recomendación de una pizza del catálogo.
-   API REST con 8 servicios web.
-   Serialización y deserialización JSON.
-   Procesamiento concurrente mediante goroutines y canales.
-   Pruebas automatizadas con el paquete `testing` de Go.

## 📂 Estructura

``` text
pizziorder-go/
├── main.go
├── go.mod
├── api/
│   ├── server.go
│   └── server_test.go
├── concurrencia/
│   ├── procesador.go
│   └── procesador_test.go
├── models/
│   ├── cliente.go
│   ├── producto.go
│   ├── producto_test.go
│   ├── pedido.go
│   ├── pedido_test.go
│   └── detalle_pedido.go
├── clientes/
├── productos/
├── pedidos/
├── reportes/
└── utilidades/
```

## 🧩 Conceptos integrados

### Unidad 1 --- Fundamentos de Go y funciones

-   **Sintaxis de Go:** uso de variables, tipos de datos, operadores y
    estructura básica del programa.
-   **Condicionales:** uso de `if` y `switch` para validar datos y
    controlar las opciones de los menús.
-   **Estructuras iterativas:** uso de `for` y `range` para recorrer
    clientes, productos, pedidos y mantener los menús interactivos.
-   **Funciones:** separación de las diferentes operaciones del sistema
    en funciones específicas para facilitar la organización del código.
-   **Paquetes:** utilización de paquetes propios como `clientes`,
    `productos`, `pedidos`, `models`, `reportes` y `utilidades` para
    distribuir las responsabilidades de la aplicación.
-   **Importación:** uso de paquetes estándar de Go, además de los
    paquetes internos desarrollados para PizziOrder Pro.

### Unidad 2 --- Estructuras de datos y objetos

-   **Arrays, Slices y Maps:** utilización de estructuras de datos para
    organizar y manipular la información del sistema.
-   **Slices:** manejo de colecciones dinámicas de clientes, productos,
    detalles y pedidos.
-   **Maps:** utilizados para representar y validar información asociada
    mediante pares clave-valor, como los estados permitidos de los
    pedidos.
-   **Structs:** representación de las entidades principales mediante
    estructuras como `Cliente`, `Producto`, `Pedido` y `DetallePedido`.
-   **Métodos:** implementación de comportamientos asociados a los
    modelos, como `CalcularTotal()`, `Subtotal()` y otros métodos de
    consulta y procesamiento.
-   **Constructores:** utilización de funciones como `NuevoCliente()`,
    `NuevoProducto()`, `NuevoPedido()` y `NuevoDetallePedido()` para
    crear objetos de forma controlada.

### Unidad 3 --- POO en Go

-   **Encapsulación:** los campos internos de los modelos son privados.
-   **Setters:** métodos como `SetPrecio`, `SetNombre`, `SetTelefono` y
    `SetEstado` controlan las modificaciones.
-   **Manejo de errores:** se rechazan precios negativos, cantidades
    inválidas, registros inexistentes y estados incorrectos.
-   **Interfaces:** `Calculable`, `Describible` y `Preparacion` definen
    comportamientos.
-   **Polimorfismo:** funciones pueden operar sobre interfaces sin
    depender de un tipo concreto.

### Unidad 4 --- Concurrencia, Testing y Web

-   **Concurrencia:** la API web se ejecuta concurrentemente con el menú
    de consola.
-   **Goroutines:** al crear un pedido desde la API se ejecutan tareas
    independientes para validación, notificación a cocina y estimación
    de preparación.
-   **Canales:** los resultados de las goroutines se comunican mediante
    un canal y luego se integran en la respuesta.
-   **Servicios web:** la aplicación expone 8 operaciones REST.
-   **Serialización:** solicitudes y respuestas utilizan JSON mediante
    `encoding/json`.
-   **Testing:** existen pruebas para modelos, concurrencia y los ocho
    servicios web.

## 🌐 Servicios web REST

Al ejecutar la aplicación, la API queda disponible en
`http://localhost:8080`.

    \# Método   Endpoint                     Funcionalidad
  ---- -------- ---------------------------- ------------------------
     1 GET      `/api/clientes`              Listar clientes
     2 POST     `/api/clientes`              Registrar cliente
     3 GET      `/api/productos`             Listar productos
     4 POST     `/api/productos`             Registrar producto
     5 GET      `/api/pedidos`               Listar pedidos
     6 POST     `/api/pedidos`               Crear pedido
     7 PUT      `/api/pedidos/{id}/estado`   Actualizar estado
     8 GET      `/api/reportes/resumen`      Obtener Pizzi Insights

Endpoint informativo adicional: `GET /api`.

### Ejemplo JSON --- registrar cliente

``` json
{
  "nombre": "Ana Torres",
  "telefono": "0991234567"
}
```

### Ejemplo JSON --- crear pedido

``` json
{
  "cliente_id": 1,
  "items": [
    {"producto_id": 1, "cantidad": 2},
    {"producto_id": 5, "cantidad": 1}
  ]
}
```

La respuesta del pedido incluye también los resultados del procesamiento
concurrente realizado con goroutines y canales.

## 🚀 Ejecución

Requisitos: **Go 1.22 o superior**. No se requieren librerías externas
ni base de datos.

``` bash
go run .
```

Al iniciar se dispone simultáneamente de:

-   Menú interactivo en consola.
-   API REST en `http://localhost:8080/api`.

## 🧪 Testing

Ejecutar todas las pruebas:

``` bash
go test ./...
```

Las pruebas verifican, entre otros casos:

-   rechazo de precios negativos;
-   rechazo de cantidades iguales a cero;
-   cálculo del total de pedidos;
-   procesamiento mediante goroutines y canales;
-   respuesta JSON y códigos HTTP de los 8 servicios web.

## 🌍 Aplicaciones prácticas

La arquitectura utilizada puede adaptarse a restaurantes, cafeterías,
servicios de comida rápida y pequeños comercios que necesiten gestionar
catálogos, clientes, órdenes y reportes. La API REST permite que en el
futuro una aplicación web, móvil, kiosco de autoservicio u otro sistema
consuma las mismas funcionalidades.

## 🔮 Visualización del futuro --- PizziOrder Smart Experience

La evolución propuesta conecta diferentes canales de atención con una
única API y agrega capacidades inteligentes para mejorar la experiencia
del cliente y la toma de decisiones.

``` mermaid
flowchart LR
    A[Cliente Web / Móvil / QR] --> B[PizziOrder Pro API]
    B --> C[Gestión de Pedidos]
    C --> D[Cocina en tiempo real]
    B --> E[Pizzi Suggest]
    E --> F[Recomendaciones personalizadas]
    B --> G[Pizzi Insights]
    G --> H[Predicción de ventas e inventario]
    C --> I[Seguimiento y entrega]
```

### Tecnologías futuras propuestas

-   Aplicación web y móvil conectada a la API REST.
-   Pedidos mediante códigos QR y kioscos de autoservicio.
-   Recomendaciones personalizadas basadas en preferencias de compra.
-   Panel de cocina con actualización de pedidos en tiempo real.
-   Pizzi Insights con análisis predictivo de ventas e inventario.
-   Persistencia en base de datos y autenticación de usuarios.

## 📝 Conclusión reflexiva

PizziOrder Pro permitió integrar en un solo proyecto los conocimientos
desarrollados durante las ocho semanas de la asignatura. El trabajo
evolucionó desde las estructuras y funcionalidades básicas de Go hacia
conceptos de diseño como encapsulación, interfaces y manejo de errores,
para finalmente incorporar concurrencia, servicios web, JSON y pruebas
automatizadas.

Entre los principales retos se encuentran la organización del código en
paquetes, la validación consistente de los datos, la coordinación de
tareas concurrentes y el diseño de servicios web reutilizables. La
solución final demuestra cómo Go puede utilizarse para construir
aplicaciones modulares que posteriormente pueden evolucionar hacia
plataformas web, móviles y sistemas distribuidos.

------------------------------------------------------------------------

**PizziOrder Pro --- Proyecto Final \| Go 1.22+ \| 2026**
