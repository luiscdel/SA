# Proyecto, Fase 1: Ticketera de Conciertos y Eventos

**Software Avanzado**  
**Proyecto Fase 1 - Vacaciones de Diciembre 2026**  
Universidad San Carlos de Guatemala  
Facultad de ingeniería.  
Ingeniería en ciencias y sistemas  
ECYS — Escuela de Ingeniería en Ciencias y Sistemas, Facultad de Ingeniería, Universidad de San Carlos de Guatemala

## Monolito Modular con Arquitectura Hexagonal, Eventos en Kafka e Idempotencia

**PONDERACIÓN: 3 pts (15 %)**

---

## Índice

- Descripción del problema — 3
- Alcance del sistema — 4
  1. Despliegue Completo en K3S — 4
  2. Stack de Observabilidad (Prometheus y Grafana) — 4
  3. Demostración de Doble Entorno Operativo: — 4
  4. Prueba de Absorción de colas bajo carga: — 4
- Requisitos y restricciones — 5
  - Arquitectura SOA: — 5
  - Evaluación en Nube: — 5
- Entregables Requeridos — 5
  1. Código Terraform: — 5
  2. Playbooks de Ansible — 5
  3. Documento Técnico Actualizado — 5
  4. Demostración en vivo: — 5
  5. Historial: — 5
- Herramientas permitidas — 6
- Cronograma — 7
- Consideraciones — 8
- Hoja de calificación — 9

---

## Descripción del problema

Una ticketera enfrenta problemas que no aparecen en una tienda en línea común: miles de compradores compiten por el mismo asiento en el momento en que abre una venta, los pagos fallan o se reintentan, y nunca se puede vender dos veces el mismo lugar. Durante el laboratorio, cada grupo construirá una ticketera que crece en tres fases hasta quedar en producción y usable desde un celular.

En esta primera fase, el grupo construirá la ticketera como un **monolito modular**: un solo despliegue con módulos de Catálogo, Inventario, Órdenes, Pagos y Notificaciones, separados con **arquitectura hexagonal o de cebolla**. Los módulos se comunican por contratos gRPC y por **eventos de dominio en Kafka con Avro** publicados con el patrón Outbox, con autenticación en Keycloak e **idempotencia en Redis**. Todo corre con Docker Compose. Una separación limpia en esta fase es lo que permitirá extraer servicios en la Fase 2 sin reescribir el sistema.

---

## Alcance del sistema

### 1. Módulos del dominio
- **Catálogo:** eventos, lugares, fechas y precios por zona.
- **Inventario:** asientos o cupos según la variante del grupo, con reserva temporal que expira a los 10 minutos.
- **Órdenes:** crea la orden y coordina la reserva, el pago y la emisión del boleto.
- **Pagos:** cobro simulado con fallas configurables.
- **Notificaciones:** emite el boleto con código QR y lo registra.

### 2. Arquitectura hexagonal
- **Capas:** cada módulo tiene dominio, casos de uso y adaptadores (gRPC, PostgreSQL, Kafka y Redis).
- **Dominio limpio:** el dominio no depende de frameworks ni de infraestructura.
- **Datos separados:** cada módulo tiene su propio esquema en PostgreSQL; los módulos no comparten tablas y solo se comunican por puertos o eventos.

### 3. Contratos y autenticación
- **API gRPC:** contratos Protobuf con `ListarEventos`, `ObtenerDisponibilidad`, `ReservarAsiento`, `CrearOrden` y `ConsultarOrden`.
- **Identidad:** Keycloak con OpenID Connect y autorización por rol (comprador, organizador y administrador), como en la Práctica 1.

### 4. Eventos de dominio
- **Eventos:** `ReservaCreada`, `OrdenCreada`, `PagoAprobado`, `PagoRechazado`, `BoletoEmitido` y `ReservaExpirada`, en Avro y registrados en Schema Registry.
- **Outbox:** el evento se guarda en la misma transacción que el cambio de estado, y un publicador lo envía a Kafka.
- **Idempotencia:** consumidores idempotentes con Redis, como en la Práctica 3.
- **Saga:** el flujo de compra es una Saga, orquestada o coreografiada según la variante, con compensación: si el pago se rechaza, se libera el asiento.

