# Versioning Specification

## Purpose

Define los requisitos para el manejo de versiones del proyecto, incluyendo la relación entre la versión hardcodeada en código, la inyección via ldflags por GoReleaser, y la corrección del go.sum corrupto.

## Requirements

### Requirement: Fuente de Verdad de Versión

La versión del binario compilado via GoReleaser MUST provenir de ldflags (`-X main.version={{.Version}}`), que GoReleaser toma del git tag.

El código MUST mantener `i18n.Version` como fallback para builds de desarrollo (`go run ./cmd/dev` o `go build` sin ldflags).

El binario MUST mostrar la versión correcta al ejecutar `dev --version`.

#### Scenario: Build con GoReleaser inyecta versión del tag

- GIVEN un tag `v2.1.0` pusheado a git
- WHEN GoReleaser compila el binario
- THEN el binario reporta versión `v2.1.0` al ejecutar `dev --version`
- AND la versión proviene de ldflags, no del hardcoded

#### Scenario: Build local sin ldflags usa fallback

- GIVEN un desarrollador que compila con `go build -o dev ./cmd/dev`
- WHEN ejecuta `./dev --version`
- THEN el binario reporta la versión hardcodeada en `i18n.Version`

#### Scenario: go install usa fallback

- GIVEN un usuario que instala con `go install github.com/andresfrei/dev-launcher/cmd/dev@latest`
- WHEN ejecuta `dev --version`
- THEN muestra la versión fallback de `i18n.Version`

### Requirement: go.sum Limpio

El archivo `go.sum` MUST estar en estado válido (sin errores de parseo).

Ejecutar `go mod tidy` MUST resolver cualquier inconsistencia en go.sum.

Después de la corrección, `go mod verify` MUST pasar sin errores.

#### Scenario: go.sum corrupto se corrige

- GIVEN el go.sum actual con error en línea 21 ("wrong number of fields 4")
- WHEN se ejecuta `go mod tidy`
- THEN go.sum se regenera correctamente
- AND `go mod verify` pasa sin errores
- AND `go vet ./...` funciona correctamente

### Requirement: Versión en i18n.go

La constante `i18n.Version` SHOULD reflejar la próxima versión planificada del proyecto.

El valor MUST seguir el formato semver con prefijo `v` (ej: `v2.0.0`).

#### Scenario: Consistencia de versión hardcodeada

- GIVEN el archivo `internal/i18n/i18n.go`
- WHEN se inspecciona la constante `Version`
- THEN tiene formato `vX.Y.Z` (semver con prefijo v)
- AND coincide con la versión planificada para el próximo release
