# Documentation Specification

## Purpose

Define los requisitos para la documentación del proyecto en README.md, asegurando que todos los métodos de instalación, comandos, y flujos de desarrollo estén correctamente documentados para usuarios finales y contribuidores.

## Requirements

### Requirement: Sección de Instalación Completa

El README.md MUST documentar todos los métodos de instalación disponibles, organizados por sistema operativo y gestor de paquetes.

Los métodos documentados MUST incluir:
1. **Script automático** (curl/irm) — detección automática del mejor método
2. **Homebrew** (macOS/Linux)
3. **Scoop** (Windows)
4. **Chocolatey** (Windows)
5. **Paquetes deb/rpm** (Linux)
6. **Binario directo** (todas las plataformas)
7. **Go install** (todas las plataformas)

Cada método MUST incluir el comando exacto para instalar.

Cada método SHOULD incluir requisitos previos si los tiene (ej: "requiere Go 1.21+").

#### Scenario: Usuario busca cómo instalar en macOS

- GIVEN un usuario leyendo el README en GitHub
- WHEN navega a la sección de instalación
- THEN encuentra instrucciones para Homebrew con el comando `brew install andresfrei/tap/dev-launcher`
- AND encuentra la opción de script automático con curl
- AND encuentra la opción de descarga de binario directo

#### Scenario: Usuario busca cómo instalar en Windows

- GIVEN un usuario leyendo el README en GitHub
- WHEN navega a la sección de instalación
- THEN encuentra instrucciones para Scoop con el comando `scoop install dev-launcher`
- AND encuentra instrucciones para Chocolatey con `choco install dev-launcher`
- AND encuentra la opción de script automático con PowerShell (irm)
- AND encuentra la opción de descarga de binario directo (.zip)

#### Scenario: Usuario busca cómo instalar en Linux

- GIVEN un usuario leyendo el README en GitHub
- WHEN navega a la sección de instalación
- THEN encuentra instrucciones para Homebrew
- AND encuentra instrucciones para paquetes deb (Debian/Ubuntu)
- AND encuentra instrucciones para paquetes rpm (Fedora/RHEL)
- AND encuentra la opción de script automático con curl
- AND encuentra la opción de descarga de binario directo

#### Scenario: Usuario quiere instalar con Go

- GIVEN un usuario con Go 1.21+ instalado
- WHEN navega a la sección de instalación
- THEN encuentra el comando `go install github.com/andresfrei/dev-launcher/cmd/dev@latest`
- AND se indica que requiere Go 1.21+

### Requirement: Sección de Desarrollo

El README.md MUST incluir una sección de desarrollo que documente cómo compilar, testear, y crear releases del proyecto.

#### Scenario: Desarrollador quiere compilar desde fuente

- GIVEN un desarrollador que clonó el repositorio
- WHEN lee la sección de desarrollo
- THEN encuentra instrucciones de clone, build y run
- AND encuentra el comando para compilar con inyección de versión via ldflags

#### Scenario: Desarrollador quiere correr tests

- GIVEN un desarrollador trabajando en el proyecto
- WHEN lee la sección de desarrollo
- THEN encuentra el comando `go test ./...` para ejecutar tests
- AND encuentra el comando para ejecutar el linter

#### Scenario: Desarrollador quiere crear un release

- GIVEN un desarrollador con permisos de push al repositorio
- WHEN lee la sección de desarrollo
- THEN encuentra el flujo de release: crear tag → push → GitHub Actions ejecuta GoReleaser
- AND entiende que NO debe crear releases manualmente

### Requirement: Estructura del README

El README MUST mantener las secciones existentes que son correctas (What is, Commands, Features, Configuration, License, Author).

El README MUST reorganizar el contenido en un orden lógico: intro → instalación → quick start → comandos → features → configuración → desarrollo → licencia.

El README SHOULD mantener los badges existentes (License, Go, Release).

#### Scenario: Lector navega el README completo

- GIVEN un usuario visitando el repositorio por primera vez
- WHEN lee el README de arriba a abajo
- THEN encuentra primero qué es la herramienta
- AND luego cómo instalarla
- AND luego cómo usarla (quick start + comandos)
- AND luego las features avanzadas
- AND finalmente cómo contribuir/desarrollar

### Requirement: Idioma del README

El README MUST estar escrito en inglés (idioma estándar para proyectos open source en GitHub).

El README MAY incluir un link a documentación en español si se crea en el futuro.

#### Scenario: Consistencia de idioma

- GIVEN el README.md del proyecto
- WHEN se lee su contenido
- THEN todo el texto está en inglés
- AND los ejemplos de comandos no dependen del idioma
