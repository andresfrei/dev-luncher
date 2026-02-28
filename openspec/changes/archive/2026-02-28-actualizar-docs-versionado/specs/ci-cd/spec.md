# CI/CD Specification

## Purpose

Define los requisitos para los workflows de GitHub Actions que automatizan testing (CI) y releases (CD) del proyecto.

## Requirements

### Requirement: Workflow de Integración Continua

El proyecto MUST tener un workflow de GitHub Actions (`.github/workflows/ci.yml`) que ejecute validaciones automáticas en cada push y pull request.

El workflow MUST ejecutar:
1. `go mod tidy` y verificar que no haya cambios (módulos limpio)
2. `go vet ./...` (análisis estático)
3. `go test ./...` (tests unitarios)

El workflow SHOULD ejecutar golangci-lint para análisis de calidad.

El workflow MUST ejecutar en Go 1.21+ sobre ubuntu-latest como mínimo.

El workflow MAY ejecutar en múltiples versiones de Go para validar compatibilidad.

#### Scenario: Push a cualquier branch ejecuta CI

- GIVEN un desarrollador que hace push a una branch
- WHEN el push llega a GitHub
- THEN el workflow de CI se dispara automáticamente
- AND ejecuta go vet, go test
- AND reporta el resultado como check en el commit

#### Scenario: Pull request ejecuta CI

- GIVEN un desarrollador que abre un PR contra main
- WHEN el PR se crea o actualiza
- THEN el workflow de CI se ejecuta
- AND el resultado aparece como check requerido en el PR

#### Scenario: CI falla por test roto

- GIVEN un push que introduce un test fallido
- WHEN el workflow de CI ejecuta `go test ./...`
- THEN el workflow falla con exit code != 0
- AND el commit muestra un check rojo en GitHub

#### Scenario: CI falla por go.sum desactualizado

- GIVEN un push donde go.sum no está en sync con go.mod
- WHEN el workflow ejecuta `go mod tidy` y compara
- THEN el workflow falla indicando que go.sum necesita actualización

### Requirement: Workflow de Release

El proyecto MUST tener un workflow de GitHub Actions (`.github/workflows/release.yml`) que ejecute GoReleaser cuando se pushea un tag de versión.

El workflow MUST dispararse solo con tags que coincidan con el patrón `v*` (ej: `v2.0.0`, `v2.1.0-beta.1`).

El workflow MUST usar `goreleaser/goreleaser-action` para ejecutar GoReleaser.

El workflow MUST tener permisos `contents: write` para crear el GitHub Release.

El workflow SHOULD generar artefactos para todas las plataformas configuradas en `.goreleaser.yaml`.

#### Scenario: Push de tag v2.0.0 crea release

- GIVEN un mantenedor que pushea el tag `v2.0.0`
- WHEN el tag llega a GitHub
- THEN el workflow de release se dispara
- AND GoReleaser compila binarios para linux/darwin/windows (amd64/arm64)
- AND crea un GitHub Release con los artefactos adjuntos
- AND genera el changelog automático desde los commits

#### Scenario: Push de tag no-semver no dispara release

- GIVEN un desarrollador que pushea un tag `test-123`
- WHEN el tag llega a GitHub
- THEN el workflow de release NO se dispara

#### Scenario: Push a branch no dispara release

- GIVEN un desarrollador que hace push a la branch `main`
- WHEN el push llega a GitHub (sin tag)
- THEN el workflow de release NO se dispara

### Requirement: Secretos y Permisos

El workflow de release MUST usar `GITHUB_TOKEN` (automático) para crear releases.

El workflow de release MUST NOT requerir secretos personalizados para funcionar con las features básicas (binarios + GitHub Release).

Los workflows de Homebrew tap y Scoop bucket MAY requerir un token personalizado (`HOMEBREW_TAP_TOKEN`) si los repositorios target son privados o requieren permisos adicionales.

#### Scenario: Release funciona sin configuración extra de secretos

- GIVEN un repositorio recién configurado con los workflows
- WHEN se pushea un tag `v*`
- THEN el release se ejecuta usando solo GITHUB_TOKEN
- AND crea el GitHub Release con binarios correctamente
