# Tasks: Actualizar Documentación y Versionado

## Phase 1: Infrastructure (Cleanup)

- [x] 1.1 Fix go.sum: ejecutar `rm go.sum && go mod tidy` para regenerar go.sum limpio
- [x] 1.2 Verificar que `go vet ./...` y `go test ./...` pasan después del fix

## Phase 2: CI/CD Workflows

- [x] 2.1 Crear `.github/workflows/ci.yml` — CI workflow: Go 1.24, ubuntu-latest, steps: checkout, setup-go, go mod tidy (verify clean), go vet, go test -race, go build
- [x] 2.2 Crear `.github/workflows/release.yml` — Release workflow: trigger on tags `v*`, goreleaser/goreleaser-action, permissions contents:write

## Phase 3: Documentation

- [x] 3.1 Reescribir `README.md` — Sección de instalación completa con 7 métodos (script automático, brew, scoop, choco, deb/rpm, binary, go install), organizado por OS
- [x] 3.2 Reescribir `README.md` — Sección de desarrollo con build (con ldflags), test, lint, y flujo de release
- [x] 3.3 Crear `CHANGELOG.md` — Formato Keep a Changelog, versión inicial v2.0.0 con Added y Fixed

## Phase 4: Verification

- [x] 4.1 Ejecutar `go build ./...` para verificar compilación
- [x] 4.2 Ejecutar `go vet ./...` para verificar análisis estático
- [x] 4.3 Ejecutar `go test -race ./...` para verificar tests (35 tests, 3 packages)
- [x] 4.4 Validar sintaxis YAML de los workflows de GitHub Actions
