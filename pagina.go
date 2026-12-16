package main

// Página: azul escuro vidro, calendário editorial em grade, anéis de consistência.
func pagina() string {
	return `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 210 · Redes Sociais com Propósito</title>
<style>
:root{--fundo:#06121f;--vidro:rgba(56,189,248,.08);--borda:rgba(56,189,248,.3);
--azul:#38bdf8;--violeta:#818cf8;--teal:#2dd4bf;--texto:#e6f2ff;--suave:#8fb6d9}
*{box-sizing:border-box}body{margin:0;background:radial-gradient(900px 520px at 12% -10%,#0c3a5e,transparent),
radial-gradient(700px 420px at 95% 0,#1e1b4b,transparent),var(--fundo);
color:var(--texto);font-family:system-ui,sans-serif;padding:28px}
.wrap{max-width:1120px;margin:auto}
header{display:flex;justify-content:space-between;align-items:flex-end;gap:16px;flex-wrap:wrap}
h1{font-size:40px;margin:4px 0}.sub{color:var(--suave)}
.pilulas{display:flex;gap:8px;flex-wrap:wrap}
.pilula{border:1px solid var(--borda);border-radius:999px;padding:7px 15px;color:var(--suave);background:var(--vidro);font-size:14px}
.pilula b{color:var(--azul)}
.grade{display:grid;grid-template-columns:340px 1fr;gap:18px;margin-top:22px}
@media(max-width:820px){.grade{grid-template-columns:1fr}}
.cartao{background:var(--vidro);border:1px solid var(--borda);border-radius:24px;padding:22px;backdrop-filter:blur(10px)}
.rotulo{color:var(--suave);text-transform:uppercase;letter-spacing:.14em;font-size:12px}
.nota{font-size:80px;font-weight:800;line-height:1;color:var(--azul)}
.aneis{display:flex;gap:16px;margin-top:16px}
.anel{width:92px;height:92px;border-radius:50%;display:grid;place-items:center;text-align:center}
.anel i{background:#0a1c2e;width:70px;height:70px;border-radius:50%;display:grid;place-items:center;
font-style:normal;font-weight:800;font-size:19px}
.anel span{display:block;font-size:11px;color:var(--suave);margin-top:6px;text-align:center}
.cal{display:grid;grid-template-columns:repeat(7,1fr);gap:8px;margin-top:14px}
.cab{color:var(--suave);font-size:12px;text-align:center;text-transform:uppercase}
.dia{min-height:74px;border:1px solid rgba(56,189,248,.16);border-radius:14px;padding:8px;background:rgba(10,28,46,.55);font-size:12px}
.dia .n{color:var(--suave);font-weight:700}
.dia .post{margin-top:5px;border-radius:8px;padding:4px 6px;background:rgba(56,189,248,.18);line-height:1.3}
.dia .post.ensino{background:rgba(129,140,248,.25)} .dia .post.pecas{background:rgba(45,212,191,.22)}
.plano{display:grid;grid-template-columns:repeat(7,1fr);gap:8px;margin-top:12px}
@media(max-width:820px){.plano{grid-template-columns:repeat(2,1fr)}.cal{grid-template-columns:repeat(7,minmax(44px,1fr))}}
.plano .dia{min-height:86px}.descanso{opacity:.45}
textarea{width:100%;min-height:140px;background:#081a2c;color:var(--texto);border:1px solid var(--borda);
border-radius:14px;padding:12px;font-family:monospace}
button{background:linear-gradient(120deg,#0284c7,var(--azul));border:0;border-radius:999px;padding:11px 22px;
font-weight:700;cursor:pointer;color:#04121f}
li{color:var(--suave);line-height:1.55}
</style></head><body><div class="wrap">
<header><div><div class="rotulo">ARA 210 · local e privado · 127.0.0.1:2100</div>
<h1>Redes Sociais com Propósito</h1><div class="sub">Presença digital consciente e consistente — sem publicar nada por você.</div></div>
<nav class="pilulas" id="pilulas"></nav></header>
<div class="grade">
<section class="cartao"><div class="rotulo">Nota da presença</div><div class="nota" id="nota">–</div>
<p class="sub" id="objetivo"></p><div class="aneis" id="aneis"></div>
<h3>Alertas</h3><ul id="alertas"></ul><h3>Sugestões</h3><ol id="sugestoes"></ol></section>
<section class="cartao"><div class="rotulo">Calendário editorial</div><div class="cal" id="cal"></div>
<div class="rotulo" style="margin-top:20px">Plano dos próximos 7 dias</div><div class="plano" id="plano"></div></section>
</div>
<section class="cartao" style="margin-top:18px"><div class="rotulo">Analisar o seu calendário (JSON, fica nesta máquina)</div>
<textarea id="entrada"></textarea><p><button id="analisar">Analisar presença</button>
<span class="sub" id="erro"></span></p></section>
</div>
<script>
const $=id=>document.getElementById(id);
const semAcento=s=>s.normalize('NFD').replace(/[\u0300-\u036f]/g,'');
function anel(valor,rotulo,cor){
  return '<div><div class="anel" style="background:conic-gradient('+cor+' '+valor+'%,#12314d 0)"><i>'+valor+'%</i></div><span>'+rotulo+'</span></div>';
}
function mostrar(a){
  $('nota').textContent=a.nota; $('objetivo').textContent=a.objetivo||'';
  $('pilulas').innerHTML=a.pilares.map(p=>'<span class="pilula"><b>'+p.nome+'</b> · '+p.total+' posts</span>').join('')
    +a.canais.map(c=>'<span class="pilula">'+c.nome+' · '+c.total+'</span>').join('');
  $('aneis').innerHTML=anel(a.consistencia,'consistência','#38bdf8')+anel(a.alinhamento,'alinhamento','#818cf8')+anel(a.equilibrio,'equilíbrio','#2dd4bf');
  const porData={}; a.posts.forEach(p=>{(porData[p.data]=porData[p.data]||[]).push(p);});
  const datas=a.posts.map(p=>p.data).sort();
  let inicio=new Date(datas[0]+'T12:00:00'); inicio.setDate(inicio.getDate()-((inicio.getDay()+6)%7));
  let fim=new Date(datas[datas.length-1]+'T12:00:00'); fim.setDate(fim.getDate()+(6-((fim.getDay()+6)%7)));
  let html=['seg','ter','qua','qui','sex','sáb','dom'].map(d=>'<div class="cab">'+d+'</div>').join('');
  for(let d=new Date(inicio);d<=fim;d.setDate(d.getDate()+1)){
    const iso=d.toISOString().slice(0,10);
    const posts=(porData[iso]||[]).map(p=>'<div class="post '+semAcento(p.pilar)+'">'+p.pilar+'<br>'+p.formato+'</div>').join('');
    html+='<div class="dia"><span class="n">'+d.getDate()+'/'+(d.getMonth()+1)+'</span>'+posts+'</div>';
  }
  $('cal').innerHTML=html;
  $('plano').innerHTML=a.plano_7_dias.map(d=>'<div class="dia'+(d.descanso?' descanso':'')+'"><span class="n">'+d.dia+'</span><br>'+
    (d.descanso?'descanso':'<div class="post '+semAcento(d.pilar)+'">'+d.pilar+'<br>'+d.formato+'</div>')+'</div>').join('');
  $('alertas').innerHTML=a.alertas.length?a.alertas.map(x=>'<li>'+x+'</li>').join(''):'<li>nenhum — presença saudável</li>';
  $('sugestoes').innerHTML=a.sugestoes.map(s=>'<li>'+s+'</li>').join('');
}
fetch('/api/demo').then(r=>r.json()).then(a=>{mostrar(a);
  $('entrada').value=JSON.stringify({objetivo:a.objetivo,pilares:a.pilares.map(p=>p.nome),limite_semanal:3,referencia:'2026-12-16',posts:a.posts},null,2);});
$('analisar').onclick=async()=>{
  const r=await fetch('/api/analisar',{method:'POST',headers:{'Content-Type':'application/json'},body:$('entrada').value});
  const a=await r.json();
  if(!r.ok){$('erro').textContent=a.erro||'entrada inválida';return;}
  $('erro').textContent='';mostrar(a);};
</script></body></html>`
}
