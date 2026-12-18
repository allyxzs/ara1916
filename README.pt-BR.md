# ARA 1916 — Soup and Stock Builder

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Ossos, sobras e paciência — transforme restos num caldo de verdade.**

Monta um plano de caldo e sopa a partir de ossos, legumes, água e sobras: rendimento após redução, nível de extração para o seu tempo de fervura lenta, sal para temperar, porções, agenda de escumar e quando cada sobra entra na panela (aromáticos no fim, grãos por último).

Local e privado: roda só em `127.0.0.1:19160`, com zero dependências
(só biblioteca padrão), sem nuvem, sem telemetria.
A interface web é trilíngue (inglês padrão, português, espanhol) com
seletor visível e preferência salva.

## Demo

```
ARA 1916 — Soup and Stock Builder (demo, 2026-12-18)
bone stock — 2.1 L yield, 83% extraction, 7 servings
Cover and barely simmer            5.0 h at a lazy bubble     A rolling boil emulsifies fat and clouds the stock.
Skim                               3 times                    Foam and fat off the top, first hour especially.
Concentration                      43% solids                 Around 40% solids to water gives a rich, gelatinous stock.
onion skins and tops (120 g)       first hour                 Aromatics sweeten early; long boiling turns them bitter.
parsley stems (40 g)               last 20 min                Soft herbs and stems perfume at the end, not the start.
leftover rice (200 g)              last 10 min, in the soup   Cooked grains only need reheating; earlier they burst.
roast chicken scraps (300 g)       last 15 min, in the soup   Already-cooked meat just warms through; boiling dries it.
Strain and season                  17 g salt                  Salt at the end, after reduction, or it concentrates.
Cool fast                          ice bath, shallow tubs     Refrigerate within 2 hours; use in 3-4 days or freeze.
yield 2.1 L · extraction 83% · salt 17 g · 7 servings
```

![print](assets/print.png)

![gráfico](assets/grafico.svg)

## Como rodar

```sh
make demo        # deterministic offline demo
./bin/ara1916 stock exemplo/caldo.json
./bin/ara1916 grafico assets/grafico.svg
./bin/ara1916 serve   # http://127.0.0.1:19160
./bin/ara1916 --version
```

Campos de entrada: `bones_g, veg_g, water_l, simmer_h, salt_pct, leftovers[{name,g,kind: bone|veg|herb|grain|protein}]` (exemplo/caldo.json).

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1916","porta":19160}`
- `GET /api/demo` → demo result as JSON
- `POST /api/stock` with the example JSON → result as JSON

## Testes

```sh
make check   # testes (incl. paridade EN/PT/ES) + diff do gráfico + demo + exemplo
```

## Privacidade

Tudo fica na sua máquina. Sem chamadas de rede, sem contas, sem rastreio.

## Limites honestos

Limites honestos: rendimento e extração são estimativas de cozinha. Resfrie o caldo rápido (banho de gelo, potes rasos), refrigere em até 2 horas e use em 3–4 dias ou congele; nunca deixe panela fervendo sem supervisão à noite.

## Licença

MIT © 2026 allyxzs
