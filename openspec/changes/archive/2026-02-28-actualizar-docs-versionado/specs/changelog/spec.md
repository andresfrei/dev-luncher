# Changelog Specification

## Purpose

Define los requisitos para el archivo CHANGELOG.md del proyecto, que documenta cambios notables entre versiones.

## Requirements

### Requirement: Formato del Changelog

El proyecto MUST tener un archivo `CHANGELOG.md` en la raíz del repositorio.

El changelog MUST seguir el formato [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

El changelog MUST estar en inglés.

Las versiones MUST seguir [Semantic Versioning](https://semver.org/).

#### Scenario: Estructura del changelog

- GIVEN el archivo CHANGELOG.md
- WHEN se lee su contenido
- THEN tiene un título "Changelog" o "# Changelog"
- AND tiene un link a keepachangelog.com
- AND tiene un link a semver.org
- AND cada versión tiene fecha en formato ISO (YYYY-MM-DD)

#### Scenario: Categorías de cambios

- GIVEN una entrada de versión en el changelog
- WHEN se listan los cambios
- THEN están organizados en categorías: Added, Changed, Fixed, Removed (según aplique)
- AND cada cambio es un item de lista con descripción concisa

### Requirement: Contenido Inicial

El changelog MUST incluir una entrada para la versión inicial (`v2.0.0`) documentando las funcionalidades principales del proyecto.

La entrada MUST incluir al menos las categorías "Added" y "Fixed" reflejando el estado actual.

#### Scenario: Versión inicial documentada

- GIVEN el CHANGELOG.md recién creado
- WHEN se lee la entrada de v2.0.0
- THEN incluye las features principales en "Added" (CLI, project detection, wizard, backup, i18n, multi-platform install)
- AND incluye los 13 bug fixes en "Fixed" si son relevantes para usuarios

### Requirement: Sección Unreleased

El changelog SHOULD tener una sección `[Unreleased]` al inicio para acumular cambios que aún no se han lanzado.

#### Scenario: Desarrollador agrega un cambio

- GIVEN un desarrollador que implementa una nueva feature
- WHEN actualiza el CHANGELOG.md
- THEN agrega el cambio bajo la sección `[Unreleased]` → `Added`
- AND al momento del release, los items se mueven a la nueva versión
