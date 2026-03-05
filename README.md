## Seleccion del lenguaje:
### GOLANG:
Golang, también conocido como Go, es un lenguaje de programación de código abierto desarrollado por Google, diseñado para ser rápido, eficiente y concurrente.

### GIN
Gin es un framework web para Go (Golang) que facilita la creación de aplicaciones web y APIs. Es rápido, eficiente y ofrece características como enrutamiento, middleware, manejo de solicitudes HTTP y soporte para plantillas HTML. Es popular por su rendimiento y simplicidad.


## Ejecucion del proyecto
### paso 1: Instalar dependencias
Descarga las dependencias del módulo con `go mod download` y luego ejecuta `go mod tidy` para agregar automáticamente las dependencias faltantes necesarias para compilar el módulo actual y eliminar las que no se usan.

```bash
go mod download
go mod tidy
```

### paso 2: Ejecutar el proyecto
Ejecuta `go run main.go` para iniciar la aplicación.

```bash
go run main.go
```

## Implementacion del flujo:
### Estructura del proyecto
Es importante seguir la estructura del proyecto para el funcionamiento adecuado de la aplicación.

```
└── 📁auth0-go
    ├── 📁platform                    # Lógica del backend y autenticación
    │   ├── 📁authenticator           # Maneja la autenticación con Auth0
    │   │   └── auth.go
    │   ├── 📁middleware              # Middleware para verificar autenticación
    │   │   └── auth.go
    │   └── 📁router                  # Configura las rutas usando Gin
    │       └── router.go
    ├── 📁web                         # Archivos del frontend
    │   ├── 📁app                     # Handlers para rutas web
    │   │   ├── 📁callback            # Maneja el callback de Auth0
    │   │   │   └── callback.go
    │   │   ├── 📁login               # Página de login
    │   │   │   └── login.go
    │   │   ├── 📁logout              # Página de logout
    │   │   │   └── logout.go
    │   │   └── 📁user                # Página del usuario
    │   │       └── user.go
    │   ├── 📁static                  # Archivos estáticos (JS, CSS)
    │   │   └── 📁js                  # Scripts JavaScript
    │   │       └── user.js
    │   └── 📁template                # Plantillas HTML
    │       ├── home.html
    │       └── user.html
    ├── main.go                       # Punto de entrada de la aplicación
    ├── go.mod                        # Archivo de módulos de Go
    └── README.md                     # Este archivo de documentación
```

### Configuracion Inicial.
Se debe crear la aplicacion en auth0 y tener de referencia los siguientes campos
  Domain
  Client ID
  Client Secret
![alt text](image.png)

Se deben asignar como variables de entorno
```
# The URL of our Auth0 Tenant Domain.
# If you're using a Custom Domain, be sure to set this to that value instead.
AUTH0_DOMAIN='dev-c72x8b1d4gwpw63l.us.auth0.com'

# Our Auth0 application's Client ID.
AUTH0_CLIENT_ID='72PT6gqLbai0dUjCGtDKaeJZjwIKHp4i'

# Our Auth0 application's Client Secret.
AUTH0_CLIENT_SECRET='e6-uQx6naJHroBxeZphkheQDMluWPwEtV4SR6KnLBWn-R_v8alzont1upd5uIL7v'

# The Callback URL of our application.
AUTH0_CALLBACK_URL='http://localhost:3000/callback'
```

## Evidencias

### login
![alt text](image-1.png)

### auth0
![alt text](image-2.png)
![alt text](image-3.png)

### profile y logout
![alt text](image-4.png)

## Dificultades
Error en compilacion del proyecto debido a la version de Go

### Error:
```
build command-line-arguments: cannot load cmp: malformed module path "cmp": missing dot in first path element
```

### Solucion del error
Administrador de diferentes versiones de Golang con Goenv
fuente: https://medium.com/@tinchoram/c%C3%B3mo-administrar-diferentes-versiones-de-golang-con-goenv-ca4f2cbb84c5

En linux.
#### paso 1:
validacion de version actual
```
go version
```

#### paso 2:
Clonar el repositorio de goenv:
```
$ git clone https://github.com/syndbg/goenv.git ~/.goenv
```

#### paso 3:
 Agregar la siguiente línea al archivo ~/.bashrc:
```
export GOENV_ROOT="$HOME/.goenv"
export PATH="$GOENV_ROOT/bin:$PATH"
eval "$(goenv init -)"
```

#### paso 4
Recargar el archivo ~/.bashrc:
```
$ source ~/.bashrc
```

### paso 5
Instalar version requerida
```
$ goenv install 1.26.0
```

### paso 6
Cambio de version de go por una version previamente instalada
```
$ goenv global 1.17.5
```


## Observaciones:

Este laboratorio sirvió como una introducción práctica tanto a Go como al uso de Auth0 para la autenticación, aunque el proyecto es sencillo, cubre los pasos esenciales para arrancar con Go y Auth0.

Este Laboratorio puede servir de guía para futuros laboratorios o proyectos personales donde se quiera incorporar autenticación segura en aplicaciones Go.