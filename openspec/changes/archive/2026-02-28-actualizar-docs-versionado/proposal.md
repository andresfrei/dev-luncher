# Proposal: Actualizar Documentación y Versionado

## Intent

El proyecto Dev Launcher tiene toda la funcionalidad implementada (CLI completa, scripts de instalación multi-plataforma, GoReleaser configurado, paquete Chocolatey) pero el README no documenta los métodos de instalación individuales, no existe CI/CD para automatizar releases, y no hay un flujo de versionado claro. Este cambio prepara el proyecto para su primer release público.

## Scope

### In Scope
- **README.md**: Reescribir secciones de instalación documentando todos los métodos (brew, scoop, choco, deb/rpm, binary, go install)
- **GitHub Actions**: Crear workflow de CI (test on push/PR) y CD (release on tag con GoReleaser)
- **Versionado**: Limpiar el flujo de versión (ldflags + fallback) y documentar el proceso de release
- **CHANGELOG.md**: Crear changelog inicial documentando el estado actual

### Out of Scope
- Crear los repositorios `homebrew-tap` y `scoop-bucket` en GitHub (requisito externo)
- Publicar el paquete Chocolatey en la community gallery
- Agregar badges de CI al README (se hará después de que CI funcione)
- Documentación de API/paquetes internos (godoc)
- CONTRIBUTING.md (futuro)

## Approach

1. **README.md** — Reescribir la sección de instalación con subsecciones por método y OS, agregar sección de desarrollo con instrucciones de build/test/release
2. **GitHub Actions** — Crear `.github/workflows/ci.yml` (go test, go vet, golangci-lint) y `.github/workflows/release.yml` (GoReleaser on tag push)
3. **Versionado** — Mantener `i18n.Version` como fallback para builds dev, documentar que la versión real viene de ldflags via GoReleaser
4. **CHANGELOG.md** — Crear con formato Keep a Changelog, documentando v2.0.0 como release inicial

## Affected Areas

| Area | Impact | Description |
|------|--------|-------------|
| `README.md` | Modified | Reescritura de secciones de instalación y desarrollo |
| `.github/workflows/ci.yml` | New | Workflow de CI: test, vet, lint |
| `.github/workflows/release.yml` | New | Workflow de CD: GoReleaser on tag |
| `CHANGELOG.md` | New | Changelog inicial del proyecto |
| `internal/i18n/i18n.go` | Modified | Posible ajuste de version string |
| `.goreleaser.yaml` | Modified | Ajustes menores si necesarios |

## Risks

| Risk | Likelihood | Mitigation |
|------|------------|------------|
| Repos homebrew-tap/scoop-bucket no existen | Medium | Documentar como prerequisito, GoReleaser falla gracefully |
| go.sum corrupto (detectado en LSP) | High | Corregir con `go mod tidy` antes de CI |
| Chocolatey `__VERSION__` sin resolver en CI | Low | Documentar como paso manual hasta tener CI |

## Rollback Plan

- Todos los cambios son archivos nuevos o ediciones a docs/CI — no afectan código funcional
- `git revert` del commit es suficiente para rollback completo
- No hay cambios a lógica de negocio, solo infraestructura y documentación

## Dependencies

- Go 1.21+ instalado para CI
- GoReleaser instalado (o usar `goreleaser/goreleaser-action` en GitHub Actions)
- Repositorios `homebrew-tap` y `scoop-bucket` en GitHub (para que GoReleaser publique)

## Success Criteria

- [ ] README documenta los 7 métodos de instalación (brew, scoop, choco, deb, rpm, binary, go install)
- [ ] README tiene sección de desarrollo con build, test y release
- [ ] GitHub Actions CI corre tests en push/PR
- [ ] GitHub Actions Release corre GoReleaser en tag push
- [ ] CHANGELOG.md existe con la versión inicial documentada
- [ ] `go mod tidy` ejecutado y go.sum limpio
