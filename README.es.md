<p align="center"><img src="assets/demo.gif" alt="Demo de ARA 1396" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo de ARA 1396" width="120"></p>

# ARA 1396 — Guía de Memoria de Internet

**Historias y rutas guiadas por la memoria de internet — solo con metadatos locales, sin buscar nunca una URL.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1396/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1396 convierte los hitos que aportas (año, título, historia,
etiquetas y una nota de fuente local opcional) en una ruta guiada: filtra
por tema, ordena las paradas cronológicamente, las agrupa en capítulos
por década, encuentra vacíos temporales (silencios de 5+ años) y estima
el tiempo de lectura a 180 palabras por minuto. Las fuentes son solo
notas: el agente **nunca busca ninguna URL** y no tiene acceso a red externa.

- Ventana de terminal verde con línea de tiempo luminosa como componente héroe
- Píldoras de filtro por tema (web, network, communication, search, social, mobile)
- Capítulos por década, vacíos temporales y estimación de tiempo de lectura
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1396](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutarlo

Sin dependencias externas. Solo la biblioteca estándar de Go.

```bash
./bin/ara1396 demo
./bin/ara1396 demo --theme web --lang pt
./bin/ara1396 guide exemplo/marcos.json
./bin/ara1396 grafico assets/grafico.svg
./bin/ara1396 serve   # http://127.0.0.1:13960
./bin/ara1396 --version
make check
```

## Demo determinista

```text
$ ara1396 guide --theme all
ARA 1396 — Internet Memory Guide (demo data, 2026-12-17)
10 stops of 10 · 47 years of span (1969–2016) · 10 min of reading · theme: all

== Chapter 1960s ==
 1. [1969] First packet switches on (network) — Two distant machines exchange a short message over a packet-switched network, and the idea of a network of networks leaves the paper.
...
Temporal gaps (5+ years): 1971→1983 (12y) · 1983→1989 (6y) · 1993→1998 (5y) · 1998→2004 (6y) · 2007→2016 (9y)
```

## Ejemplo de entrada

Mira [`exemplo/marcos.json`](exemplo/marcos.json): datos ficticios y fijos
(fecha de referencia 2026-12-17, notas de fuente `.example`), totalmente sin conexión:

```json
{"theme": "web", "milestones": [
  {"year": 1991, "title": "The first page goes live",
   "story": "A plain-text page explains the web.",
   "tags": ["web"], "source": "archive.example/first-page"}]}
```

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1396","porta":13960}` |
| GET | `/api/demo` | ruta demo determinista (`?theme=web` opcional) |
| POST | `/api/guide` | arma una ruta desde `{"theme":"web","milestones":[...]}` |

## Pruebas

```bash
make test
make check   # vet + pruebas + diff del gráfico byte a byte + demo + ejemplo (sin /tmp)
```

Las pruebas cubren el núcleo de la ruta (filtro por tema, orden
cronológico, capítulos, vacíos, tiempo de lectura, validación) y la
superficie trilingüe (diccionarios EN/PT/ES con el mismo conjunto de
claves, selector de idioma y los tres README enlazándose entre sí).

## Privacidad

Se ejecuta solo en `127.0.0.1:13960`, sin conexión, sin telemetría, sin
CDN y sin nube. Nunca busca las fuentes que anotas. Tus datos nunca salen
de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con
la preferencia guardada en `localStorage`.

## Límites honestos

Es un narrador local sobre metadatos que aportas. Las historias de la
demo son resúmenes ilustrativos con fuentes ficticias `.example`, no un
archivo verificado: verifica los hechos en archivos reales antes de
citarlos. El tiempo de lectura es una estimación simple de 180 palabras
por minuto.

## Licencia

MIT © 2026 allyxzs. Mira [LICENSE](LICENSE).
