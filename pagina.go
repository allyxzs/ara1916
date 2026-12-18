package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1916 — Soup and Stock Builder</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#fb923c33,transparent),radial-gradient(820px 520px at 112% 112%,#f43f5e2b,transparent),#070b14;color:#eef4fb}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#dbe7f3;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#fb923c,#f43f5e);color:#0a0e16}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px;line-height:1.08}.sub{color:#a9bccd;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:18px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);min-width:0;margin-top:20px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:18px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:30px;display:block;overflow-wrap:anywhere}.kpi span{color:#a9bccd;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.row{display:flex;flex-wrap:wrap;gap:10px;align-items:center;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #fb923c}
.row small{color:#a9bccd;flex-basis:100%}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#050a12;color:#eef4fb;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#fb923c,#f43f5e);color:#0a0e16;cursor:pointer;margin-top:12px}
.note{color:#93a7ba;font-size:14px;line-height:1.55;margin-top:14px}
.hero{padding-top:8px}.layers{display:grid;gap:8px;margin:14px 0}
.layer{height:34px;border-radius:12px;display:flex;align-items:center;padding:0 14px;font-weight:700;color:#0a0e16;min-width:120px;transition:width .8s;overflow:hidden;white-space:nowrap}
.bigpct{font-size:clamp(44px,7vw,72px);font-weight:800;line-height:1;color:#fb923c}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1916</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><h2 data-i18n="hero"></h2>
<div class="hero"><div><div class="bigpct" id="hero-pct">–</div><p class="note" id="hero-label"></p><div class="layers" id="layers"></div></div></div>
<h2 data-i18n="results"></h2><p class="note"><strong id="headline">–</strong></p><div id="rows"></div></section>
<div class="kpis"><div class="kpi"><span data-i18n="k1"></span><b id="k1">–</b></div><div class="kpi"><span data-i18n="k2"></span><b id="k2">–</b></div><div class="kpi"><span data-i18n="k3"></span><b id="k3">–</b></div><div class="kpi"><span data-i18n="k4"></span><b id="k4">–</b></div></div>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="run"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={"en":{"title":"Soup and Stock Builder","subtitle":"Stock, broth and soup from leftovers: yield, extraction, salt and timing — private and offline.","hero":"Stockpot layers","results":"Pot plan","try":"Build your pot","tryhint":"Paste JSON like the example (bones_g, veg_g, water_l, simmer_h, salt_pct, leftovers) and plan locally.","run":"Simmer plan","ok":"Pot plan updated.","err":"Invalid JSON or values.","limits":"Honest limits: kitchen estimates. Cool fast, refrigerate within 2 hours, use in 3–4 days or freeze.","k1":"Yield","k2":"Extraction","k3":"Salt","k4":"Servings"},"pt":{"title":"Construtor de Sopas e Caldos","subtitle":"Caldo, fundo e sopa das sobras: rendimento, extração, sal e tempos — privado e offline.","hero":"Camadas da panela","results":"Plano da panela","try":"Monte sua panela","tryhint":"Cole JSON como o exemplo (bones_g, veg_g, water_l, simmer_h, salt_pct, leftovers) e planeje localmente.","run":"Planejar fervura","ok":"Plano da panela atualizado.","err":"JSON ou valores inválidos.","limits":"Limites honestos: estimativas de cozinha. Resfrie rápido, refrigere em até 2 horas, use em 3–4 dias ou congele.","k1":"Rendimento","k2":"Extração","k3":"Sal","k4":"Porções"},"es":{"title":"Constructor de Sopas y Caldos","subtitle":"Caldo, fondo y sopa con sobras: rendimiento, extracción, sal y tiempos — privado y sin conexión.","hero":"Capas de la olla","results":"Plan de la olla","try":"Arma tu olla","tryhint":"Pega JSON como el ejemplo (bones_g, veg_g, water_l, simmer_h, salt_pct, leftovers) y planifica localmente.","run":"Planificar cocción","ok":"Plan de la olla actualizado.","err":"JSON o valores no válidos.","limits":"Límites honestos: estimaciones de cocina. Enfría rápido, refrigera en 2 horas, usa en 3–4 días o congela.","k1":"Rendimiento","k2":"Extracción","k3":"Sal","k4":"Porciones"}};
let lang=localStorage.getItem("ara1916-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function el(id){return document.getElementById(id);}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(function(e){e.textContent=I18N[lang][e.dataset.i18n]||"";});
 document.querySelectorAll("[data-lang]").forEach(function(b){b.classList.toggle("on",b.dataset.lang===lang);});
 if(data)render();}
function render(){var d=data;
 el("headline").textContent=d.headline;
 el("hero-pct").textContent=Math.round(d.hero_pct)+"%";
 el("hero-label").textContent=d.hero_label;
 for(var i=0;i<4;i++)el("k"+(i+1)).textContent=d.kpi_values[i];
 el("layers").innerHTML=d.rows.slice(0,4).map(function(r,i){var w=45+((d.hero_pct*(i+2))%50);return '<div class="layer" style="width:'+w+'%;background:linear-gradient(90deg,#fb923c,#f43f5e);opacity:'+(1-i*0.16)+'">'+r.label+'</div>';}).join("");
 el("rows").innerHTML=d.rows.map(function(r){return '<div class="row"><strong>'+r.label+'</strong><span>'+r.value+'</span>'+(r.note?'<small>'+r.note+'</small>':"")+'</div>';}).join("");}
document.querySelectorAll("[data-lang]").forEach(function(b){b.onclick=function(){lang=b.dataset.lang;localStorage.setItem("ara1916-lang",lang);apply();};});
el("run").onclick=async function(){try{var r=await fetch("/api/stock",{method:"POST",headers:{"Content-Type":"application/json"},body:el("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); el("msg").textContent=I18N[lang].ok;}
 catch(e){el("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(function(r){return r.json();}).then(function(d){data=d;apply();});
el("input").value=JSON.stringify({"bones_g": 900, "veg_g": 500, "water_l": 3.5, "simmer_h": 5, "salt_pct": 0.8, "leftovers": [{"name": "onion skins and tops", "g": 120, "kind": "veg"}, {"name": "parsley stems", "g": 40, "kind": "herb"}, {"name": "leftover rice", "g": 200, "kind": "grain"}, {"name": "roast chicken scraps", "g": 300, "kind": "protein"}]},null,2);
apply();
</script></body></html>
`
