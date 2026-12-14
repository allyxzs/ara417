package main

// A oficina de moldes: uma bancada de fundição com o molde aberto, a peça
// recém-fundida saindo dele sob o paquímetro, e ao lado a ficha de inspeção
// de papel onde o schema e os payloads são colados e carimbados.
// Fontes do sistema, nenhum CDN, tudo servido de 127.0.0.1.
const indexHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 417 — Molde · A peça só sai se couber no molde</title>
<style>
  * { box-sizing: border-box; }
  body {
    margin: 0; min-height: 100vh; color: #f3e5cf;
    font-family: Georgia, "Times New Roman", serif;
    background:
      repeating-linear-gradient(0deg, rgba(0,0,0,.18) 0 2px, transparent 2px 46px),
      repeating-linear-gradient(90deg, rgba(0,0,0,.14) 0 2px, transparent 2px 92px),
      linear-gradient(180deg, #3a2c1e 0%, #2b2118 55%, #241a10 100%);
  }
  .oficina { max-width: 1240px; margin: 0 auto; padding: 18px 20px 0; }
  /* placa de madeira pendurada na parede */
  .placa {
    display: inline-block; position: relative; transform: rotate(-.6deg);
    background: linear-gradient(180deg, #7a5636, #64452a 60%, #573d24);
    border: 3px solid #3d2a17; border-radius: 6px;
    padding: 10px 26px 12px; box-shadow: 0 8px 18px rgba(0,0,0,.55);
  }
  .placa::before, .placa::after {
    content: ""; position: absolute; top: -16px; width: 2px; height: 18px;
    background: #191007;
  }
  .placa::before { left: 34px; transform: rotate(9deg); }
  .placa::after { right: 34px; transform: rotate(-9deg); }
  .placa h1 { margin: 0; font-size: 30px; letter-spacing: .04em; color: #ffe9c4;
    text-shadow: 0 2px 0 rgba(0,0,0,.6); }
  .placa p { margin: 2px 0 0; font-style: italic; color: #e8cfa3; font-size: 15px; }
  .placa .selo { font-family: ui-monospace, Menlo, Consolas, monospace; font-size: 11px;
    color: #cdb894; margin-top: 4px; }
  .bancada { display: grid; grid-template-columns: minmax(340px, 5fr) 6fr; gap: 26px;
    align-items: start; margin-top: 22px; }
  @media (max-width: 880px) { .bancada { grid-template-columns: 1fr; } }
  .cena { position: sticky; top: 14px; }
  .cena svg { width: 100%; height: auto; display: block;
    filter: drop-shadow(0 14px 22px rgba(0,0,0,.6)); }
  .legenda { font-style: italic; color: #d8b98a; font-size: 14px; margin: 10px 4px 0; }
  /* ficha de inspeção de papel, presa por um grampo */
  .ficha {
    position: relative; color: #33261a; transform: rotate(.35deg);
    background:
      repeating-linear-gradient(0deg, transparent 0 27px, rgba(90,110,140,.16) 27px 28px),
      linear-gradient(180deg, #f7ecd4, #f1e2c2);
    border-radius: 3px; padding: 26px 30px 30px 44px;
    box-shadow: 0 16px 34px rgba(0,0,0,.6);
  }
  .ficha::before { /* furos do fichário */
    content: ""; position: absolute; left: 14px; top: 0; bottom: 0; width: 14px;
    background-image: radial-gradient(circle 6px at 7px 40px, #2b2118 6px, transparent 7px);
    background-size: 14px 120px; background-repeat: repeat-y; opacity: .85;
  }
  .ficha::after { /* grampo */
    content: ""; position: absolute; top: -12px; left: 56px; width: 74px; height: 22px;
    background: linear-gradient(180deg, #b9bec4, #7d838a); border-radius: 4px;
    box-shadow: 0 3px 6px rgba(0,0,0,.45);
  }
  .ficha h2 { margin: 0 0 2px; font-size: 21px; letter-spacing: .08em;
    text-transform: uppercase; border-bottom: 2px solid #8a6b45; padding-bottom: 6px; }
  .ficha .sub { font-size: 13px; color: #6b543a; margin: 6px 0 14px; }
  .ficha label { display: block; font-family: ui-monospace, Menlo, Consolas, monospace;
    font-size: 12px; letter-spacing: .06em; text-transform: uppercase; color: #6b543a;
    margin: 14px 0 5px; }
  .ficha textarea {
    width: 100%; min-height: 150px; resize: vertical; padding: 10px 12px;
    font-family: ui-monospace, Menlo, Consolas, monospace; font-size: 12.5px; line-height: 1.45;
    color: #2e2114; background: rgba(255,252,242,.75);
    border: 1px solid #b39b72; border-radius: 3px;
  }
  .ficha textarea:focus { outline: 2px solid #c96a1e; outline-offset: 1px; }
  .acoes { display: flex; gap: 12px; flex-wrap: wrap; margin-top: 18px; }
  button {
    font-family: Georgia, serif; font-size: 16px; cursor: pointer;
    padding: 10px 20px; border-radius: 5px; border: 2px solid #3d2a17;
    background: linear-gradient(180deg, #e07a2f, #c25e1c); color: #fff6e6;
    box-shadow: 0 4px 0 #3d2a17, 0 8px 14px rgba(0,0,0,.35);
  }
  button:active { transform: translateY(3px); box-shadow: 0 1px 0 #3d2a17; }
  button.secundario { background: linear-gradient(180deg, #8a6b45, #6f5636); }
  #erro { display: none; margin-top: 14px; padding: 10px 14px; color: #7c1d12;
    border: 1.5px dashed #a33b2a; border-radius: 3px; font-size: 14px;
    background: rgba(255,240,230,.6); }
  #resultado { margin-top: 20px; }
  .peca { position: relative; border-top: 1.5px solid #b39b72; padding: 12px 120px 10px 0; }
  .peca h3 { margin: 0 0 4px; font-size: 16px; }
  .peca ul { margin: 4px 0 6px; padding-left: 18px; font-size: 14px; line-height: 1.5; }
  .peca code { font-family: ui-monospace, Menlo, Consolas, monospace; font-size: 12.5px;
    background: rgba(138,107,69,.16); padding: 0 4px; border-radius: 2px; }
  .carimbo {
    position: absolute; right: 2px; top: 12px; transform: rotate(-8deg);
    font-family: ui-monospace, Menlo, Consolas, monospace; font-weight: 700;
    font-size: 15px; letter-spacing: .14em; padding: 4px 10px;
    border: 3px double currentColor; border-radius: 4px; opacity: .88;
    mix-blend-mode: multiply;
  }
  .carimbo.ok { color: #2e6b34; } .carimbo.ruim { color: #a32c1a; }
  .drift { border-top: 1.5px solid #b39b72; padding-top: 12px; margin-top: 6px; }
  .drift h3 { margin: 0 0 6px; font-size: 16px; }
  .drift p { margin: 3px 0; font-size: 14px; line-height: 1.5; }
  .drift code { font-family: ui-monospace, Menlo, Consolas, monospace; font-size: 12.5px;
    background: rgba(138,107,69,.16); padding: 0 4px; border-radius: 2px; }
  /* paquímetro da cobertura */
  .paquimetro { margin-top: 18px; }
  .paquimetro .rotulo { font-family: ui-monospace, Menlo, Consolas, monospace;
    font-size: 12px; letter-spacing: .06em; text-transform: uppercase; color: #6b543a; }
  .regua { position: relative; height: 26px; margin-top: 6px;
    background: linear-gradient(180deg, #d7dbe0, #a9aeb6); border: 1px solid #6e747c;
    border-radius: 3px; overflow: hidden; }
  .regua .cursor { position: absolute; top: 0; bottom: 0; left: 0; width: 0;
    background: repeating-linear-gradient(90deg, rgba(0,0,0,.25) 0 1px, transparent 1px 22px),
      linear-gradient(180deg, #e8a33d, #c97b1e);
    transition: width .7s ease; }
  .regua .marcas { position: absolute; inset: auto 0 0 0; height: 9px;
    background: repeating-linear-gradient(90deg, #4c5158 0 1px, transparent 1px 10%); }
  .paquimetro .valor { font-size: 15px; margin-top: 6px; }
  .rodape { margin: 30px -20px 0; padding: 16px 24px 22px; color: #cdb894;
    font-size: 13.5px; line-height: 1.55;
    background: repeating-linear-gradient(90deg, #5a4028 0 118px, #4e3722 118px 122px);
    border-top: 6px solid #3d2a17; box-shadow: 0 -10px 24px rgba(0,0,0,.5); }
  .rodape code { font-family: ui-monospace, Menlo, Consolas, monospace; font-size: 12px;
    color: #ffe9c4; }
  /* faíscas discretas sobre o cadinho */
  .faisca { animation: subir 2.6s ease-in infinite; opacity: 0; }
  @keyframes subir {
    0% { transform: translateY(0); opacity: 0; }
    18% { opacity: .95; }
    100% { transform: translateY(-52px) translateX(7px); opacity: 0; }
  }
  .peca-fundida { animation: sair-do-molde 3.2s ease-in-out infinite alternate; }
  @keyframes sair-do-molde {
    from { transform: translateY(14px); } to { transform: translateY(-4px); }
  }
  @media (prefers-reduced-motion: reduce) {
    .faisca, .peca-fundida { animation: none; }
  }
</style>
</head>
<body>
<div class="oficina">
  <div class="placa">
    <h1>ARA 417 — Molde</h1>
    <p>A peça só sai se couber no molde.</p>
    <div class="selo">OFICINA LOCAL · 127.0.0.1:4170 · NADA SAI DESTA BANCADA</div>
  </div>

  <div class="bancada">
    <div class="cena" aria-hidden="true">
      <svg viewBox="0 0 520 470" role="img" aria-label="Molde de fundição aberto com a peça saindo, sob um paquímetro">
        <!-- parede de ferramentas -->
        <rect x="18" y="26" width="484" height="300" rx="8" fill="#43331f"/>
        <rect x="18" y="26" width="484" height="300" rx="8" fill="none" stroke="#2b1d0f" stroke-width="4"/>
        <!-- martelo e chave pendurados -->
        <g stroke="#1d1308" stroke-width="3">
          <rect x="52" y="58" width="12" height="86" rx="5" fill="#8a6b45"/>
          <rect x="34" y="44" width="50" height="24" rx="5" fill="#5b6068"/>
          <circle cx="452" cy="66" r="17" fill="none" stroke="#7d838a" stroke-width="9"/>
          <rect x="446" y="78" width="12" height="66" rx="5" fill="#7d838a"/>
        </g>
        <!-- cadinho com metal derretido -->
        <g>
          <path d="M96 300 L112 216 L176 216 L192 300 Z" fill="#3a3f46" stroke="#1d1308" stroke-width="3"/>
          <ellipse cx="144" cy="216" rx="32" ry="9" fill="#ff9a2e"/>
          <ellipse cx="144" cy="216" rx="19" ry="5" fill="#ffc46b"/>
          <circle class="faisca" cx="132" cy="206" r="3" fill="#ffb84d"/>
          <circle class="faisca" cx="150" cy="202" r="2.4" fill="#ffd27a" style="animation-delay:.7s"/>
          <circle class="faisca" cx="160" cy="208" r="2" fill="#ff9a2e" style="animation-delay:1.4s"/>
          <circle class="faisca" cx="140" cy="198" r="1.8" fill="#ffe1a1" style="animation-delay:2s"/>
        </g>
        <!-- metade esquerda do molde (madeira) -->
        <g>
          <rect x="212" y="238" width="104" height="104" rx="6" fill="#7a5636" stroke="#3d2a17" stroke-width="4"/>
          <path d="M222 262 H306 M222 316 H306" stroke="#5f4226" stroke-width="4"/>
          <path d="M316 262 a52 52 0 0 0 0 56 Z" fill="#2b1d0f"/>
        </g>
        <!-- metade direita do molde (metal) -->
        <g>
          <rect x="372" y="238" width="104" height="104" rx="6" fill="#565d66" stroke="#26292e" stroke-width="4"/>
          <circle cx="394" cy="260" r="6" fill="#33383f"/><circle cx="454" cy="260" r="6" fill="#33383f"/>
          <circle cx="394" cy="320" r="6" fill="#33383f"/><circle cx="454" cy="320" r="6" fill="#33383f"/>
          <path d="M372 262 a52 52 0 0 1 0 56 Z" fill="#1c1f24"/>
        </g>
        <!-- a peça fundida saindo do molde: um flange ainda quente -->
        <g class="peca-fundida">
          <circle cx="344" cy="290" r="47" fill="#e07a2f" stroke="#8a4416" stroke-width="4"/>
          <circle cx="344" cy="290" r="34" fill="#eda04f"/>
          <circle cx="344" cy="290" r="15" fill="#2b2118"/>
          <circle cx="344" cy="262" r="6" fill="#7c3d12"/><circle cx="344" cy="318" r="6" fill="#7c3d12"/>
          <circle cx="316" cy="290" r="6" fill="#7c3d12"/><circle cx="372" cy="290" r="6" fill="#7c3d12"/>
        </g>
        <!-- paquímetro medindo a peça -->
        <g>
          <rect x="238" y="196" width="252" height="17" rx="3" fill="#c9ced6" stroke="#5b6068" stroke-width="2.5"/>
          <path d="M252 213 v-8 M276 213 v-8 M300 213 v-8 M324 213 v-8 M348 213 v-8 M372 213 v-8 M396 213 v-8 M420 213 v-8 M444 213 v-8 M468 213 v-8" stroke="#5b6068" stroke-width="2"/>
          <path d="M252 213 v34 h14" fill="none" stroke="#9aa1ab" stroke-width="8"/>
          <rect x="386" y="190" width="42" height="29" rx="3" fill="#a9aeb6" stroke="#5b6068" stroke-width="2.5"/>
          <path d="M398 219 v28 h-14" fill="none" stroke="#9aa1ab" stroke-width="8"/>
          <circle cx="407" cy="204" r="5" fill="#5b6068"/>
        </g>
        <!-- bancada de madeira -->
        <g>
          <rect x="0" y="342" width="520" height="26" fill="#6b4c2e"/>
          <rect x="0" y="368" width="520" height="24" fill="#5f4226"/>
          <rect x="0" y="392" width="520" height="24" fill="#543b22"/>
          <rect x="0" y="416" width="520" height="54" fill="#46311c"/>
          <path d="M0 342 H520" stroke="#2b1d0f" stroke-width="4"/>
          <rect x="36" y="416" width="26" height="54" fill="#33240f"/>
          <rect x="458" y="416" width="26" height="54" fill="#33240f"/>
        </g>
        <!-- peças já inspecionadas sobre a bancada -->
        <g>
          <circle cx="86" cy="330" r="15" fill="#8f979f" stroke="#454b52" stroke-width="3"/>
          <circle cx="86" cy="330" r="6" fill="#2b2118"/>
          <circle cx="448" cy="332" r="13" fill="#8f979f" stroke="#454b52" stroke-width="3"/>
          <circle cx="448" cy="332" r="5" fill="#2b2118"/>
        </g>
      </svg>
      <p class="legenda">O molde é o seu schema; cada payload é uma peça que
      acabou de sair dele. O paquímetro mede a cobertura de campos, e a ficha
      ao lado recebe o carimbo — aprovado ou reprovado, com o caminho exato
      de cada defeito.</p>
    </div>

    <section class="ficha" aria-label="Ficha de inspeção">
      <h2>Ficha de inspeção</h2>
      <p class="sub">Cole o molde (schema, subconjunto documentado) e as peças
      (payloads, um objeto ou uma lista). A inspeção roda aqui mesmo, na sua
      máquina — nenhum dado é enviado para fora.</p>

      <label for="schema">Molde — schema JSON</label>
      <textarea id="schema" spellcheck="false"></textarea>

      <label for="payloads">Peças — payloads JSON (objeto ou lista)</label>
      <textarea id="payloads" spellcheck="false"></textarea>

      <div class="acoes">
        <button id="inspecionar" type="button">Fundir e inspecionar</button>
        <button id="exemplo" type="button" class="secundario">Restaurar o exemplo</button>
      </div>
      <div id="erro" role="alert"></div>
      <div id="resultado" aria-live="polite"></div>
    </section>
  </div>

  <footer class="rodape">
    Subconjunto de schema aceito: <code>type</code>, <code>required</code>,
    <code>properties</code>, <code>items</code>, <code>enum</code>,
    <code>format</code> (email, date, date-time, uuid, uri) e
    <code>additionalProperties</code>. Qualquer outra palavra-chave é recusada
    com erro claro. No terminal: <code>bin/ara417 demo</code> ·
    <code>bin/ara417 scan schema.json payloads.json</code> ·
    API local em <code>/api/validate</code>. ARA 417 Molde — MIT, allyxzs.
  </footer>
</div>

<script>
"use strict";
const $ = (id) => document.getElementById(id);
function esc(s) {
  return String(s).replace(/[&<>"']/g, (c) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"
  }[c]));
}
function mostrarErro(msg) {
  const e = $("erro");
  e.textContent = msg;
  e.style.display = msg ? "block" : "none";
}
async function carregarExemplo() {
  const r = await fetch("/api/demo");
  const d = await r.json();
  $("schema").value = JSON.stringify(d.schema, null, 2);
  $("payloads").value = JSON.stringify(d.payloads, null, 2);
  render(d.relatorio);
}
function render(rep) {
  let html = "";
  for (const p of rep.resultados) {
    const ok = p.valido;
    html += '<div class="peca"><span class="carimbo ' + (ok ? "ok" : "ruim") + '">' +
      (ok ? "APROVADO" : "REPROVADO") + "</span>";
    html += "<h3>Peça " + (p.indice + 1) + "</h3>";
    if (ok) {
      html += "<p>Sem defeitos: coube no molde.</p>";
    } else {
      html += "<ul>";
      for (const v of p.violacoes) {
        html += "<li><code>" + esc(v.caminho) + "</code> — " + esc(v.mensagem) +
          " (esperado: " + esc(v.esperado) + "; encontrado: " + esc(v.encontrado) + ")</li>";
      }
      html += "</ul>";
    }
    html += "</div>";
  }
  const d = rep.drift;
  html += '<div class="drift"><h3>Drift — as peças × o molde</h3>';
  let linhas = "";
  for (const f of d.campos_novos)
    linhas += "<p>Campo novo fora do molde: <code>" + esc(f.caminho) + "</code> em " + f.payloads + " payload(s).</p>";
  for (const f of d.obrigatorios_ausentes)
    linhas += "<p>Obrigatório ausente: <code>" + esc(f.caminho) + "</code> em " + f.payloads + " payload(s).</p>";
  for (const t of d.tipos_mudados)
    linhas += "<p>Tipo mudado: <code>" + esc(t.caminho) + "</code> é " + esc(t.tipo_no_molde) +
      " no molde; observado: " + esc(t.tipos_observados.join(", ")) + ".</p>";
  for (const f of d.nunca_exercitados)
    linhas += "<p>Nunca exercitado: <code>" + esc(f) + "</code>.</p>";
  html += linhas || "<p>Nenhum desvio: as peças seguem o molde.</p>";
  html += "</div>";

  const c = rep.cobertura;
  const pct = c.percentual.toFixed(1).replace(".", ",");
  html += '<div class="paquimetro"><div class="rotulo">Paquímetro — cobertura de campos</div>' +
    '<div class="regua"><div class="cursor" id="cursor"></div><div class="marcas"></div></div>' +
    '<div class="valor">' + c.campos_exercitados + " de " + c.campos_no_molde +
    " campos do molde exercitados (" + pct + "%) · " + rep.validos + " aprovada(s), " +
    rep.invalidos + " reprovada(s), " + rep.total_violacoes + " violação(ões) no lote.</div></div>";
  $("resultado").innerHTML = html;
  requestAnimationFrame(() => { $("cursor").style.width = c.percentual + "%"; });
}
$("inspecionar").addEventListener("click", async () => {
  mostrarErro("");
  let schema, payloads;
  try { schema = JSON.parse($("schema").value); }
  catch (e) { mostrarErro("O molde não é JSON válido: " + e.message); return; }
  try { payloads = JSON.parse($("payloads").value); }
  catch (e) { mostrarErro("As peças não são JSON válido: " + e.message); return; }
  if (!Array.isArray(payloads)) payloads = [payloads];
  const r = await fetch("/api/validate", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ schema: schema, payloads: payloads })
  });
  const d = await r.json();
  if (!r.ok) { mostrarErro(d.erro || ("erro " + r.status)); return; }
  render(d);
});
$("exemplo").addEventListener("click", () => { mostrarErro(""); carregarExemplo(); });
carregarExemplo();
</script>
</body>
</html>
`
