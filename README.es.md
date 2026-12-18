# ARA 1916 — Soup and Stock Builder

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Huesos, sobras y paciencia: convierte restos en un caldo de verdad.**

Arma un plan de caldo y sopa con huesos, verduras, agua y sobras: rendimiento tras la reducción, nivel de extracción según tu tiempo de cocción lenta, sal para sazonar, porciones, horario de espumar y cuándo entra cada sobra en la olla (aromáticos al final, granos al último).

Local y privado: corre solo en `127.0.0.1:19160`, con cero dependencias
(solo biblioteca estándar), sin nube, sin telemetría.
La interfaz web es trilingüe (inglés por defecto, portugués, español) con
selector visible y preferencia guardada.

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

## Cómo ejecutar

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

## Pruebas

```sh
make check   # pruebas (incl. paridad EN/PT/ES) + diff del gráfico + demo + ejemplo
```

## Privacidad

Todo queda en tu máquina. Sin llamadas de red, sin cuentas, sin rastreo.

## Límites honestos

Límites honestos: rendimiento y extracción son estimaciones de cocina. Enfría el caldo rápido (baño de hielo, recipientes bajos), refrigera en 2 horas y úsalo en 3–4 días o congélalo; nunca dejes una olla hirviendo sin supervisión de noche.

## Licencia

MIT © 2026 allyxzs
