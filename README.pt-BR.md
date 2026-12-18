<p align="center"><img src="assets/demo.gif" alt="ARA 2076 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2076 logo" width="120"></p>

# ARA 2076 — Virtual Worlds Economy Notebook

**Bens virtuais, trabalho e governança — quem ganha, quem decide, quanto a plataforma fica.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2076/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 2076 é um caderno para economias de mundos virtuais: informe bens virtuais (preço × vendas por vendedor), taxa da plataforma, trabalho pago (horas e pagamento) e recursos de governança, e ele calcula bruto/taxas/líquido, concentração de vendedores (maior fatia e HHI), pagamento efetivo por hora e uma pontuação de governança de 5 itens com recomendações concretas.

- Barracas de mercado virtual com toldos listrados (lima)
- Concentração (HHI), pagamento por hora e governança
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline

## Interface

![ARA 2076](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Go, só biblioteca padrão.

```bash
./bin/ara2076 demo
./bin/ara2076 notebook exemplo/mercado.json
./bin/ara2076 grafico assets/grafico.svg
./bin/ara2076 serve   # http://127.0.0.1:20760
make check
```

## Demo determinística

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

## Entrada de exemplo

[`exemplo/mercado.json`](exemplo/mercado.json) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara2076","porta":20760}` |
| GET | `/api/demo` | deterministic demo (JSON) |
| POST | `/api/notebook` | main computation (JSON in/out) |

## Testes

```bash
make check
```

UI trilíngue (EN padrão / PT / ES, preferência salva) e READMEs são cobertos por testes, incluindo conjuntos de chaves i18n iguais.

## Privacidade

Local-first: escuta só em `127.0.0.1`, sem rede externa, sem CDN, sem telemetria, só biblioteca padrão, zero dependências. Seus dados nunca saem da sua máquina.

## Limites honestos

Apenas caderno: unidades fictícias, não é aconselhamento financeiro, marketplace, carteira ou sistema de tokens, e a pontuação de governança não substitui ler os termos reais da plataforma. Nada aqui negocia ou guarda ativos.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
