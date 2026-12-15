package main

// PaginaHTML: guichê de atendimento com painel de senha — painel LED verde-
// escuro no topo, dispensador de senhas de papel à esquerda, quadro da fila
// no meio e janela do guichê 03 à direita, sobre o balcão.
const PaginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 565 — Serviços Públicos · Guichê 03</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Verdana,Geneva,sans-serif;background:#d8d2bd;color:#1d2b23}
.sala{max-width:1060px;margin:0 auto;padding:18px 14px 0}
.painel{background:#0d2b1f;border:6px solid #071a12;border-radius:10px;padding:16px 22px;display:flex;justify-content:space-between;align-items:center;box-shadow:inset 0 0 40px #000}
.painel .rotulo{font-family:"Courier New",monospace;color:#7fb894;letter-spacing:3px;font-size:13px}
#senhaAtual{font-family:"Courier New",monospace;font-weight:bold;font-size:64px;color:#ffb000;text-shadow:0 0 14px #ffb00088;line-height:1}
#guicheAtual{font-family:"Courier New",monospace;font-weight:bold;font-size:34px;color:#ff5533;text-shadow:0 0 10px #ff553366;text-align:right}
.painel .sub{font-family:"Courier New",monospace;color:#cfe3d6;font-size:13px;margin-top:6px}
.balcao{display:grid;grid-template-columns:250px 1fr 300px;gap:16px;margin-top:16px}
@media(max-width:820px){.balcao{grid-template-columns:1fr}}
.dispensador{background:#8c2f26;border-radius:12px 12px 4px 4px;padding:14px;text-align:center;color:#f7ead9}
.dispensador h2{font-size:14px;letter-spacing:2px;margin:2px 0 10px}
.boca{background:#4a1712;border-radius:6px;padding:8px}
.senha-papel{background:#fff8e6;color:#333;font-family:"Courier New",monospace;padding:12px 8px 16px;
 clip-path:polygon(0 0,100% 0,100% 92%,95% 100%,90% 92%,85% 100%,80% 92%,75% 100%,70% 92%,65% 100%,60% 92%,55% 100%,50% 92%,45% 100%,40% 92%,35% 100%,30% 92%,25% 100%,20% 92%,15% 100%,10% 92%,5% 100%,0 92%)}
.senha-papel b{font-size:38px;display:block}
button{background:#ffb000;border:3px solid #071a12;border-radius:8px;padding:10px 14px;font-weight:bold;cursor:pointer;font-size:15px;margin-top:12px}
button:active{transform:translateY(2px)}
.quadro{background:#f4efe2;border:3px solid #123528;border-radius:6px;padding:14px 16px}
.quadro h2{margin:0 0 4px;font-size:18px;color:#123528}
.quadro p{margin:0 0 10px;font-size:13px;color:#5c4f38}
table{width:100%;border-collapse:collapse;font-size:13px}
th{text-align:left;border-bottom:3px double #123528;padding:5px 4px}
td{border-bottom:1px dotted #a99e7d;padding:6px 4px;font-family:"Courier New",monospace}
.vencido{color:#b03a2e;font-weight:bold}.urgente{color:#b96e00;font-weight:bold}.ok{color:#1e7a4c}
.janela{background:linear-gradient(180deg,#bcd4c8,#8fb3a2);border:8px solid #5d4630;border-radius:6px;padding:14px;position:relative}
.janela:before{content:"GUICHÊ 03";position:absolute;top:-22px;left:14px;background:#123528;color:#ffb000;font-family:"Courier New",monospace;font-weight:bold;padding:3px 12px;border-radius:4px}
.janela h2{margin:8px 0 8px;font-size:16px}
.janela label{font-size:12px;font-weight:bold;display:block;margin-top:8px}
.janela input{width:100%;padding:8px;border:2px solid #123528;border-radius:4px;font-family:"Courier New",monospace}
#resultado{font-family:"Courier New",monospace;font-size:13px;background:#fff8e6;border:1px dashed #8a7a5c;padding:9px;margin-top:10px;min-height:44px;white-space:pre-wrap}
.mesa{height:26px;background:repeating-linear-gradient(90deg,#7a5a38 0 90px,#6d4f30 90px 180px);margin:16px -14px 0;border-top:5px solid #543d24}
.rodape{max-width:1060px;margin:0 auto;padding:12px 14px 26px;font-size:13px}
.carimbo{display:inline-block;border:3px solid #b03a2e;color:#b03a2e;font-weight:bold;padding:6px 12px;transform:rotate(-2deg);border-radius:4px;letter-spacing:1px;background:#fff8e688}
</style></head><body>
<div class="sala">
 <div class="painel">
  <div><div class="rotulo">SENHA · PROTOCOLOS E BENEFÍCIOS</div>
  <div id="senhaAtual">A-001</div>
  <div class="sub" id="chamada">2026.004512 · Alvará de reforma — prazo vencido há 3 dias</div></div>
  <div><div class="rotulo">DIRIJA-SE AO</div><div id="guicheAtual">GUICHÊ 03</div>
  <div class="sub">ARA 565 · 127.0.0.1:5650</div></div>
 </div>
 <div class="balcao">
  <section class="dispensador"><h2>RETIRE SUA SENHA</h2>
   <div class="boca"><div class="senha-papel">ARA 565 · SERVIÇOS PÚBLICOS<b id="papel">A-001</b><span id="papelSub">2026.004512 · Prefeitura</span><br>guarde este papel</div></div>
   <button id="chamar" type="button">🔔 Chamar próxima senha</button>
   <p style="font-size:12px">A fila ordena por urgência: vencidos primeiro, depois o prazo mais próximo.</p>
  </section>
  <section class="quadro"><h2>Quadro da fila — demo (referência 2026-12-15)</h2>
   <p>3 protocolos abertos · 1 vencido · 1 urgente (≤7 dias) · 3 documentos pendentes · 2 benefícios ativos (R$ 685,50/mês informados).</p>
   <table><tr><th>Senha</th><th>Protocolo</th><th>Serviço</th><th>Prazo</th><th>Documentos</th></tr>
   <tr><td>A-001</td><td>2026.004512</td><td>Alvará de reforma</td><td class="vencido">12/12 · vencido</td><td>2/4 · faltam planta e ART</td></tr>
   <tr><td>A-002</td><td>INSS-8841</td><td>Revisão de benefício</td><td class="urgente">19/12 · +4 dias</td><td>3/3 ✓</td></tr>
   <tr><td>A-003</td><td>DET-2210</td><td>Renovação da CNH</td><td class="ok">10/01 · +26 dias</td><td>1/2 · falta exame médico</td></tr></table>
   <p style="margin-top:10px">Benefícios acompanhados: Bolsa Família (exemplo) — revisão 01/03/2027 · Tarifa social (exemplo) — revisão 28/12/2026, daqui a 13 dias · Auxílio transporte (exemplo) — em análise.</p>
  </section>
  <section class="janela"><h2>Conferir um prazo no guichê</h2>
   <label>Número do protocolo <input id="num" value="2026.009999"></label>
   <label>Prazo (data limite) <input id="prazo" type="date" value="2026-12-20"></label>
   <label>Referência (hoje) <input id="ref" type="date" value="2026-12-15"></label>
   <button id="conferir" type="button">Conferir prazo</button>
   <div id="resultado">O atendente confere pela API local /api/analisar — nada sai da sua máquina.</div>
  </section>
 </div>
 <div class="mesa"></div>
</div>
<div class="rodape"><span class="carimbo">ORGANIZAÇÃO APENAS</span>
 <p><strong>Ressalva honesta:</strong> o ARA 565 organiza protocolos, documentos e benefícios que <em>você</em> informa. Ele <strong>não garante benefício, não protocola nada e não substitui o órgão oficial</strong> (Prefeitura, INSS, Detran ou qualquer outro). Prazos, exigências e decisões são sempre os do canal oficial do órgão. Local e privado: sem conta, sem nuvem, sem telemetria.</p>
</div>
<script>
var fila=[
 {senha:"A-001",texto:"2026.004512 · Alvará de reforma — prazo vencido há 3 dias",papel:"2026.004512 · Prefeitura"},
 {senha:"A-002",texto:"INSS-8841 · Revisão de benefício — vence em 4 dias",papel:"INSS-8841 · INSS"},
 {senha:"A-003",texto:"DET-2210 · Renovação da CNH — vence em 26 dias",papel:"DET-2210 · Detran"}];
var i=0;
document.getElementById("chamar").addEventListener("click",function(){
 i=(i+1)%fila.length;
 document.getElementById("senhaAtual").textContent=fila[i].senha;
 document.getElementById("chamada").textContent=fila[i].texto;
 document.getElementById("papel").textContent=fila[i].senha;
 document.getElementById("papelSub").textContent=fila[i].papel;
});
document.getElementById("conferir").addEventListener("click",function(){
 var corpo={carteira:{cidadao:"Consulta no guichê",protocolos:[{numero:document.getElementById("num").value||"—",orgao:"Órgão informado",servico:"Consulta de prazo",abertura:"",prazo:document.getElementById("prazo").value,status:"aberto",documentos:[]}],beneficios:[]},referencia:document.getElementById("ref").value};
 fetch("/api/analisar",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(corpo)})
 .then(function(r){return r.json()}).then(function(j){
  if(j.erro){document.getElementById("resultado").textContent="Erro: "+j.erro;return;}
  var p=j.protocolos[0];
  document.getElementById("resultado").textContent="Senha "+p.senha+" · "+p.numero+"\nprazo "+p.prazo+" → "+p.diasRestantes+" dias ("+p.situacaoPrazo+")\nConfira sempre no órgão oficial.";
 }).catch(function(e){document.getElementById("resultado").textContent="Erro: "+e;});
});
</script></body></html>
`
