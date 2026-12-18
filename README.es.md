<p align="center"><img src="assets/demo.gif" alt="ARA 2076 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2076 logo" width="120"></p>

# ARA 2076 — Virtual Worlds Economy Notebook

**Bienes virtuales, trabajo y gobernanza — quién gana, quién decide, cuánto se queda la plataforma.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2076/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 2076 es un cuaderno para economías de mundos virtuales: ingresa bienes virtuales (precio × ventas por vendedor), comisión de la plataforma, trabajo pagado (horas y pago) y rasgos de gobernanza, y calcula bruto/comisiones/neto, concentración de vendedores (mayor cuota y HHI), pago efectivo por hora y una puntuación de gobernanza de 5 ítems con recomendaciones concretas.

- Puestos de mercado virtual con toldos a rayas (lima)
- Concentración (HHI), pago por hora y gobernanza
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista offline

## Interfaz

![ARA 2076](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Go, solo biblioteca estándar.

```bash
./bin/ara2076 demo
./bin/ara2076 notebook exemplo/mercado.json
./bin/ara2076 grafico assets/grafico.svg
./bin/ara2076 serve   # http://127.0.0.1:20760
make check
```

## Demo determinista

```text
ARA 2076 — Virtual Worlds Economy Notebook (demo, 2026-12-18)
- Starter kit    Studio Verde  price     15 sales   5000 gross     75000 share 33.7%
- Dragon skin    Mira          price    120 sales    340 gross     40800 share 18.4%
- Castle plot    Guild Atlas   price    900 sales     45 gross     40500 share 18.2%
- Rare mount     Kaito         price    450 sales     80 gross     36000 share 16.2%
- Emote pack     Mira          price     25 sales   1200 gross     30000 share 13.5%
  work World builder     30h pay    600 hourly 20.0
  work Event host        12h pay    300 hourly 25.0
  work Moderator         20h pay    260 hourly 13.0
  work Asset artist      25h pay    875 hourly 35.0
gross 222300 · fees 26676 (12%) · net 195624 · top seller Studio Verde 33.7% · HHI 2747 · governance 3/5
  ! add_appeal: 
  ! add_term_limits:
```

## Entrada de ejemplo

[`exemplo/mercado.json`](exemplo/mercado.json) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara2076","porta":20760}` |
| GET | `/api/demo` | deterministic demo (JSON) |
| POST | `/api/notebook` | main computation (JSON in/out) |

## Pruebas

```bash
make check
```

La UI trilingüe (EN por defecto / PT / ES, preferencia guardada) y los READMEs están cubiertos por pruebas, incluidos conjuntos de claves i18n iguales.

## Privacidad

Local-first: escucha solo en `127.0.0.1`, sin red externa, sin CDN, sin telemetría, solo biblioteca estándar, cero dependencias. Tus datos nunca salen de tu máquina.

## Límites honestos

Solo cuaderno: unidades ficticias, no es asesoría financiera, marketplace, billetera ni sistema de tokens, y la puntuación de gobernanza no sustituye leer los términos reales de la plataforma. Nada aquí negocia ni custodia activos.

## Licencia

MIT — ver [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
