## Exploration: Actualizar Documentacion y Versionado

### Current State

**README.md** (186 lineas):
- Documenta instalacion basica (curl/irm/go install) pero NO los metodos individuales (brew, deb, rpm, scoop, choco, binary)
- Tabla de comandos correcta pero sin detalles de flags
- No menciona GoReleaser ni el proceso de release
- No hay seccion de Contributing ni CI/CD
- Version hardcodeada en `internal/i18n/i18n.go` como `const Version = "v2.0.0"`

**Versionado**:
- `i18n.Version` = "v2.0.0" (hardcoded en codigo)
- `cmd/dev/main.go` usa ldflags: `-X main.version={{.Version}}` (GoReleaser lo inyecta)
- Fallback: si ldflags no inyecta, usa `i18n.Version`
- No hay git tags creados aun
- Solo 1 commit en historial: `bcb844d feat: Implement project detection...`

**GoReleaser** (.goreleaser.yaml):
- Configurado correctamente para linux/darwin/windows (amd64/arm64)
- Genera archives tar.gz/zip, deb/rpm/apk
- Homebrew tap en `andresfrei/homebrew-tap`
- Scoop bucket en `andresfrei/scoop-bucket`
- Changelog filtrado por conventional commits
- NO hay GitHub Actions workflow para automatizar releases

**Scripts de instalacion**:
- `scripts/install.sh` — multi-metodo (brew, deb, rpm, binary, go) con auto-deteccion
- `scripts/install.ps1` — multi-metodo (scoop, choco, go, binary) con auto-deteccion
- `scripts/choco/` — paquete Chocolatey completo (nuspec + install/uninstall scripts)

### Affected Areas
- `README.md` — Necesita reescritura significativa de secciones de instalacion y desarrollo
- `internal/i18n/i18n.go` — Version hardcodeada que debe sincronizarse con git tags
- `cmd/dev/main.go` — Logica de fallback de version
- `.goreleaser.yaml` — Ya configurado, podria necesitar ajustes menores
- `.github/workflows/` — No existe, necesita crearse para CI/CD
- `CHANGELOG.md` — No existe
- `CONTRIBUTING.md` — No existe (opcional)

### Approaches

1. **Enfoque incremental: docs primero, CI despues**
   - Actualizar README con toda la info de instalacion
   - Crear CHANGELOG.md
   - Crear GitHub Actions workflow basico (test + release)
   - Pros: Menor riesgo, avance visible rapido
   - Cons: CI llega al final
   - Effort: Medium

2. **Enfoque CI-first: pipeline primero**
   - Crear GitHub Actions (test on PR, release on tag)
   - Luego actualizar docs reflejando el flujo real
   - Pros: El flujo de release es real antes de documentarlo
   - Cons: README sigue desactualizado mientras se arma CI
   - Effort: Medium

3. **Todo junto: docs + CI + version cleanup**
   - Actualizar README, crear CI, limpiar versionado, CHANGELOG
   - Pros: Cambio completo y coherente
   - Cons: Mas grande, mas riesgo
   - Effort: Medium-High

### Recommendation

**Enfoque 3 (todo junto)** pero con tareas bien segmentadas. El proyecto esta en estado pre-release (sin tags, sin CI) asi que tiene sentido hacer el setup completo de una vez. Las tareas son independientes entre si y se pueden hacer en orden logico.

### Risks
- Los repos `homebrew-tap` y `scoop-bucket` necesitan existir en GitHub para que GoReleaser funcione
- El paquete Chocolatey tiene version placeholder `__VERSION__` que necesita CI
- Sin CI configurado, el workflow de release es manual

### Ready for Proposal
Si — hay suficiente informacion para crear una propuesta concreta.
