// Trilingual narrated-album page (EN default, PT, ES).
package main

import "encoding/json"

var i18n = map[string]map[string]string{
	"en": {"title": "Personal Archive Guide", "subtitle": "A narrated album: turn archive items into a story route with decade chapters, highlights and telling prompts — private and offline.", "album": "Narrated album — route", "chapters": "Chapters and prompts", "try": "Guide your archive", "tryhint": "Paste JSON like the example ({items:[...]}) and build the route locally.", "run": "Build route", "limits": "Honest limits: a local storytelling organizer over summaries you write — it does not read your files or invent facts. Check dates and names with relatives before sharing sensitive stories.", "stops": "stops", "span": "years of span", "minutes": "minutes to tell", "highlight": "highlight", "gap": "gap", "years": "years", "opening": "Opening — where does this story begin?", "turning": "Turning point — what changed here?", "echo": "Echo — what from before returns?", "closing": "Closing — what do we carry forward?", "ok": "Route updated.", "err": "Invalid JSON or archive data."},
	"pt": {"title": "Guia de Arquivos Pessoais", "subtitle": "Um álbum narrado: transforme itens do arquivo em roteiro de histórias com capítulos por década, destaques e perguntas para contar — privado e offline.", "album": "Álbum narrado — roteiro", "chapters": "Capítulos e perguntas", "try": "Guie seu arquivo", "tryhint": "Cole JSON como o exemplo ({items:[...]}) e monte o roteiro localmente.", "run": "Montar roteiro", "limits": "Limites honestos: organizador local de narrativa sobre resumos que você escreve — não lê seus arquivos nem inventa fatos. Confira datas e nomes com parentes antes de compartilhar histórias sensíveis.", "stops": "paradas", "span": "anos de arco", "minutes": "minutos para contar", "highlight": "destaque", "gap": "intervalo", "years": "anos", "opening": "Abertura — onde esta história começa?", "turning": "Virada — o que mudou aqui?", "echo": "Eco — o que do passado retorna?", "closing": "Fechamento — o que levamos adiante?", "ok": "Roteiro atualizado.", "err": "JSON ou dados do arquivo inválidos."},
	"es": {"title": "Guía de Archivos Personales", "subtitle": "Un álbum narrado: convierte piezas del archivo en una ruta de historias con capítulos por década, destacados y preguntas para contar — privado y sin conexión.", "album": "Álbum narrado — ruta", "chapters": "Capítulos y preguntas", "try": "Guía tu archivo", "tryhint": "Pega JSON como el ejemplo ({items:[...]}) y arma la ruta localmente.", "run": "Armar ruta", "limits": "Límites honestos: organizador local de narrativa sobre resúmenes que escribes — no lee tus archivos ni inventa hechos. Verifica fechas y nombres con familiares antes de compartir historias sensibles.", "stops": "paradas", "span": "años de arco", "minutes": "minutos para contar", "highlight": "destacado", "gap": "intervalo", "years": "años", "opening": "Apertura — ¿dónde empieza esta historia?", "turning": "Giro — ¿qué cambió aquí?", "echo": "Eco — ¿qué del pasado regresa?", "closing": "Cierre — ¿qué llevamos adelante?", "ok": "Ruta actualizada.", "err": "JSON o datos del archivo no válidos."},
}

func pageHTML() string {
	data, _ := json.Marshal(i18n)
	return pageTemplate(string(data))
}

func pageTemplate(i18nJSON string) string {
	return `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1316 — Personal Archive Guide</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 10% -10%,#0c4a6e,transparent),radial-gradient(800px 500px at 110% 110%,#312e81,transparent),#04121f;color:#f0f9ff}
.wrap{max-width:1180px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#e0f2fe;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#38bdf8,#818cf8);color:#082f49}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px}.sub{color:#bae6fd;max-width:760px;line-height:1.55}
.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(160px,1fr));gap:14px;margin-top:18px}
.stat{background:rgba(255,255,255,.07);border:1px solid rgba(56,189,248,.4);border-radius:24px;padding:18px;backdrop-filter:blur(14px)}
.stat b{font-size:42px;display:block;color:#7dd3fc}.stat span{color:#bae6fd}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);margin-top:18px}
.album{display:grid;grid-template-columns:repeat(auto-fit,minmax(230px,1fr));gap:16px}
.leaf{background:linear-gradient(165deg,rgba(56,189,248,.25),rgba(129,140,248,.12));border:2px solid rgba(56,189,248,.5);border-radius:8px 26px 26px 8px;padding:18px;cursor:pointer}
.leaf.sel{border-color:#38bdf8;box-shadow:0 0 22px rgba(56,189,248,.55)}
.leaf b{font-size:36px;color:#7dd3fc;display:block}
.chip{display:inline-block;border:1px solid rgba(125,211,252,.6);border-radius:999px;padding:2px 10px;margin:3px 3px 0 0;font-size:13px}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#061a2b;color:#f0f9ff;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#38bdf8,#818cf8);color:#082f49;cursor:pointer;margin-top:12px}
.note{color:#7dd3fc;font-size:14px;line-height:1.55;margin-top:16px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1316</strong></div>
<nav class="pill"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="stats" id="stats"></section>
<section class="card"><h2 data-i18n="album"></h2><div class="album" id="album"></div></section>
<section class="card"><h2 data-i18n="chapters"></h2><div id="chapters"></div></section>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="run"></button><p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N=` + i18nJSON + `;
let lang=localStorage.getItem("ara1316-lang")||"en"; if(!I18N[lang])lang="en";
let data=null,sel=0;
const esc=s=>String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;");
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const t=I18N[lang];
 document.getElementById("stats").innerHTML=[[data.count,t.stops],[data.span_years,t.span],[data.total_minutes,t.minutes]]
  .map(x=>'<div class="stat"><b>'+esc(x[0])+'</b><span>'+x[1]+'</span></div>').join("");
 document.getElementById("album").innerHTML=data.route.map((s,i)=>'<article class="leaf'+(i===sel?" sel":"")+'" data-i="'+i+'"><strong>'+esc(s.title)+'</strong><span> · '+esc(s.place)+'</span><b>'+s.year+'</b><span>'+(s.highlight?"★ "+t.highlight+" · ":"")+s.minutes+" "+t.minutes+(s.gap_years?" · "+t.gap+" "+s.gap_years+" "+t.years:"")+'</span><p>'+esc(s.summary)+'</p><div>'+s.people.map(x=>'<span class="chip">'+esc(x)+'</span>').join("")+'</div></article>').join("");
 document.querySelectorAll("[data-i]").forEach(e=>e.onclick=()=>{sel=+e.dataset.i;render();});
 document.getElementById("chapters").innerHTML=data.chapters.map(c=>'<div class="row"><strong>'+c.decade+'s</strong><span>'+t[c.prompt]+' — '+c.stops.map(esc).join(" · ")+'</span></div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1316-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/guide",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); sel=0; render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
document.getElementById("input").value=JSON.stringify({items:[{title:"A chegada",year:1968,place:"Porto Azul",people:["Lina"],themes:["migration"],emotion:9,summary:"Chegam com duas malas e um mapa."}]},null,2);
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();}); apply();
</script></body></html>`
}
