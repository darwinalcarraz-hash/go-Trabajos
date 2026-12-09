# Servicio web de tareas en Go

Servicio web hecho en Go con el paquete `gorilla/mux` para gestionar tareas: crear, listar, obtener, actualizar y eliminar. Además permite buscar tareas por título y filtrarlas por estado.

**Grupo 6:** Darwin Alcarraz, José Almeida y Cayetano Córdova
**Materia:** Programación Orientada a Objetos – UIDE

## Archivos

| Archivo | Para qué sirve |
|---|---|
| `main.go` | Código del servicio |
| `go.mod` | Nombre del módulo y dependencias (`gorilla/mux`) |
| `go.sum` | Lo genera Go para verificar la dependencia descargada |
| `capturas/` | Pruebas del funcionamiento |

## Cómo ejecutarlo

```bash
go mod tidy
go run main.go
```

El servidor queda en `http://localhost:8080`.

## Endpoints

| Método | Ruta | Descripción |
|---|---|---|
| POST | `/tasks` | Crear una tarea |
| GET | `/tasks` | Obtener todas las tareas |
| GET | `/tasks/{id}` | Obtener una tarea por ID |
| PUT | `/tasks/{id}` | Actualizar una tarea |
| DELETE | `/tasks/{id}` | Eliminar una tarea |
| GET | `/tasks/search?title=texto` | Buscar tareas cuyo título contenga el texto |
| GET | `/tasks/filter?done=true` | Filtrar tareas por estado |

## Pruebas

Las pruebas se hicieron en PowerShell con `Invoke-RestMethod`, con el servidor corriendo en otra terminal.

### 1. Crear tareas (POST /tasks)

```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:8080/tasks -Body '{"title":"Estudiar Go","done":false}'
```

![Crear tarea 1](capturas/01-crear-tarea-1.png)

```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:8080/tasks -Body '{"title":"Hacer deber de redes","done":true}'
```

![Crear tarea 2](capturas/02-crear-tarea-2.png)

### 2. Obtener todas las tareas (GET /tasks)

```powershell
Invoke-RestMethod http://localhost:8080/tasks
```

![Listar tareas](capturas/03-listar-tareas.png)

### 3. Obtener una tarea por ID (GET /tasks/1)

```powershell
Invoke-RestMethod http://localhost:8080/tasks/1
```

![Obtener por ID](capturas/04-obtener-por-id.png)

### 4. Actualizar una tarea (PUT /tasks/1)

```powershell
Invoke-RestMethod -Method Put -Uri http://localhost:8080/tasks/1 -Body '{"title":"Estudiar Go a fondo","done":true}'
```

Se cambió el título y el estado pasó a `true`.

![Actualizar](capturas/05-actualizar.png)

### 5. Buscar por título (GET /tasks/search?title=go)

```powershell
Invoke-RestMethod "http://localhost:8080/tasks/search?title=go"
```

Solo aparece la tarea 1, porque es la única cuyo título contiene "go".

![Buscar por título](capturas/06-buscar-por-titulo.png)

### 6. Filtrar por estado (GET /tasks/filter?done=true)

```powershell
Invoke-RestMethod "http://localhost:8080/tasks/filter?done=true"
```

![Filtrar por estado](capturas/07-filtrar-por-estado.png)

### 7. Eliminar una tarea (DELETE /tasks/2)

```powershell
Invoke-RestMethod -Method Delete -Uri http://localhost:8080/tasks/2
```

![Eliminar](capturas/08-eliminar.png)

### 8. Comprobar la eliminación (GET /tasks)

```powershell
Invoke-RestMethod http://localhost:8080/tasks
```

Solo queda la tarea 1.

![Listar después de eliminar](capturas/09-listar-despues-de-eliminar.png)

### 9. Tarea inexistente (GET /tasks/2)

```powershell
Invoke-RestMethod http://localhost:8080/tasks/2
```

El servicio responde con error 404 y el mensaje `tarea no encontrada`.

![Error 404](capturas/10-error-404.png)