### 5. Concurrencia y cero sobreventa
- **Regla:** dos compradores nunca pueden obtener el mismo asiento.
- **Estrategia:** bloqueo optimista, `SELECT FOR UPDATE` o lock distribuido en Redis, elegida y justificada en un ADR.
- **Prueba:** un script lanza 200 solicitudes simultáneas por el mismo asiento y solo una debe tener éxito.

### 6. Runtime y observabilidad básica
- **Docker Compose:** levanta el monolito, PostgreSQL, Kafka en modo KRaft, Schema Registry, Redis y Keycloak.
- **Imágenes:** multi-stage, con healthchecks y `depends_on` con `condition: service_healthy`.
- **Logs:** estructurados en JSON, con un id de correlación que viaja en la metadata de gRPC y en los headers de Kafka.
- **Salud:** health check de gRPC del monolito.

### 7. Troubleshooting en vivo:
- Durante la calificación, el auxiliar detendrá Kafka con órdenes en curso, vaciará Redis, cambiará la configuración de Keycloak o lanzará una ráfaga de compras sobre el mismo asiento, y el grupo deberá explicar lo que ocurre y corregirlo en el momento.

---

## Requisitos y restricciones

- **Lenguaje:**  
  el monolito se escribe en uno de los lenguajes permitidos: .NET Aspire 8 (C#), Go, Rust o Spring Boot (Java).

- **Monolito modular:**  
  un solo despliegue; en esta fase no se aceptan microservicios.

- **Roles por capa:**  
  cada integrante es responsable de un bloque (Plataforma, Aplicación u Operación), y cualquiera responde por cualquier capa en la calificación.

- **Un solo comando:**  
  `docker compose up` levanta todo el sistema, con el realm de Keycloak y los tópicos ya creados.

- **Evaluación:**  
  se permite evaluar con Docker Compose en la computadora de uno de los integrantes.

- **Variante del grupo:**  
  cada grupo recibe por sorteo una variante de dominio y una técnica. El modelo de inventario y la Saga deben respetarlas.
  - **Dominio:** estadio con asientos numerados, festival por zonas con aforo, teatro con funciones múltiples, conferencia con talleres y lista de espera, o liga deportiva con abonos de temporada.
  - **Técnica:** Saga orquestada, Saga coreografiada o inventario con Event Sourcing y CQRS se aplican desde esta fase; las variantes de MLOps y de bitácoras se aplican en la Fase 3.

| | **Grupos impares** | **Grupos pares** |
|---|---|---|
| **Dominio** | *Estadio con asientos numerados* | *Festival por zonas con aforo* |
| **Técnica (Fase 1)** | *Saga orquestada* | *Saga coreografiada* |

---

## Entregables Requeridos

### 1. Código fuente:
- Monolito con estructura por módulos y capas, contratos `.proto` y esquemas `.avsc`.

### 2. Infraestructura local:
- Archivos `docker-compose.yml` y `Dockerfile`, export del realm de Keycloak y archivo `.env.example`.

### 3. Documento técnico:
- Diagramas de contexto y de componentes (modelo C4, niveles 1 y 2).
- Diagrama de la arquitectura hexagonal o de cebolla de un módulo.
- Diagrama de secuencia de la compra, con la Saga y su compensación.
- Catálogo de eventos: nombre, productor, consumidores y esquema.
- **ADR:** al menos 4 registros de decisión: estilo de arquitectura, estrategia contra la sobreventa, tipo de Saga y qué módulos se extraerán en la Fase 2 y por qué.

### 4. Pruebas:
- Prueba de concurrencia sobre el mismo asiento y prueba de eventos duplicados.
- Colección de Postman o scripts de grpcurl con el flujo completo de compra.

### 5. Historial:
- Historial de Git e integración (Pull Requests): evidencia en el repositorio del uso correcto de ramas y de los Pull Requests aprobados.
- Creación del tag con la versión `v1.0.0` en el repositorio.

---

## Herramientas permitidas

| Tipo | Categoría | Descripción |
|---|---|---|
| **Obligatorio** | Lenguajes | .NET Aspire 8 (C#), Go, Rust, Spring Boot (Java) |
| **Obligatorio** | Comunicación | gRPC |
| **Obligatorio** | Contratos | Protocol Buffers |
| **Obligatorio** | Eventos | Apache Kafka (modo KRaft), Avro y Schema Registry |
| **Obligatorio** | Idempotencia y locks | Redis |
| **Obligatorio** | Base de datos | PostgreSQL |
| **Obligatorio** | Identidad | Keycloak (OpenID Connect) |
| **Obligatorio** | Contenedores | Docker |
| **Obligatorio** | Entorno de desarrollo | Docker Compose |
| **Obligatorio** | Pruebas de concurrencia | k6 o ghz |
| **Obligatorio** | Control de versiones | GitHub |
| **Opcional** | Documentación, diseño y modelado | Structurizr (C4), Excalidraw, Draw.io, PlantUML, Mermaid |

---

## Cronograma

| Tipo | Fecha Inicio | Fecha Fin |
|---|---|---|
| **Asignación de la fase** | 08/12/2026 | 08/12/2026 |
| **Elaboración** | 08/12/2026 | 18/12/2026 |
| **Calificación** | 19/12/2026 | 21/12/2026 |

---

## Consideraciones

- **Fecha límite de entrega:** viernes 18 de diciembre a las 23:59
- **Nombre del repositorio:** `SA_PROYECTO_GRUPO#` (el mismo repositorio para las 3 fases)
- **Colaborador:** `vallit0`
- **Medio de entrega:** UEDI
- **Formato de entrega:** formato Markdown que incluya índice, introducción, desarrollo de todos los diagramas, ADR y conclusiones.
- La calificación es presencial el sábado 19.
- La nota se compone de 50 % por la infraestructura montada y 50 % por troubleshooting en vivo y preguntas verbales. La parte de infraestructura se reparte por capas: definición y desarrollo 60 %, runtime 20 % y observabilidad 20 %.
- En la Calificación 2 (12 al 14 de diciembre) hay una revisión de avance sin nota: el grupo muestra la estructura de módulos y los contratos gRPC.
- Si la prueba de concurrencia vende dos veces el mismo asiento, el rubro de cero sobreventa vale cero.
- Se deben cargar los archivos crudos de la documentación al repositorio; de lo contrario, el diagrama no será válido.
- Al terminar, el avance se copia en una carpeta llamada `fase1` dentro del repositorio.
- No se permite trabajar después de la fecha establecida.

---

## Hoja de calificación

| Componentes | Punteo | Criterios de Evaluación |
|---|---|---|
| Arquitectura hexagonal o de cebolla | 10 | Módulos separados por capas, dominio sin dependencias de infraestructura, esquemas de datos separados y ADR. |
| Contratos gRPC y autenticación | 5 | Contratos Protobuf completos, Keycloak con roles y validación del JWT. |
| Eventos con Kafka, Avro y Outbox | 10 | Eventos de dominio registrados, Outbox transaccional y Saga con compensación según la variante. |
| Idempotencia y cero sobreventa | 5 | Consumidores idempotentes con Redis; la prueba de 200 solicitudes vende el asiento una sola vez. |
| Runtime con Docker Compose | 10 | Imágenes multi-stage, healthchecks, dependencias ordenadas y todo el sistema con un solo comando. |
| Observabilidad básica | 10 | Logs estructurados con id de correlación a través de gRPC y Kafka, y health check del monolito. |
| Troubleshooting en vivo | 30 | Diagnóstico y corrección ante Kafka detenido, Redis vacío, cambios en Keycloak y ráfagas sobre el mismo asiento. |
| Preguntas verbales | 20 | Respuestas de cualquier integrante sobre cualquier capa del sistema. |
| **TOTAL** | **100pts** | |
