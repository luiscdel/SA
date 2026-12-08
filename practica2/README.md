# Práctica 2 - Ticketera y Benchmarking
### Latencia y Consumo de Contenedores en .NET Aspire 8, Go, Rust y Spring Boot

## Alcance
Realizar y evaluar el funcionamiento de la misma API escrita en cuatro lenguajes diferentes para comparar su rendimiento. Para este fin se configurara un contrato de gRPC unico entre las cuatro aplicaciones.

## Instrucciones de uso.

se utlizara archivos proto en version proto3

como probar
te ubicas en la carpeta proto y ejecutas esto en consola
 
```bash
grpcurl -plaintext -proto evento.proto -d '{"id": "1"}' localhost:50051 ticketera.ObtenerEvento/GetEvento

grpcurl -plaintext -proto evento.proto -d '{"page": "1"}' localhost:50051 ticketera.ListarEventos/ListEvento
```

instala ghz para pruebas

