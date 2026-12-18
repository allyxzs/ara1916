# ARA 1916 — Soup and Stock Builder

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Bones, scraps and patience — turn leftovers into a proper stock.**

Builds a stock and soup plan from bones, vegetables, water and leftovers: yield after reduction, extraction level for your simmer time, salt to season, servings, a skimming schedule and when each leftover should enter the pot (aromatics late, grains last).

Local-first and private: it runs only on `127.0.0.1:19160`, with zero
dependencies (standard library only), no cloud, no telemetry.
The web interface is trilingual (English by default, Português, Español)
with a visible selector and a saved preference.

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

![chart](assets/grafico.svg)

## Run

```sh
make demo        # deterministic offline demo
./bin/ara1916 stock exemplo/caldo.json
./bin/ara1916 grafico assets/grafico.svg
./bin/ara1916 serve   # http://127.0.0.1:19160
./bin/ara1916 --version
```

Input fields: `bones_g, veg_g, water_l, simmer_h, salt_pct, leftovers[{name,g,kind: bone|veg|herb|grain|protein}]` (exemplo/caldo.json).

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1916","porta":19160}`
- `GET /api/demo` → demo result as JSON
- `POST /api/stock` with the example JSON → result as JSON

## Tests

```sh
make check   # tests (incl. EN/PT/ES parity) + chart byte-diff + demo + example
```

## Privacy

Everything stays on your machine. No network calls, no accounts, no tracking.

## Honest limits

Honest limits: yield and extraction are kitchen estimates. Cool stock fast (ice bath, shallow containers), refrigerate within 2 hours and use within 3–4 days or freeze; never leave a pot simmering unattended overnight.

## License

MIT © 2026 allyxzs
