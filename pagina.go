package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1396 — Internet Memory Guide</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;background:radial-gradient(900px 520px at 12% -10%,#14532d,transparent),radial-gradient(800px 520px at 112% 112%,#052e16,transparent),#030d07;color:#dcfce7}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(74,222,128,.35);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#bbf7d0;font:inherit;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#22c55e,#4ade80);color:#04120a}
h1{font-size:clamp(30px,5vw,54px);margin:20px 0 4px;line-height:1.05}.sub{color:#86efac;max-width:760px;line-height:1.6}
.term{background:rgba(4,18,10,.82);border:1px solid rgba(74,222,128,.45);border-radius:26px;overflow:hidden;box-shadow:0 24px 70px rgba(0,0,0,.5),0 0 44px rgba(34,197,94,.14);margin-top:22px;backdrop-filter:blur(14px)}
.tbar{display:flex;flex-wrap:wrap;gap:8px;align-items:center;padding:14px 18px;background:rgba(255,255,255,.06);border-bottom:1px solid rgba(74,222,128,.25)}
.dot{width:13px;height:13px;border-radius:50%}.r{background:#ef4444}.y{background:#facc15}.g{background:#22c55e}
.tbar span{color:#86efac;margin-left:8px;overflow-wrap:anywhere}
.tbody{padding:22px}.prompt{color:#4ade80;font-weight:700;overflow-wrap:anywhere}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px;margin:18px 0}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(74,222,128,.28);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:34px;display:block;color:#fff}.kpi span{color:#86efac;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.filters{display:flex;flex-wrap:wrap;gap:8px;margin:14px 0}
.filters button{border:1px solid rgba(74,222,128,.5);background:transparent;color:#bbf7d0;border-radius:999px;padding:8px 15px;font:inherit;font-weight:700;cursor:pointer}
.filters button.on{background:#22c55e;color:#04120a}
.timeline{position:relative;margin:26px 0 8px;padding-left:34px}
.timeline:before{content:"";position:absolute;left:11px;top:6px;bottom:6px;width:4px;border-radius:4px;background:linear-gradient(#22c55e,#14532d);box-shadow:0 0 16px rgba(34,197,94,.6)}
.stop{position:relative;padding:0 0 22px;min-width:0}
.stop:before{content:"";position:absolute;left:-32px;top:4px;width:14px;height:14px;border-radius:50%;background:#04120a;border:4px solid #4ade80}
.stop .yr{font-size:26px;font-weight:800;color:#fff}.stop h3{display:inline;margin:0 0 0 10px;font-size:18px;color:#bbf7d0;overflow-wrap:anywhere}
.stop p{color:#a7f3c7;line-height:1.6;margin:7px 0;max-width:820px}
.tag{display:inline-block;border:1px solid rgba(74,222,128,.5);border-radius:999px;padding:2px 10px;margin:2px 4px 2px 0;font-size:12px;color:#86efac}
.src{color:#4ade80;font-size:13px;overflow-wrap:anywhere}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(260px,1fr));gap:18px;margin-top:18px}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(74,222,128,.3);border-radius:26px;padding:22px;backdrop-filter:blur(14px);min-width:0}
.row{display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between;padding:11px 0;border-bottom:1px dashed rgba(74,222,128,.25)}
textarea,input{width:100%;border-radius:16px;border:1px solid rgba(74,222,128,.4);background:#020a05;color:#dcfce7;padding:14px;font:inherit}
textarea{min-height:150px}input{margin-bottom:12px}
.btn{border:0;border-radius:999px;padding:12px 24px;font:inherit;font-weight:800;background:linear-gradient(90deg,#22c55e,#4ade80);color:#04120a;cursor:pointer;margin-top:12px}
.note{color:#86efac;font-size:14px;line-height:1.6;margin-top:18px}
h2{margin-top:0}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">&gt;_ ARA 1396</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="term"><div class="tbar"><i class="dot r"></i><i class="dot y"></i><i class="dot g"></i><span>ara1396@local: ~/internet-memory</span></div>
<div class="tbody">
<div class="prompt" id="prompt">$ ara1396 guide --theme all</div>
<div class="kpis">
<div class="kpi"><span data-i18n="stops"></span><b id="k-stops">–</b></div>
<div class="kpi"><span data-i18n="span"></span><b id="k-span">–</b></div>
<div class="kpi"><span data-i18n="chapters"></span><b id="k-chapters">–</b></div>
<div class="kpi"><span data-i18n="reading"></span><b id="k-reading">–</b></div>
<div class="kpi"><span data-i18n="largestgap"></span><b id="k-gap">–</b></div></div>
<h2 data-i18n="filter"></h2>
<div class="filters" id="filters"></div>
<h2 data-i18n="route"></h2>
<div class="timeline" id="timeline"></div>
</div></section>
<div class="grid">
<section class="card"><h2 data-i18n="chapters"></h2><div id="chapterlist"></div></section>
<section class="card"><h2 data-i18n="gaps"></h2><div id="gaplist"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<input id="theme" data-i18n-ph="themeph">
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="build"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Internet Memory Guide",subtitle:"Stories and guided routes through the memory of the internet, built only from local metadata you provide. It never fetches a URL.",stops:"Route stops",span:"Years of span",chapters:"Chapters by decade",reading:"Reading minutes",largestgap:"Largest gap (years)",filter:"Filter by theme",route:"The guided route",gaps:"Temporal gaps (5+ years)",all:"all",years:"years",stopsWord:"stops",min:"min",source:"local source note",nogaps:"No silence of 5+ years on this route.",try:"Build your own route",tryhint:"Paste JSON like the example ({\"theme\":\"web\",\"milestones\":[...]}) and build locally. Sources are notes only — nothing is fetched.",themeph:"theme (optional, e.g. web)",build:"Build route",limits:"Honest limits: a local storyteller over metadata you supply. Demo stories are illustrative summaries with fictional .example sources; verify facts against real archives before citing them.",ok:"Route updated.",err:"Invalid JSON or milestones."},
pt:{title:"Guia de Memória da Internet",subtitle:"Histórias e roteiros guiados pela memória da internet, montados só com metadados locais que você fornece. Nunca busca uma URL.",stops:"Paradas do roteiro",span:"Anos de arco",chapters:"Capítulos por década",reading:"Minutos de leitura",largestgap:"Maior lacuna (anos)",filter:"Filtrar por tema",route:"O roteiro guiado",gaps:"Lacunas temporais (5+ anos)",all:"todos",years:"anos",stopsWord:"paradas",min:"min",source:"nota de fonte local",nogaps:"Nenhum silêncio de 5+ anos neste roteiro.",try:"Monte seu próprio roteiro",tryhint:"Cole JSON como o exemplo ({\"theme\":\"web\",\"milestones\":[...]}) e monte localmente. Fontes são só notas — nada é buscado.",themeph:"tema (opcional, ex.: web)",build:"Montar roteiro",limits:"Limites honestos: contador de histórias local sobre metadados que você fornece. As histórias da demo são resumos ilustrativos com fontes fictícias .example; confira os fatos em arquivos reais antes de citá-los.",ok:"Roteiro atualizado.",err:"JSON ou marcos inválidos."},
es:{title:"Guía de Memoria de Internet",subtitle:"Historias y rutas guiadas por la memoria de internet, armadas solo con metadatos locales que aportas. Nunca busca una URL.",stops:"Paradas de la ruta",span:"Años de arco",chapters:"Capítulos por década",reading:"Minutos de lectura",largestgap:"Mayor vacío (años)",filter:"Filtrar por tema",route:"La ruta guiada",gaps:"Vacíos temporales (5+ años)",all:"todos",years:"años",stopsWord:"paradas",min:"min",source:"nota de fuente local",nogaps:"Ningún silencio de 5+ años en esta ruta.",try:"Arma tu propia ruta",tryhint:"Pega JSON como el ejemplo ({\"theme\":\"web\",\"milestones\":[...]}) y ármala localmente. Las fuentes son solo notas: no se busca nada.",themeph:"tema (opcional, ej.: web)",build:"Armar ruta",limits:"Límites honestos: narrador local sobre metadatos que aportas. Las historias de la demo son resúmenes ilustrativos con fuentes ficticias .example; verifica los hechos en archivos reales antes de citarlos.",ok:"Ruta actualizada.",err:"JSON o hitos no válidos."}};
let lang=localStorage.getItem("ara1396-lang")||"en"; if(!I18N[lang])lang="en";
let data=null, theme="";
function esc(s){return String(s==null?"":s).replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-i18n-ph]").forEach(e=>e.placeholder=I18N[lang][e.dataset.i18nPh]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("prompt").textContent="$ ara1396 guide --theme "+(d.theme||t.all);
 document.getElementById("k-stops").textContent=d.count;
 document.getElementById("k-span").textContent=d.span_years;
 document.getElementById("k-chapters").textContent=d.chapters.length;
 document.getElementById("k-reading").textContent=d.reading_minutes;
 document.getElementById("k-gap").textContent=d.largest_gap_years;
 const themes=["",...new Set(d.tags.map(x=>x.tag))];
 document.getElementById("filters").innerHTML=themes.map(x=>'<button data-theme="'+esc(x)+'" class="'+(x===theme?"on":"")+'">'+esc(x||t.all)+'</button>').join("");
 document.querySelectorAll("[data-theme]").forEach(b=>b.onclick=()=>load(b.dataset.theme));
 document.getElementById("timeline").innerHTML=d.stops.map(s=>'<article class="stop"><span class="yr">'+s.year+'</span><h3>'+esc(s.title)+'</h3><p>'+esc(s.story)+'</p><div>'+s.tags.map(x=>'<span class="tag">#'+esc(x)+'</span>').join("")+'<span class="tag">'+s.reading_minutes+' '+t.min+'</span></div>'+(s.source?'<div class="src">'+t.source+': '+esc(s.source)+'</div>':"")+'</article>').join("");
 document.getElementById("chapterlist").innerHTML=d.chapters.map(c=>'<div class="row"><strong>'+esc(c.label)+'</strong><span>'+c.count+' '+t.stopsWord+'</span></div>').join("");
 document.getElementById("gaplist").innerHTML=d.gaps.length?d.gaps.map(g=>'<div class="row"><strong>'+g.from_year+' → '+g.to_year+'</strong><span>'+g.years+' '+t.years+'</span></div>').join(""):'<p class="note">'+t.nogaps+'</p>';}
async function load(th){theme=th;const r=await fetch("/api/demo"+(th?"?theme="+encodeURIComponent(th):""));data=await r.json();render();}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1396-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const body=JSON.parse(document.getElementById("input").value);
 const th=document.getElementById("theme").value.trim(); if(th)body.theme=th;
 const r=await fetch("/api/guide",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)});
 if(!r.ok)throw 0; data=await r.json(); theme=data.theme||""; render();
 document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
document.getElementById("input").value=JSON.stringify({theme:"web",milestones:[{year:1991,title:"The first page goes live",story:"A plain-text page explains the web.",tags:["web"],source:"archive.example/first-page"},{year:1993,title:"Pictures join the text",story:"A graphical browser changes the page.",tags:["web"],source:"archive.example/browser"}]},null,2);
load("");apply();
</script></body></html>`
