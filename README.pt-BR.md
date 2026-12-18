<p align="center"><img src="assets/demo.gif" alt="ARA 1660 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1660 logo" width="120"></p>

# ARA 1660 — Laboratório de Fisiologia do Exercício

**Cinco faixas de pulso, um alvo honesto.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1660/actions/workflows/ci.yml/badge.svg)

## O que faz

Estima a FC máxima (Tanaka), um alvo de Karvonen no esforço escolhido e uma intuição de VO2max pela razão máxima/repouso.

- **FC máxima estimada (bpm)**
- **FC alvo, Karvonen (bpm)**
- **Intuição de VO2max (ml/kg/min)**
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interface

![ARA 1660](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Só biblioteca padrão, zero dependências. (Go)

```bash
./bin/ara1660 demo
./bin/ara1660 analyze exemplo/input.json
./bin/ara1660 grafico assets/grafico.svg
./bin/ara1660 serve   # http://127.0.0.1:16600
make check
```

## Demo determinística (dados fictícios, 2026-12-18)

```json
{
  "agente": "ara1660",
  "input": {
    "age_years": 35,
    "resting_hr_bpm": 58,
    "effort_percent": 70
  },
  "metrics": [
    183.5,
    145.85,
    48.406
  ],
  "score": 100.0,
  "verdict": "high"
}
```

## Entrada de exemplo

Veja [`exemplo/input.json`](exemplo/input.json) — dados fictícios e fixos, totalmente offline.

| Field | Meaning | Demo value |
|---|---|---|
| `age_years` | Idade (anos) | 35 |
| `resting_hr_bpm` | FC de repouso (bpm) | 58 |
| `effort_percent` | Esforço (% da reserva cardíaca) | 70 |

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1660","porta":16600}` — verificação de saúde |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/analyze` | analisa sua entrada JSON |

## Como funciona

FC max = 208 - 0,7 x idade; alvo = repouso + (max - repouso) x esforço; VO2max aprox. 15,3 x max/repouso.

## Testes

```bash
make check
```

Fórmulas do núcleo, dicionários trilíngues da página (mesmas chaves EN/PT/ES), os três READMEs e seus links, gráfico determinístico, endpoints health/demo/analyze.

## Privacidade

Roda só em `127.0.0.1`, não envia nada para lugar nenhum, sem telemetria, sem contas. Seus números nunca saem desta máquina.

## Limites honestos

> Estimativas educativas, não é orientação médica nem de treino; esforços máximos merecem avaliação profissional.

## Licença

MIT — veja [LICENSE](LICENSE).
