# ADR-0024: Versionado del código generado (`gen/`)

- **Estado:** Aceptado
- **Fecha:** 2026-12-11
- **Decidido por:** Carril A

## Contexto

`buf generate` produce `gen/go/` a partir de `proto/`. El `Dockerfile` compila
desde ese código. Si `gen/` no está versionado, cada build necesita `buf` y los
plugins instalados.

## Decisión

Versionar `gen/go/` en el repositorio. `make proto` lo regenera y el equipo se
compromete a regenerarlo cuando cambie un `.proto`.

## Alternativas consideradas

- **Generar en el build de Docker:** requiere `buf` y plugins dentro de la
  imagen de compilación y alarga/fragiliza el build.
- **Generar en CI y publicar como artefacto:** añade un paso extra que esta fase
  no necesita.

## Consecuencias

- La imagen se construye sin necesitar `buf`.
- Hay que recordar regenerar y revisar el diff de `gen/go/` al cambiar un
  contrato (el CI/lint de contratos ayuda).

## Cómo verificarlo

`git status` muestra `gen/go/` versionado y `docker compose build` del monolito
no invoca `buf`.
