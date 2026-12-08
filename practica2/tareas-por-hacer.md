# Tareas por hacer
- [ ] Servicios
  - [ ] Contrato: definido en un archivo evento.proto, compartido por todos los servicios.
  - [ ] Datos: Eventos cargados en memoria al iniciar, no se utilizara una base de datos.
  - [ ] Misma respuesta y validación en los 4 lenguajes, cada uno con un healthcheck de grpc.
  - [ ] Rust
  - [ ] go
  - [ ] Spring Boot
  - [ ] .NET

- [ ] Contenedores
  - [ ] Imagenes:
    - [ ] Go y Rust: Dockerfile multi-stage e imagen distroless.
    - [ ] Spring Boot: imagen en JVM.
    - [ ] .NET 8: dotnet publish como contenedor o Dockerfile multistage.
  - [ ] Seguridad: usuario sin privilegios y etiqueta de version.
  - [ ] Límites iguales: 1 vCPU y 512MB de memoria por contenedor, definido en docker-compose

- [ ] Prueba de carga:
  - [ ] Herramientas: ghz para gRPC y k6 con su módulo gRPC.
  - [ ] Escenarios: 
    - [ ] Carga constante: 100 solicitudes concurrentes durante 60 segundos. 
    - [ ] Venta flash: rampa de 0 a 500 usuarios virtuales en k6
  - [ ] Metodologia: 30 segundos de calentamiento antes de medir, 3 repeticiones por escenario y un servicio medido a la vez.

- Métricas
  - Latencia: p50, p95 y p99.
  - Throughput: solicitudes por segundo y tasa de errores.
  - Recursos: CPU y memoria en reposo y bajo carga, con cAdvisor o docker stats.
  - Arranque: tiempo hasta que el health check responde SERVING.
  - Imagen: tamaño final de cada imagen.

- Reporte comparativo
  - Resultados: tablas y gráficas por métrica, con la explicación de por qué difieren (garbage collector, JIT, runtime).
  -  Recomendación: qué lenguaje usaría el grupo para el servicio de Inventario de la ticketera y por qué.
