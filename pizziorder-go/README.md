# 🍕 PizziOrder Pro

## Sistema de Gestión de Pedidos para Pizzería desarrollado en Go

**PizziOrder Pro** es una aplicación desarrollada completamente en **Go (Golang)** para gestionar las principales operaciones de una pizzería de forma organizada, modular y eficiente.

El proyecto permite administrar clientes y productos, crear y gestionar pedidos, controlar el estado de las órdenes y consultar información relevante sobre las operaciones realizadas.

Además de las funcionalidades principales, el sistema incorpora herramientas complementarias como **Pizzi Insights** y **Pizzi Suggest**, desarrolladas como valor adicional para acercar la aplicación al funcionamiento de un sistema real de gestión.

---

## 🎯 Objetivo del proyecto

Desarrollar un sistema de gestión aplicando los fundamentos del lenguaje Go y los conceptos estudiados durante la asignatura, especialmente:

- Estructuras (`struct`)
- Funciones y métodos
- Organización mediante paquetes
- Encapsulación
- Métodos setter
- Manejo de errores
- Creación e implementación de interfaces
- Polimorfismo mediante interfaces

El proyecto busca demostrar la aplicación práctica de estos conceptos dentro de un sistema funcional y organizado.

---

## ⚙️ Funcionalidades principales

### 👤 Gestión de clientes

Permite administrar la información de los clientes de la pizzería.

Entre sus funcionalidades se encuentran:

- Registro de clientes.
- Consulta de clientes.
- Administración de información.
- Identificación de clientes frecuentes.

### 🍕 Gestión de productos

Permite administrar el catálogo de productos disponibles.

El sistema permite:

- Registrar productos.
- Consultar el catálogo.
- Actualizar información.
- Gestionar precios.
- Validar los datos antes de realizar modificaciones.

### 🧾 Gestión de pedidos

Permite registrar y administrar las órdenes realizadas por los clientes.

Incluye:

- Selección del cliente.
- Selección de productos.
- Registro de cantidades.
- Cálculo del total.
- Consulta de pedidos.
- Seguimiento del estado de la orden.

Los pedidos pueden avanzar por diferentes estados de atención, permitiendo representar el flujo operativo de una pizzería.

---

## 💡 Aplicación de conceptos de Go

### 🔒 Encapsulación

Las estructuras del sistema utilizan atributos privados para proteger la información y controlar su acceso desde otros paquetes.

Esto permite evitar modificaciones directas y mantener una mejor organización de los datos.

### 🔧 Métodos setter

Se implementan métodos setter para modificar determinados atributos privados de manera controlada.

Por ejemplo, la actualización del precio de un producto se realiza mediante un método específico en lugar de modificar directamente el atributo.

### ⚠️ Manejo de errores

El sistema incorpora validaciones y manejo de errores para evitar el procesamiento de información incorrecta.

Entre las situaciones controladas se encuentran:

- Campos obligatorios vacíos.
- Precios inválidos.
- Cantidades incorrectas.
- Identificadores inexistentes.
- Opciones no válidas ingresadas por el usuario.

### 🔌 Interfaces

Se utilizan interfaces para definir comportamientos comunes que pueden ser implementados por diferentes componentes del sistema.

Esto permite reducir el acoplamiento y mantener una estructura más flexible.

### 🔄 Polimorfismo

Mediante las interfaces, el sistema puede trabajar con diferentes tipos que implementen un mismo comportamiento.

Esto facilita la reutilización del código y permite futuras ampliaciones del proyecto.

---

## ✨ Plus creativo

PizziOrder Pro incorpora funcionalidades adicionales que complementan la gestión tradicional de pedidos.

### 📊 Pizzi Insights

Módulo orientado a proporcionar información estadística sobre las operaciones registradas en el sistema.

Permite obtener una visión general del comportamiento de los pedidos y productos.

### 🍕 Pizzi Suggest

Funcionalidad de recomendación que permite sugerir productos disponibles dentro del catálogo de la pizzería.

### 🚚 Seguimiento de pedidos

Los pedidos pueden gestionarse mediante diferentes estados, permitiendo representar su evolución durante el proceso de atención.

---

## 📂 Estructura del proyecto

```text
pizziorder-go/
│
├── go.mod
├── main.go
│
├── models/
│   ├── cliente.go
│   ├── producto.go
│   ├── pedido.go
│   └── detalle_pedido.go
│
├── clientes/
│   ├── cliente_service.go
│   └── cliente_utils.go
│
├── productos/
│   ├── producto_service.go
│   └── producto_utils.go
│
├── pedidos/
│   ├── pedido_service.go
│   └── pedido_utils.go
│
├── reportes/
│   └── reporte_service.go
│
├── utilidades/
│   ├── input.go
│   ├── validaciones.go
│   └── mensajes.go
│
└── README.md
