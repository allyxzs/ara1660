package main

const paginaHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Exercise Physiology Lab</title>
<style>
:root{--accent:#22d3ee;color-scheme:dark}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;color:#f1f5f9;
background:radial-gradient(900px 500px at 85% -10%,color-mix(in srgb,var(--accent) 32%,transparent),transparent),linear-gradient(150deg,#070b14,#0d1322 55%,#111827);min-height:100vh}
main{max-width:1120px;margin:0 auto;padding:26px 18px 44px}
header{display:flex;flex-wrap:wrap;gap:16px;align-items:flex-start;justify-content:space-between}
h1{font-size:clamp(1.7rem,4.5vw,3rem);margin:.1em 0;line-height:1.05;overflow-wrap:anywhere}
.sub{color:#cbd5e1;max-width:62ch}.slogan{color:var(--accent);font-weight:800}
.langs{display:flex;gap:6px;flex-wrap:wrap}.langs button,.actions button{border:1px solid #334155;background:#ffffff14;color:#f1f5f9;
border-radius:999px;padding:9px 16px;font-weight:750;cursor:pointer;backdrop-filter:blur(8px)}
.langs button[aria-pressed="true"],.actions button.primary{background:var(--accent);color:#0b1020;border-color:transparent}
.layout{display:grid;grid-template-columns:minmax(300px,1fr) minmax(280px,.9fr);gap:18px}.hero-card{order:2}
.card{position:relative;background:#ffffff10;border:1px solid #ffffff22;border-radius:24px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px #0007;margin-top:18px}
.hero{position:relative;min-height:260px}
label{display:block;margin:14px 0;color:#cbd5e1;font-weight:650}label span{display:block;margin-bottom:6px}
input{width:100%;padding:13px 14px;border-radius:14px;border:1px solid #334155;background:#0b1120;color:#fff;font-size:1.05rem}
.actions{display:flex;gap:10px;flex-wrap:wrap;margin-top:18px}
.metrics{display:grid;grid-template-columns:repeat(auto-fit,minmax(190px,1fr));gap:12px;margin-top:16px}
.metric{background:#0b1120aa;border:1px solid #ffffff1c;border-radius:18px;padding:16px;min-width:0}
.metric span{color:#94a3b8;display:block;overflow-wrap:anywhere}.metric strong{font-size:1.65rem;display:block;margin-top:6px;color:var(--accent)}
.score{font-size:clamp(3rem,9vw,5.2rem);font-weight:900;line-height:1;color:var(--accent)}
.bar{height:14px;border-radius:999px;background:#1e293b;overflow:hidden;margin:14px 0}.bar i{display:block;height:100%;width:0;background:linear-gradient(90deg,var(--accent),#fff);transition:width .45s}
.small{color:#94a3b8}.warn{border-left:4px solid var(--accent);padding-left:12px;color:#e2e8f0}
@media(max-width:760px){.layout{grid-template-columns:1fr}.hero-card{order:0}main{padding:18px 12px 34px}}
.bands{display:flex;flex-direction:column;gap:8px;justify-content:center}.bands span{border-radius:999px;padding:10px 18px;font-weight:800;color:#082f3a;background:linear-gradient(90deg,var(--accent),#a5f3fc);opacity:.45}.bands span:nth-child(2){opacity:.6;margin-left:8%}.bands span:nth-child(3){opacity:.78;margin-left:16%}.bands span:nth-child(4){opacity:.9;margin-left:24%}.bands span:nth-child(5){opacity:1;margin-left:32%}
</style></head><body><main>
<header><div><div class="slogan" data-i18n="slogan"></div><h1 data-i18n="title"></h1>
<p class="sub" data-i18n="subtitle"></p></div>
<nav class="langs" aria-label="Language">
<button data-lang="en" aria-pressed="true">EN</button><button data-lang="pt" aria-pressed="false">PT</button><button data-lang="es" aria-pressed="false">ES</button>
</nav></header>
<div class="layout">
<section class="card hero-card"><div class="hero bands" aria-hidden="true"><span>Z1</span><span>Z2</span><span>Z3</span><span>Z4</span><span>Z5</span></div><p class="small">ARA 1660 · 127.0.0.1:16600</p></section>
<section class="card"><h2 data-i18n="inputs"></h2><label><span data-i18n="in0"></span><input id="in0" type="number" step="any" value="35"></label>
<label><span data-i18n="in1"></span><input id="in1" type="number" step="any" value="58"></label>
<label><span data-i18n="in2"></span><input id="in2" type="number" step="any" value="70"></label>
<div class="actions"><button class="primary" id="run" data-i18n="run"></button>
<button id="demoBtn" data-i18n="demo"></button></div></section>
</div>
<section class="card"><h2 data-i18n="result"></h2>
<div class="score" id="score">-</div><div class="small"><span data-i18n="score"></span> · <span data-i18n="verdict"></span>: <strong id="verdict">-</strong></div>
<div class="bar"><i id="barFill"></i></div>
<div class="metrics"><div class="metric"><span data-i18n="m0"></span><strong id="m0">-</strong></div>
<div class="metric"><span data-i18n="m1"></span><strong id="m1">-</strong></div>
<div class="metric"><span data-i18n="m2"></span><strong id="m2">-</strong></div></div>
<p class="warn" data-i18n="disclaimer"></p><p class="small" data-i18n="privacy"></p></section>
</main>
<script>
const I18N={"en": {"run": "Analyze", "demo": "Load demo", "result": "Result", "score": "Score", "low": "Needs attention", "mid": "Reasonable", "high": "Strong", "privacy": "Local and private: runs only on 127.0.0.1, no cloud, no telemetry, zero dependencies.", "inputs": "Your inputs", "verdict": "Reading", "title": "Exercise Physiology Lab", "subtitle": "Heart-rate zones and VO2 intuition, locally", "slogan": "Five pulse bands, one honest target.", "in0": "Age (years)", "in1": "Resting heart rate (bpm)", "in2": "Effort (% of heart-rate reserve)", "m0": "Estimated max HR (bpm)", "m1": "Target HR, Karvonen (bpm)", "m2": "VO2max intuition (ml/kg/min)", "disclaimer": "Educational estimates, not medical or coaching advice; maximal efforts deserve professional screening."}, "pt": {"run": "Analisar", "demo": "Carregar demo", "result": "Resultado", "score": "Pontuação", "low": "Precisa de atenção", "mid": "Razoável", "high": "Forte", "privacy": "Local e privado: roda só em 127.0.0.1, sem nuvem, sem telemetria, zero dependências.", "inputs": "Suas entradas", "verdict": "Leitura", "title": "Laboratório de Fisiologia do Exercício", "subtitle": "Zonas de frequência cardíaca e intuição de VO2, localmente", "slogan": "Cinco faixas de pulso, um alvo honesto.", "in0": "Idade (anos)", "in1": "FC de repouso (bpm)", "in2": "Esforço (% da reserva cardíaca)", "m0": "FC máxima estimada (bpm)", "m1": "FC alvo, Karvonen (bpm)", "m2": "Intuição de VO2max (ml/kg/min)", "disclaimer": "Estimativas educativas, não é orientação médica nem de treino; esforços máximos merecem avaliação profissional."}, "es": {"run": "Analizar", "demo": "Cargar demo", "result": "Resultado", "score": "Puntuación", "low": "Necesita atención", "mid": "Razonable", "high": "Fuerte", "privacy": "Local y privado: funciona solo en 127.0.0.1, sin nube, sin telemetría, cero dependencias.", "inputs": "Tus entradas", "verdict": "Lectura", "title": "Laboratorio de Fisiología del Ejercicio", "subtitle": "Zonas de frecuencia cardíaca e intuición de VO2, localmente", "slogan": "Cinco bandas de pulso, un objetivo honesto.", "in0": "Edad (años)", "in1": "FC en reposo (lpm)", "in2": "Esfuerzo (% de la reserva cardíaca)", "m0": "FC máxima estimada (lpm)", "m1": "FC objetivo, Karvonen (lpm)", "m2": "Intuición de VO2max (ml/kg/min)", "disclaimer": "Estimaciones educativas, no es consejo médico ni de entrenamiento; los esfuerzos máximos merecen evaluación profesional."}};
const KEYS=["age_years", "resting_hr_bpm", "effort_percent"], DEMO=[35, 58, 70];
let lang=localStorage.getItem("ara1660-lang")||"en";
if(!I18N[lang])lang="en";
let last={"metrics": [183.5, 145.85, 48.406], "score": 100.0};
function verdictKey(s){return s>=70?"high":(s>=40?"mid":"low")}
function render(r){last=r;document.getElementById("score").textContent=r.score.toFixed(1);
document.getElementById("barFill").style.width=Math.max(0,Math.min(100,r.score))+"%";
r.metrics.forEach((v,i)=>{document.getElementById("m"+i).textContent=v.toFixed(2)});
document.getElementById("verdict").textContent=I18N[lang][verdictKey(r.score)];}
function apply(l){lang=l;document.documentElement.lang=(l==="pt"?"pt-BR":l);
localStorage.setItem("ara1660-lang",l);
document.querySelectorAll("[data-i18n]").forEach(e=>{e.textContent=I18N[l][e.dataset.i18n]||e.dataset.i18n});
document.querySelectorAll("[data-lang]").forEach(b=>b.setAttribute("aria-pressed",String(b.dataset.lang===l)));
render(last);}
document.querySelectorAll("[data-lang]").forEach(b=>b.addEventListener("click",()=>apply(b.dataset.lang)));
async function analyze(){const payload={};KEYS.forEach((k,i)=>payload[k]=parseFloat(document.getElementById("in"+i).value));
const r=await fetch("/api/analyze",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload)});
render(await r.json());}
document.getElementById("run").addEventListener("click",analyze);
document.getElementById("demoBtn").addEventListener("click",async()=>{
KEYS.forEach((k,i)=>document.getElementById("in"+i).value=DEMO[i]);
const r=await fetch("/api/demo");render(await r.json());});
apply(lang);
</script></body></html>
`
