# Demographic Summary API (Go)

Este proyecto lo hice como prueba tecnica en Go.

La API expone este endpoint:

GET /demographic-summary?results=1000

Toma usuarios desde Random User y devuelve un resumen con:

- total de usuarios
- cantidad de hombres y mujeres
- promedio de edad
- top 3 paises con mas usuarios

## Requisitos

- Go instalado

## Como correr el proyecto

1. Entrar a la carpeta del proyecto.
2. Ejecutar:

```bash
go run .
```

3. El servidor queda en:

http://localhost:8000

## Como probar

Ejemplo valido:

```bash
curl -s "http://localhost:8000/demographic-summary?results=1000"
```

Ejemplo de respuesta:

```json
{
	"total_users": 1000,
	"gender_distribution": {
		"male": 494,
		"female": 506
	},
	"average_age": 52,
	"top_countries": [
		{ "country": "India", "count": 55 },
		{ "country": "Netherlands", "count": 55 },
		{ "country": "Turkey", "count": 54 }
	]
}
```

## Validaciones

- El parametro `results` debe ser numerico.
- Minimo: 1000
- Maximo: 15000

Si no cumple, responde con error 400.
