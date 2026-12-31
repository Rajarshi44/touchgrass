// cvlook.js: choosing how CVs and letters look. The words stay the same in every theme.
"use strict";

async function cvWithLook() {
  await cvPage();
  const { look, themes } = await api("/api/cv/look");
  const el = document.createElement("section");
  el.className = "card";
  el.style.marginTop = "24px";
  el.innerHTML = `<h2>How it looks</h2><p class="small muted">Used for every CV and letter touchgrass makes. All themes are one column of real text, so tracking systems can read them.</p>
    <div class="looks"><form id="look">
      <div class="themes" role="radiogroup" aria-label="Theme">${themes.map((t) => `<label class="theme"><input type="radio" name="theme" value="${esc(t.key)}" ${t.key === (look.theme || "clean") ? "checked" : ""}><span><b>${esc(t.label)}</b><span class="small muted">${esc(t.for)}</span></span></label>`).join("")}</div>
      <div class="fields"><div class="field"><label for="lk-accent">Accent colour</label><div class="row"><input id="lk-accent" type="color"><button type="button" class="link" id="lk-own">Use the theme's own</button></div></div>
        <div class="field"><label for="lk-paper">Paper</label><select id="lk-paper"><option value="a4">A4</option><option value="letter" ${look.paper === "letter" ? "selected" : ""}>US Letter</option></select></div></div>
      <button class="primary" type="submit" style="margin-top:14px">Use this look</button></form>
      <div class="paper"><iframe title="Preview of your CV" sandbox tabindex="-1"></iframe></div></div>`;
  main().append(el);
  let accent = look.accent || "";
  const now = () => ({ theme: $("[name=theme]:checked", el).value, accent, paper: $("#lk-paper").value });
  const own = () => themes.find((t) => t.key === now().theme).accent;
  const frame = $("iframe", el), box = $(".paper", el);
  const fit = () => { const k = box.clientWidth / 794; frame.style.transform = `scale(${k})`; box.style.height = 1123 * k + "px"; };
  const show = async () => {
    $("#lk-accent").value = accent || own();
    frame.srcdoc = (await post("/api/cv/look/preview", now())).html;
    fit();
  };
  $("#look").onchange = (e) => { if (e.target.id === "lk-accent") accent = e.target.value; show().catch((x) => toast(x.message, true)); };
  $("#lk-own").onclick = () => { accent = ""; show(); };
  $("#look").onsubmit = (e) => { e.preventDefault(); busy(e.submitter, "Saving", async () => { await post("/api/cv/look", now()); toast("Saved. The next CV or letter uses it."); }); };
  new ResizeObserver(fit).observe(box);
  await show();
}
