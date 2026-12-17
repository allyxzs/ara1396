<p align="center"><img src="assets/demo.gif" alt="Demo do ARA 1396" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 1396" width="120"></p>

# ARA 1396 — Guia de Memória da Internet

**Histórias e roteiros guiados pela memória da internet — só com metadados locais, sem nunca buscar uma URL.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1396/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1396 transforma marcos que você fornece (ano, título, história, tags
e uma nota de fonte local opcional) em um roteiro guiado: filtra por tema,
ordena as paradas cronologicamente, agrupa em capítulos por década,
encontra lacunas temporais (silêncios de 5+ anos) e estima o tempo de
leitura a 180 palavras por minuto. Fontes são só notas — o agente
**nunca busca nenhuma URL** e não tem acesso a rede externa.

- Janela de terminal verde com linha do tempo luminosa como componente-herói
- Pílulas de filtro por tema (web, network, communication, search, social, mobile)
- Capítulos por década, lacunas temporais e estimativa de tempo de leitura
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo offline determinística, gráfico SVG do próprio código

## Interface

![ARA 1396](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão do Go.

```bash
./bin/ara1396 demo
./bin/ara1396 demo --theme web --lang pt
./bin/ara1396 guide exemplo/marcos.json
./bin/ara1396 grafico assets/grafico.svg
./bin/ara1396 serve   # http://127.0.0.1:13960
./bin/ara1396 --version
make check
```

## Demo determinística

```text
$ ara1396 guide --theme all
ARA 1396 — Internet Memory Guide (demo data, 2026-12-17)
10 stops of 10 · 47 years of span (1969–2016) · 10 min of reading · theme: all

== Chapter 1960s ==
 1. [1969] First packet switches on (network) — Two distant machines exchange a short message over a packet-switched network, and the idea of a network of networks leaves the paper.
...
Temporal gaps (5+ years): 1971→1983 (12y) · 1983→1989 (6y) · 1993→1998 (5y) · 1998→2004 (6y) · 2007→2016 (9y)
```

## Exemplo de entrada

Veja [`exemplo/marcos.json`](exemplo/marcos.json) — dados fictícios e fixos
(data de referência 2026-12-17, notas de fonte `.example`), totalmente offline:

```json
{"theme": "web", "milestones": [
  {"year": 1991, "title": "The first page goes live",
   "story": "A plain-text page explains the web.",
   "tags": ["web"], "source": "archive.example/first-page"}]}
```

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1396","porta":13960}` |
| GET | `/api/demo` | roteiro demo determinístico (`?theme=web` opcional) |
| POST | `/api/guide` | monta roteiro de `{"theme":"web","milestones":[...]}` |

## Testes

```bash
make test
make check   # vet + testes + diff do gráfico byte a byte + demo + exemplo (sem /tmp)
```

Os testes cobrem o núcleo do roteiro (filtro por tema, ordem cronológica,
capítulos, lacunas, tempo de leitura, validação) e a superfície trilíngue
(dicionários EN/PT/ES com o mesmo conjunto de chaves, seletor de idioma e
os três READMEs se linkando).

## Privacidade

Roda só em `127.0.0.1:13960`, offline, sem telemetria, sem CDN e sem
nuvem. Nunca busca as fontes que você anota. Seus dados nunca saem da sua
máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência
salva em `localStorage`.

## Limites honestos

É um contador de histórias local sobre metadados que você fornece. As
histórias da demo são resumos ilustrativos com fontes fictícias
`.example`, não um arquivo verificado: confira os fatos em arquivos reais
antes de citá-los. O tempo de leitura é uma estimativa simples de
180 palavras por minuto.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
