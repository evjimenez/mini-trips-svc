Nota: Para correr el proyecto se tiene que ir a la carpeta donde esta el archivo main y ejecutar el siguiente comando
```
go run main.go
```

Endpoint de crear viaje

```
curl --location 'http://localhost:8000/api/v1/trips' \
--header 'Content-Type: application/json' \
--data '{
    "tittle": "Viaje a Europa",
    "country": "Italia",
    "startDate": "19-10-2025",
    "endDate": "25-10-2025",
    "price": 852.60,
    "status": "PLANNED"
}'
```