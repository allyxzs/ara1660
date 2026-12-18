<p align="center"><img src="assets/demo.gif" alt="ARA 1660 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1660 logo" width="120"></p>

# ARA 1660 — Laboratorio de Fisiología del Ejercicio

**Cinco bandas de pulso, un objetivo honesto.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1660/actions/workflows/ci.yml/badge.svg)

## Qué hace

Estima la FC máxima (Tanaka), un objetivo Karvonen al esfuerzo elegido y una intuición de VO2max por la razón máxima/reposo.

- **FC máxima estimada (lpm)**
- **FC objetivo, Karvonen (lpm)**
- **Intuición de VO2max (ml/kg/min)**
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interfaz

![ARA 1660](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Solo biblioteca estándar, cero dependencias. (Go)

```bash
./bin/ara1660 demo
./bin/ara1660 analyze exemplo/input.json
./bin/ara1660 grafico assets/grafico.svg
./bin/ara1660 serve   # http://127.0.0.1:16600
make check
```

## Demo determinista (datos ficticios, 2026-12-18)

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

## Entrada de ejemplo

Mira [`exemplo/input.json`](exemplo/input.json) — datos ficticios y fijos, totalmente sin conexión.

| Field | Meaning | Demo value |
|---|---|---|
| `age_years` | Edad (años) | 35 |
| `resting_hr_bpm` | FC en reposo (lpm) | 58 |
| `effort_percent` | Esfuerzo (% de la reserva cardíaca) | 70 |

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1660","porta":16600}` — verificación de salud |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/analyze` | analiza tu entrada JSON |

## Cómo funciona

FC max = 208 - 0,7 x edad; objetivo = reposo + (max - reposo) x esfuerzo; VO2max aprox. 15,3 x max/reposo.

## Pruebas

```bash
make check
```

Fórmulas del núcleo, diccionarios trilingües de la página (mismas claves EN/PT/ES), los tres README y sus enlaces, gráfico determinista, endpoints health/demo/analyze.

## Privacidad

Funciona solo en `127.0.0.1`, no envía nada a ningún sitio, sin telemetría, sin cuentas. Tus números nunca salen de esta máquina.

## Límites honestos

> Estimaciones educativas, no es consejo médico ni de entrenamiento; los esfuerzos máximos merecen evaluación profesional.

## Licencia

MIT — mira [LICENSE](LICENSE).
