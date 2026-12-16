package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// PaginaHTML: a fábrica de chaves. À esquerda, o quadro perfurado com as
// chaves-molde penduradas em ganchos (uma por operação, etiqueta de papel);
// à direita, a bancada com a máquina de cortar cópias Go/TypeScript/Python.
func PaginaHTML() string {
	s := SpecExemplo()
	var chaves strings.Builder
	for i, op := range s.Operacoes {
		angulo := []int{-7, 5, -4, 8, -6}[i%5]
		fmt.Fprintf(&chaves, `<div class="pendurada" style="transform:rotate(%ddeg)"><div class="gancho"></div><div class="chave"><span class="argola"></span><span class="haste"></span><span class="dente d1"></span><span class="dente d2"></span></div><div class="etiqueta">%s<br><small>%s %s</small></div></div>`,
			angulo, op.Nome, op.Metodo, op.Caminho)
	}
	specJSON, _ := json.MarshalIndent(s, "", "  ")
	specV2JSON, _ := json.MarshalIndent(SpecExemploV2(), "", "  ")
	return `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 792 — SDK Generator · fábrica de chaves</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#211c16;color:#efe3c2;font-family:Georgia,serif}
header{display:flex;align-items:center;gap:18px;padding:18px 28px;background:#171310;border-bottom:6px solid #8c6a1d}
.placa{background:#c9a227;color:#2b1f05;padding:10px 18px;border:3px solid #6e5210;border-radius:6px;box-shadow:inset 0 0 0 2px #e8cf7a}
.placa b{font-size:26px;letter-spacing:2px}header p{margin:4px 0;color:#cbbd93}
main{display:grid;grid-template-columns:400px 1fr;gap:0;min-height:calc(100vh - 104px)}
@media(max-width:900px){main{grid-template-columns:1fr}}
.quadro{background:#3a2f22;background-image:radial-gradient(circle,#241c13 3px,transparent 4px);background-size:36px 36px;padding:26px 20px;border-right:10px solid #171310}
.quadro h2{margin:0 0 6px;color:#e8d9ae;font-size:20px}.quadro p{color:#b8a888;margin:0 0 20px}
.pendurada{display:inline-block;width:168px;margin:0 8px 26px;vertical-align:top;text-align:center;transform-origin:top center;transition:transform .25s}
.pendurada:hover{transform:rotate(0deg) scale(1.05)!important}
.gancho{width:6px;height:22px;background:#111;margin:0 auto;border-radius:3px}
.chave{position:relative;height:44px;margin-top:-4px}
.argola{position:absolute;left:8px;top:2px;width:38px;height:38px;border:9px solid #c9a227;border-radius:50%}
.haste{position:absolute;left:42px;top:17px;width:112px;height:11px;background:#c9a227;border-radius:6px}
.dente{position:absolute;top:26px;width:11px;background:#c9a227}.d1{left:118px;height:22px}.d2{left:138px;height:16px}
.etiqueta{display:inline-block;background:#efe3c2;color:#4a3a14;padding:6px 10px;border-radius:4px;font-size:14px;box-shadow:2px 3px 0 rgba(0,0,0,.35);transform:rotate(-2deg)}
.etiqueta small{color:#7a6428}
.bancada{padding:24px 28px;background:#2b2620}
.bancada h2{margin:0 0 4px;color:#e8d9ae}.bancada p{color:#b8a888;margin:0 0 14px}
textarea{width:100%;height:230px;background:#171310;color:#e8d9ae;border:2px solid #8c6a1d;border-radius:6px;padding:12px;font-family:ui-monospace,Menlo,monospace;font-size:13px}
.botoes{margin:14px 0;display:flex;gap:10px;flex-wrap:wrap}
button{background:#c9a227;color:#2b1f05;border:2px solid #6e5210;border-radius:6px;padding:10px 16px;font-family:Georgia,serif;font-size:16px;cursor:pointer}
button:hover{background:#e0b93a}button.sec{background:#efe3c2}
.abas{display:flex;gap:6px;margin-top:8px}
.abas button{background:#171310;color:#cbbd93;border-color:#8c6a1d;padding:6px 14px}
.abas button.ativa{background:#c9a227;color:#2b1f05}
pre{background:#171310;border:2px solid #4a3f30;border-radius:6px;padding:14px;overflow:auto;max-height:460px;font-size:13px;color:#d8e6c3;white-space:pre-wrap}
#resumo{color:#e8d9ae;font-size:17px;min-height:24px}
footer{padding:14px 28px;color:#8f8163;background:#171310}
</style></head><body>
<header><div class="placa"><b>ARA 792</b><br>SDK GENERATOR</div>
<div><h1 style="margin:0">Fábrica de chaves</h1>
<p>Um molde — a spec JSON da sua API — e a máquina corta três cópias: clientes stub em Go, TypeScript e Python. Local e privado, em 127.0.0.1:7920.</p></div></header>
<main>
<section class="quadro"><h2>Quadro de moldes</h2><p>Cada operação da spec é uma chave-molde de latão pendurada no gancho, com etiqueta de papel.</p>
` + chaves.String() + `
</section>
<section class="bancada"><h2>Bancada de corte</h2>
<p>Edite o molde (nome, versão, baseUrl, operações com nome/método/caminho/parâmetros) e corte as cópias. Ou compare com o molde v2 para ver o que quebra.</p>
<textarea id="spec">` + string(specJSON) + `</textarea>
<div class="botoes">
<button id="cortar">Cortar 3 cópias (Go · TS · Py)</button>
<button id="comparar" class="sec">Comparar com o molde v2</button>
<button id="restaurar" class="sec">Restaurar molde de exemplo</button>
</div>
<div id="resumo">Pronto para cortar.</div>
<div class="abas"><button data-l="go" class="ativa">cliente.go</button><button data-l="ts">cliente.ts</button><button data-l="py">cliente.py</button></div>
<pre id="saida">As cópias cortadas aparecem aqui.</pre>
</section></main>
<footer>ARA 792 · só biblioteca padrão do Go · nenhum dado sai da máquina · stubs gerados são ponto de partida: revise antes de usar em produção.</footer>
<script>
var codigos={}, moldeExemplo=document.getElementById('spec').value;
var moldeV2=` + "`" + string(specV2JSON) + "`" + `;
function mostrar(l){document.querySelectorAll('.abas button').forEach(function(b){b.classList.toggle('ativa',b.dataset.l===l)});
 document.getElementById('saida').textContent=codigos[l]||'Corte as cópias primeiro.'}
document.querySelectorAll('.abas button').forEach(function(b){b.onclick=function(){mostrar(b.dataset.l)}});
document.getElementById('restaurar').onclick=function(){document.getElementById('spec').value=moldeExemplo};
document.getElementById('cortar').onclick=function(){
 var spec; try{spec=JSON.parse(document.getElementById('spec').value)}catch(e){document.getElementById('resumo').textContent='Molde não é JSON válido: '+e.message;return}
 fetch('/api/gerar',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({spec:spec,linguagem:'todos'})})
 .then(function(r){return r.json()}).then(function(d){
  if(!d.validacao.valida){document.getElementById('resumo').textContent='Molde reprovado: '+d.validacao.erros.join('; ');return}
  codigos=d.codigos;var m=d.metricas;
  document.getElementById('resumo').textContent='Cópias cortadas: '+m.operacoes+' operações · Go '+m.linhasGo+' linhas · TS '+m.linhasTs+' · Py '+m.linhasPy+(d.validacao.avisos.length?' · avisos: '+d.validacao.avisos.join('; '):'');
  mostrar('go')})};
document.getElementById('comparar').onclick=function(){
 var antes; try{antes=JSON.parse(document.getElementById('spec').value)}catch(e){document.getElementById('resumo').textContent='Molde não é JSON válido: '+e.message;return}
 fetch('/api/diff',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({antes:antes,depois:JSON.parse(moldeV2)})})
 .then(function(r){return r.json()}).then(function(d){
  document.getElementById('resumo').textContent='Diff '+d.de+' → '+d.para+': +'+d.adicionadas+' −'+d.removidas+' ~'+d.alteradas+' · breaking '+d.breaking+' · semver: '+d.sugestaoSemver;
  codigos={go:d.mudancas.map(function(m){return (m.breaking?'[BREAKING] ':'')+m.operacao+' ('+m.tipo+')\n  '+m.detalhes.join('\n  ')}).join('\n')};
  document.getElementById('saida').textContent=codigos.go})};
</script></body></html>`
}
