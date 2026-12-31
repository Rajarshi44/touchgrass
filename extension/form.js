// touchgrass form reader and filler. Runs inside the application page.
// It reads what the form asks, fills the values touchgrass planned, and
// clicks the buttons it is told to. It never touches password fields.
(() => {
  if (window.__tg) return;
  const clean = (s) => (s || "").replace(/\s+/g, " ").trim();
  const text = (el) => {
    let t = clean(el ? el.innerText || el.textContent : "");
    if (t.length < 400 && el && el.querySelector) for (const b of el.querySelectorAll("[data-tg-badge]")) t = clean(t.replace(clean(b.textContent), b.dataset.tgBadge));
    if (/^\*\s*\S/.test(t) && el.querySelector && el.querySelector('[data-tg-badge=" *"]')) t = t.slice(1).trim() + (/[*✱＊]$/.test(t) ? "" : " *"); // the mark stood before the words
    return t;
  };
  // A little box beside a label that says "required" or "任意" is a mark, like the star, and no
  // part of the question: "Visa sponsorship [required]" does not ask whether one is required.
  const MUST = /^[(（[]?(required|mandatory|必須|必填|필수|pflichtfeld|pflicht|erforderlich|obligatoire|obligatorio|obrigatório|obbligatorio|verplicht|wymagane|obligatorisk|obligatoriskt|pakollinen)[)）\]]?$/i;
  const MAY = /^[(（[]?(optional|任意|选填|선택|freiwillig|facultatif|opcional|facoltativo|optioneel|opcjonalne|valgfritt|valfritt|vapaaehtoinen)[)）\]]?$/i;
  function markBadges() {
    for (const e of all("span, em, small, sup, abbr, i, b, strong, div, p")) {
      if (e.firstElementChild || e.dataset.tgBadge !== undefined || e.textContent.length > 24) continue;
      const t = clean(e.textContent);
      if (MUST.test(t)) e.dataset.tgBadge = " *"; else if (MAY.test(t)) e.dataset.tgBadge = "";
    }
  }
  const visible = (el) => {
    if (!el || !el.isConnected) return false;
    const r = el.getBoundingClientRect();
    const st = getComputedStyle(el);
    return (r.width > 0 || r.height > 0) && st.visibility !== "hidden" && st.display !== "none";
  };
  // Pages built from web components keep their fields inside open shadow roots, where the page's
  // own querySelector does not look. These four do.
  let known = null;
  const roots = () => {
    if (known) return known;
    known = [document];
    for (let i = 0; i < known.length; i++) for (const e of known[i].querySelectorAll("*")) if (e.shadowRoot) known.push(e.shadowRoot);
    setTimeout(() => { known = null; }, 0);
    return known;
  };
  const all = (sel) => roots().flatMap((r) => [...r.querySelectorAll(sel)]);
  const at = (id) => all('[data-tg="' + id + '"]')[0];
  const home = (el) => { const r = el.getRootNode(); return r.querySelector ? r : document; };
  const byId = (el, id) => home(el).getElementById(id) || document.getElementById(id);
  // File inputs and custom radios are often hidden behind a styled button.
  const shown = (el) => visible(el) || visible(el.closest("label")) || visible(el.parentElement);

  // A field that offers a list as somebody types, and where it shows what was picked.
  const typeahead = (el) => el.getAttribute("role") === "combobox" || !!el.closest('[class*="select__"]') || el.getAttribute("aria-autocomplete") === "list" && !!el.closest('[class*="__control"], [aria-haspopup=listbox]');
  const CHOSEN = '[class*="single-value"], [class*="singleValue"]';

  // What a label says, without the choices of a dropdown that stands inside it.
  function textWithout(wrap) {
    const inner = [...wrap.querySelectorAll("select, textarea, [role=listbox], " + CHOSEN)];
    if (!inner.length) return text(wrap);
    let t = "";
    const walk = document.createTreeWalker(wrap, NodeFilter.SHOW_TEXT);
    while (walk.nextNode()) if (!inner.some((x) => x.contains(walk.currentNode)) && visible(walk.currentNode.parentElement)) t += walk.currentNode.textContent + " ";
    return clean(t);
  }

  function labelOf(el) {
    if (el.id) {
      const l = home(el).querySelector('label[for="' + CSS.escape(el.id) + '"]');
      if (l && text(l)) return l.contains(el) && textWithout(l) || text(l);
    }
    const by = el.getAttribute("aria-labelledby");
    if (by) {
      const t = clean(by.split(/\s+/).map((id) => text(byId(el, id))).join(" "));
      if (t) return t;
    }
    if (el.getAttribute("aria-label")) return clean(el.getAttribute("aria-label"));
    const wrap = el.closest("label");
    if (wrap && textWithout(wrap)) return textWithout(wrap);
    const group = el.parentElement && el.parentElement.closest("[aria-labelledby]"); // a box around this one field that carries its name
    if (group && !/^(radio|checkbox)$/.test(el.type) && home(group) === home(el) && [...group.querySelectorAll(ANY)].filter(shown).length === 1) {
      const t = clean(group.getAttribute("aria-labelledby").split(/\s+/).map((id) => text(byId(el, id))).join(" "));
      if (t && !group.matches("[role=dialog], form, section, main")) return t;
    }
    if (el.type === "checkbox" && el.parentElement && el.parentElement.querySelectorAll(ANY).length === 1 && text(el.parentElement)) return text(el.parentElement);
    const ph = clean(el.getAttribute("placeholder"));
    if (/\*$|\(optional\)$/i.test(ph)) return ph; // only a question carries such a mark
    const asked = questionOf(el);
    return (!asked || asked === ph) && nameBox(el) || asked || ph || clean(el.name);
  }

  // Two boxes under the one heading "Name", told apart by nothing but a grey example or the
  // name in the code. In Japan, China and Korea the family name stands first.
  function nameBox(el) {
    if (el.tagName !== "INPUT" || !/^(text)?$/.test(el.type)) return "";
    for (let c = el.parentElement, i = 0; c && i < 6; c = c.parentElement, i++) {
      const pair = [...c.querySelectorAll(ANY)].filter(shown);
      if (pair.length > 2) return "";
      const head = pair.length === 2 && [...c.parentElement.children].find((x) => x !== c && visible(x) && !x.querySelector(ANY) && x.compareDocumentPosition(c) & Node.DOCUMENT_POSITION_FOLLOWING);
      if (!head) continue;
      const said = text(head), star = REQUIRED.test(said) ? " *" : "", all = said.replace(REQUIRED, "").trim(), word = all.replace(/\s*[（(][^）)]*[）)]\s*$/, "");
      const roman = /ローマ字|英字|アルファベット|roman|latin/i.test(all);
      const east = /^(お?名前|氏名|이름|성명|姓名)$/.test(word), kana = /^(フリガナ|ふりがな|カナ|かな)$/.test(word);
      if (!east && !kana && !/^(your |full )?name$/i.test(word)) return "";
      const last = /last|family|surname|\bsei\b/i.test(el.name), first = /first|given|\bmei\b/i.test(el.name);
      if (!last && !first && (roman || !east && !kana)) return "";
      const which = last || !first && el === pair[0] && !roman ? "Last name" : "First name";
      return which + (kana ? " (" + word + ")" : "") + (roman ? " (Roman letters)" : "") + star;
    }
    return "";
  }

  // Words that stand loose before an element, with no tag of their own: "<p>Your CV *<br><input>".
  function looseText(c) {
    let t = "";
    for (let s = c.previousSibling; s; s = s.previousSibling) {
      if (s.nodeType === 1 && (s.matches(ANY) || s.querySelector(ANY) || s.matches(DRAWN) || s.querySelector(DRAWN))) break;
      if (s.nodeType === 3 || s.nodeType === 1 && /^(B|STRONG|EM|I|SPAN|SMALL|ABBR)$/.test(s.tagName) && visible(s)) t = s.textContent + " " + t;
    }
    t = clean(t);
    return t.length > 2 && t.length < 400 && /\p{L}{2}/u.test(t) && !BARE.test(t) ? t : "";
  }

  const ANY = 'input:not([type=hidden]):not([type=submit]):not([type=button]), select, textarea';
  const DRAWN = "[role=combobox], [role=listbox], [aria-haspopup=listbox]"; // a dropdown is another question, not a label
  const NAMED = 'h1, h2, h3, h4, h5, h6, label, legend, dt, [class*="label" i], [class*="question" i]';
  const TITLE = "h1, h2, h3, h4, h5, h6, label, legend, dt";
  const LIMIT = /^(please )?(keep|limit) (it|your|the|all|responses?|answers?)\b|^(max(imum)?|up to|at most)\b/i;
  // Words on a button or beside a file field that say nothing about which file.
  const BARE = /^[^\p{L}\p{N}]*((attach|upload|browse|choose|select|add|drop|drag|file-?inputs?|files?|no|selected|chosen|your|an?|the|here|or|and|to|from|computer|device|required|optional|必須|任意|(添付)?(資料|ファイル)を?(選択|添付|アップロード|ドロップ)(する|してください)?|ここに)[^\p{L}\p{N}]*)*$/iu;
  // A note on the size or the type of a file, which says nothing about which file is meant.
  const FILENOTE = /file size|file (extension|type|format)s?|\d ?MB\b|ファイル形式|PDF.{0,8}で|taille max|dateigr[öo](ß|ss)e|dateiformat/i;
  const CVWORD = /r[eé]sum[eé]|\bcv\b|curriculum|lebenslauf|bewerbung|anschreiben|letter|lettre|portfolio|履歴書|経歴書|書類/i;
  const MISTER = /^(mr|mrs|ms|miss|mx|dr|prof|sir|madam|herr|frau|divers|m|mme|mlle|dhr|mevr|sr|sra)\.?( ?dr\.?)?$|^-*\s*(none)?\s*-*$/i;
  // What an empty dropdown shows in place of an answer.
  const SHOWN = /^(please )?(select|choose|pick)( (an?|one|the|your))?( (option|value|item|one|answer))?[^\p{L}\p{N}]*$|^-+ ?\p{L}+ ?-+$|^(bitte (aus)?w[äa]hlen|(veuillez )?(choisir|s[ée]lectionner|s[ée]lectionnez|choisissez)( une option)?|(por favor )?(selecciona|seleccione|seleccionar|elige|elija|selecione|selecionar|escolha)( una? (opci[óo]n|op[çc][ãa]o))?|seleziona(re)?|scegli|(maak een keuze|kies|selecteer)( een optie)?|wybierz|v[äa]lj|velg|v[æa]lg|valitse|選択してください|選択|선택(하세요)?|请选择)[^\p{L}\p{N}]*$/iu;

  // The question a field (or a radio group) answers: the text that stands before it, as a
  // reader sees it, and never the text of another question.
  function questionOf(el) {
    const group = /^(radio|checkbox)$/.test(el.type || "") && el.name ? el.name : "";
    const same = (x) => x === el || (!!group && x.name === group);
    const others = (c) => [...c.querySelectorAll(ANY)].some((x) => !same(x) && shown(x));
    const mine = new Set(); // what names one choice ("Yes") is not the question
    if (group) for (const x of home(el).querySelectorAll('[name="' + CSS.escape(group) + '"]')) for (const id of (x.getAttribute("aria-labelledby") || "").split(/\s+/)) if (id) mine.add(byId(el, id));
    const choice = (l) => mine.has(l) || !!(l.control && /^(radio|checkbox)$/.test(l.control.type));
    const fs = el.closest("fieldset");
    const legend = fs && fs.querySelector("legend");
    if (legend && text(legend) && !others(fs)) return text(legend);
    let c = el, small = "";
    for (let i = 0; i < 7 && c && c.parentNode && c !== document.body; i++, c = c.parentElement) {
      if (i && others(c)) break;
      let near = "", blocked = false;
      const loose = looseText(c);
      if (loose && [...c.parentNode.childNodes].some((x) => x.nodeType === 3 && clean(x.textContent).length > 2)) return loose;
      for (let s = c.previousElementSibling; s; s = s.previousElementSibling) {
        const inside = s.matches(ANY) ? [s] : [...s.querySelectorAll(ANY)];
        if (inside.some((x) => !same(x) && shown(x)) || s.matches(DRAWN) || s.querySelector(DRAWN)) { blocked = true; break; }
        const t = text(s);
        if (!visible(s) || !t || t.length > 700 || inside.length || choice(s) || BARE.test(t) || SHOWN.test(t) || /error/i.test(s.className)) continue;
        if (/^[(（][^)）]*[)）]$/.test(t)) continue; // "(at most 100 MB)"
        if (/^※/.test(t) || el.type === "file" && FILENOTE.test(t) && !CVWORD.test(t)) { small = t + " " + small; continue; } // a note under the heading
        const over = s.previousElementSibling; // "Describe a project…" over a smaller "Keep it to 250 words"
        if (!s.matches(TITLE) && over && over.matches("h1, h2, h3, h4, h5, h6") && (/[?*:]$/.test(text(over)) || text(over).length > 40 || LIMIT.test(t))) { near = text(over) + " " + t; break; }
        const h = s.matches(NAMED) ? s : [...s.querySelectorAll(NAMED)].find((x) => text(x) && !choice(x) && x.dataset.tgBadge === undefined);
        if (h) { const word = text(h); near = !REQUIRED.test(word) && REQUIRED.test(t) && t.replace(REQUIRED, "").trim() === word ? t : word; break; }
        near = near || t;
      }
      if (near) return i && el.placeholder && others(c.parentNode) ? clean(el.placeholder) : small ? near.replace(REQUIRED, "").trim() + " " + clean(small) + (REQUIRED.test(near) ? " *" : "") : near; // a heading over many fields is no question
      if (blocked) break;
    }
    const own = rowLabel(el, same) || clean(small);
    if (own) return own;
    c = el.parentElement;
    for (let i = 0; i < 5 && c; i++, c = c.parentElement) {
      for (const l of c.querySelectorAll('label, legend, [class*="label"], [class*="question"], [class*="Label"], [class*="Question"]')) {
        if (l.contains(el) || ofAnother(l, el) || !text(l) || l.querySelector("input,select,textarea") || choice(l) || (l.control && !same(l.control)) || BARE.test(text(l))) continue;
        if (l.compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING) return text(l); // it stands before the field
      }
    }
    if (legend) return text(legend);
    const host = home(el).host; // inside a component: its question may stand outside, before it
    return host ? questionOf(host) : "";
  }

  // A heading that already names other boxes ("16th birthday reached" over Yes and No) is not this one's.
  const ofAnother = (l, el) => !!l.id && [...home(l).querySelectorAll('[aria-labelledby~="' + CSS.escape(l.id) + '"]')].some((x) => !x.contains(el));

  // The label of the row a field stands in, when the row holds at most one more thing to pick:
  // "Mr/Ms" before a first name, the country code before a phone number, the unit after an amount.
  function rowLabel(el, same) {
    for (let c = el.parentElement, i = 0; c && i < 14 && c !== document.body && c.tagName !== "FORM"; c = c.parentElement, i++) {
      const asks = [...c.querySelectorAll(ANY + ", " + DRAWN)].filter((x) => !same(x) && shown(x) && !x.contains(el) && !el.contains(x));
      if (asks.filter((x) => !asks.some((y) => y !== x && y.contains(x))).length > 1) return "";
      if (c.tagName === "TR") {
        for (let tr = c, line = 1; tr; tr = tr.previousElementSibling, line++) { // an address over three rows is named in the first
          const th = tr.querySelector("th");
          if (th && !BARE.test(text(th))) return line > 1 ? text(th).replace(REQUIRED, "").trim() + " (line " + line + ")" + (REQUIRED.test(text(c.querySelector("th"))) ? " *" : "") : text(th);
          if (!th) return "";
        }
      }
      for (const l of c.querySelectorAll('label, legend, th, [class*="label" i]')) {
        if (l.contains(el) || ofAnother(l, el) || !text(l) || text(l).length > 300 || BARE.test(text(l)) || l.querySelector(ANY) || l.control && !same(l.control) && !asks.includes(l.control)) continue;
        if (l.compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING) return text(l);
      }
    }
    return "";
  }

  // Dropdown libraries hide the real select and draw a box beside it, with a search field of its
  // own. The two are one question.
  const lib = (el) => el.selectize || el.tomselect; // these two keep the choices in the script
  const choicesOf = (el) => lib(el) ? Object.entries(lib(el).options).map(([key, o]) => ({ key, name: clean(String(o[lib(el).settings.labelField] || o.text || o.name || "").replace(/<[^>]+>/g, " ")) })).filter((o) => o.name && o.key !== "") : [];
  const drawnAfter = (el) => el && el.tagName === "SELECT" && el.nextElementSibling && el.nextElementSibling.matches(".select2, .select2-container") ? el.nextElementSibling : null;
  // A list of countries for a phone number keeps each code beside the name.
  const optText = (o) => { const c = o.dataset.callingCode || o.dataset.dialCode || o.dataset.phoneCode, t = text(o); return c && !t.includes("+") ? t + " (+" + c.replace(/\D/g, "") + ")" : t; };
  const readable = (el) => !!lib(el) || [...el.options].filter((o) => o.value !== "").length > 0;
  function selectBehind(el) {
    if (el.tagName !== "INPUT" || !/^(text|search)$/.test(el.type)) return null;
    for (let c = el.parentElement, i = 0; c && i < 6; c = c.parentElement, i++) {
      if ([...c.querySelectorAll(ANY)].some((x) => x !== el && x.tagName !== "SELECT" && shown(x))) return null;
      const all = [...c.querySelectorAll("select")];
      if (all.length) return all.length === 1 && !visible(all[0]) && !all[0].contains(el) ? all[0] : null;
    }
    return null;
  }
  function boxOf(select) {
    for (let c = select.parentElement, i = 0; c && i < 3; c = c.parentElement, i++) {
      const hit = [...c.querySelectorAll("input")].find((x) => selectBehind(x) === select);
      if (hit) return hit;
    }
    return null;
  }

  // The box about cookies asks about cookies, not about the applicant.
  const COOKIE = '[id*="cookie" i], [class*="cookie" i], [id*="onetrust" i], [id*="usercentrics" i], [id*="didomi" i], [id*="cybot" i], [id*="consent-banner" i], [class*="consent-banner" i], [class*="ccm-modal"], [class*="ccm-widget"], [class*="cmp-"]';
  function cookieBox(el) {
    for (let c = el.closest(COOKIE); c; c = c.parentElement && c.parentElement.closest(COOKIE))
      if (!/^(BODY|HTML|FORM|MAIN)$/.test(c.tagName) && !c.querySelector("input[type=file], input[type=email]")) return true;
    return false;
  }

  // "Type the characters you see". Only a person may answer that.
  const TOKEN = /^(g-recaptcha|h-captcha|cf-turnstile|frc-captcha)/i; // where a check keeps its own result
  const typedCheck = (el) => el.tagName === "INPUT" && /^(text|tel|number)$/.test(el.type) && (!!el.closest('[class*="captcha" i], [id*="captcha" i]') || /captcha/i.test(el.name) || /^captcha\b/i.test(el.placeholder));

  const EMPTY = /^(select|choose|please (select|choose)|pick|search|--|$)/i;

  // The question of a drawn dropdown, without the value it shows.
  function boxLabel(el) {
    const l = el.id && home(el).querySelector('label[for="' + CSS.escape(el.id) + '"]');
    if (l && text(l)) return text(l);
    const by = (el.getAttribute("aria-labelledby") || "").split(/\s+/).filter((id) => id && id !== el.id && !el.contains(byId(el, id))); // what stands inside it is its value
    const said = clean(by.map((id) => text(byId(el, id))).join(" ")), now = text(el);
    if (said && now && said !== now && said.endsWith(" " + now)) return said.slice(0, -now.length).trim(); // "Country United States"
    return said || clean(el.getAttribute("aria-label")) || questionOf(el);
  }

  // Under one heading "Address" stand the street, the code and the town, told apart only by the
  // grey words in each. A second line without such words is no place for the whole address again.
  function addressParts(fields) {
    const seen = {};
    for (const f of fields) {
      const bare = f.label.replace(REQUIRED, "").trim(), star = REQUIRED.test(f.label) ? " *" : "";
      if (!/^(home |postal |street |mailing )?(address|adresse|adres|adress|anschrift|direcci[óo]n|domicilio|endere[çc]o|morada|indirizzo|osoite|住所)$/i.test(bare) || !/^(text|tel|select|combobox)$/.test(f.kind)) continue;
      const grey = f.placeholder || "";
      if (f.kind === "select" && f.options.length > 150) f.label = "Country" + star;
      else if (grey && !/[\d@]|e\.g|\bex\b|z\. ?b/i.test(grey) && !SHOWN.test(grey) && fields.filter((g) => g.label.replace(REQUIRED, "").trim() === bare || g.addressed === bare).length > 1) { f.addressed = bare; f.label = grey + star; }
      else if (seen[bare] = (seen[bare] || 0) + 1, seen[bare] > 1) f.label = bare + " (line " + seen[bare] + ")" + star;
    }
    for (const f of fields) delete f.addressed;
  }

  // The small print under a field: "Up to 400 characters", "PDF only".
  function hintOf(el) {
    const by = (el.getAttribute("aria-describedby") || "").split(/\s+/).filter(Boolean).map((id) => text(byId(el, id))).join(" ");
    let near = "";
    for (let s = el.nextElementSibling, i = 0; s && i < 3 && !near; s = s.nextElementSibling, i++) {
      if (s.matches(ANY + ", label, button") || s.querySelector(ANY)) break;
      if (visible(s) && text(s).length < 200) near = text(s);
    }
    return clean(by + " " + (by.includes(near) ? "" : near)).slice(0, 300);
  }

  // What the site says is wrong with this one answer.
  const ERR = '[role=alert], [class*="error" i], [class*="invalid" i], [id*="error" i]';
  function errorOf(el) {
    const named = (el.getAttribute("aria-errormessage") || "").split(/\s+/).concat((el.getAttribute("aria-describedby") || "").split(/\s+/)).filter(Boolean).map((id) => byId(el, id));
    for (const k of [el.id, el.name]) if (k) named.push(byId(el, k + "-error"), byId(el, k + "_error"), byId(el, "error-" + k));
    const hit = named.find((x) => x && visible(x) && (x.matches(ERR) || el.getAttribute("aria-invalid") === "true") && text(x));
    if (hit) return text(hit).slice(0, 200);
    for (let c = el, i = 0; c && i < 3; c = c.parentElement, i++) {
      if (i && [...c.querySelectorAll(ANY)].some((x) => x !== el && x.name !== el.name && shown(x))) break;
      for (let s = c.nextElementSibling; s && !s.matches(ANY) && !s.querySelector(ANY) && !s.matches("label"); s = s.nextElementSibling)
        if (s.matches(ERR) && visible(s) && text(s)) return text(s).slice(0, 200);
    }
    return "";
  }

  const REQUIRED = /[*✱＊]\s*$|\(required\)|(^|[\s(（［[])(required|必須|必填|필수|pflichtfeld|obligatoire|obligatorio|obrigatório|verplicht|wymagane)[)）］\]]?\s*$/iu;
  const isRequired = (el, label) =>
    el.required || el.getAttribute("aria-required") === "true" || REQUIRED.test(label) || badge(el) || starred(el);
  // The star may be printed by the style sheet, where no text shows it.
  const starred = (el) => [...(el.labels || [])].some((l) => [l, ...l.children].some((x) => ["::before", "::after"].some((side) => /^["'\s]*[*✱＊]["'\s]*$/.test(getComputedStyle(x, side).content))));
  // "Required" kept beside the label: in its class, or in an attribute the style sheet prints.
  function badge(el) {
    for (let c = el.parentElement, i = 0; c && i < 6; c = c.parentElement, i++) {
      if ([...c.querySelectorAll(ANY)].some((x) => x !== el && !(el.name && x.name === el.name) && shown(x))) return false;
      if (c.matches('[data-required="true"]') || c.querySelector('[data-required="true"], label.required, legend.required, th.required')) return true;
    }
    return false;
  }

  const bareWords = (s) => s.toLowerCase().replace(/[^\p{L}\p{N}]+/gu, " ").trim();

  // "(+91)" printed beside a phone field: the code is already given.
  function codeBeside(el) {
    for (let c = el.parentElement, i = 0; c && i < 6 && c !== document.body; c = c.parentElement, i++) {
      if ([...c.querySelectorAll(ANY)].some((x) => x !== el && visible(x) && x.type !== "hidden")) return "";
      const codes = [...c.querySelectorAll("span, div, b, label, button")].filter((x) => !x.children.length && visible(x)).map((x) => /^\(?(\+\d{1,4})\)?$/.exec(text(x))).filter(Boolean).map((m) => m[1]);
      if (codes.length) return new Set(codes).size === 1 ? codes[0] : "";
    }
    return "";
  }

  // Radio buttons without a name belong together when they stand together.
  function circle(el) {
    if (el.name) return null;
    let c = el.parentElement;
    while (c && c !== document.body && c.querySelectorAll("input[type=radio]").length < 2) c = c.parentElement;
    return c && c !== document.body ? c : null;
  }
  const siblings = (el) => { const c = el.type === "radio" && circle(el); return c ? [...c.querySelectorAll("input[type=radio]:not([name])")] : [...home(el).querySelectorAll('input[name="' + CSS.escape(el.name) + '"]')]; };

  // The words between a short question and its choices.
  function smallPrint(el) {
    const box = el.closest('[role=group], fieldset, [class*="form-control"], [class*="form-group"], [class*="field"]');
    const said = box && [...box.querySelectorAll('[class*="help" i], [class*="hint" i], [class*="description" i]')].find((x) => visible(x) && text(x) && !x.querySelector(ANY) && x.compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING);
    return said ? text(said).slice(0, 400) : "";
  }

  // "Office policy" says little; the question itself is in the small print over the choices.
  function inFull(el, label) {
    if (/[?？]/.test(label) || label.length > 120) return label;
    const box = el.closest('[role=group], fieldset, [class*="form-control"], [class*="form-group"], [class*="field"]');
    if (!box) return label;
    const said = [...box.querySelectorAll('[class*="help" i], [class*="hint" i], [class*="description" i]')].filter((x) => visible(x) && !x.querySelector(ANY) && x.compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING).map(text).find((t) => /[?？]/.test(t) && t.length < 600);
    return said ? label.replace(/[\s*]+$/, "") + ": " + said + (/\*\s*$/.test(label) ? " *" : "") : label;
  }

  // Some pages draw a dropdown from plain boxes and keep the answer in a hidden field, without
  // telling anybody what it is. Name its parts, so that it is read and filled like the others.
  function nameDrawn() {
    for (const h of document.querySelectorAll("input[type=hidden][name]")) {
      const box = h.parentElement;
      if (h.value || !box || box.tagName === "FORM" || box.querySelector(ANY + ", [role=combobox], [role=radiogroup], button[aria-haspopup]") || box.querySelectorAll("input[type=hidden]").length > 1) continue;
      const head = [...box.children].find((x) => x !== h && visible(x) && text(x) && text(x).length < 160);
      if (!head) continue;
      let list = [...box.children].find((x) => x !== h && x !== head && !visible(x) && clean(x.textContent));
      while (list && list.children.length === 1) list = list.children[0];
      if (!list || list.children.length < 2 || [...list.children].some((o) => !clean(o.textContent) || clean(o.textContent).length > 120)) continue;
      if (!list.id) list.id = "tg-list-" + counter++;
      list.setAttribute("role", "listbox");
      for (const o of list.children) o.setAttribute("role", "option");
      head.setAttribute("role", "combobox");
      head.setAttribute("aria-controls", list.id);
      if (!EMPTY.test(text(head))) head.setAttribute("aria-label", text(head)); // the box shows its own question
    }
  }

  // One row of a table of choices: "German" down the side, "None / Basic / Good" across the top.
  function gridOf(el) {
    if (el.type !== "radio" || !el.name) return null;
    const same = siblings(el);
    if (same.length < 2) return null;
    const ids = same.map((x) => (x.getAttribute("aria-labelledby") || "").split(/\s+/).filter(Boolean));
    const both = ids[0].filter((id) => ids.every((l) => l.includes(id)));
    const words = (l) => clean(l.map((id) => text(byId(el, id))).join(" "));
    const table = el.closest("table, [role=grid], [role=table]");
    const title = table ? clean((table.getAttribute("aria-labelledby") || "").split(/\s+/).map((id) => text(byId(el, id))).join(" ")) || clean(table.getAttribute("aria-label")) || text(table.querySelector("caption")) || questionOf(table) : "";
    const row = (r) => (title && title !== r ? title.replace(/[\s*:]+$/, "") + ": " : "") + r + (/\*/.test(title) && !/\*/.test(r) ? " *" : "");
    if (both.length && ids.every((l) => l.length > both.length)) return { row: row(words(both)), option: words(ids[same.indexOf(el)].filter((id) => !both.includes(id))) };
    const tr = el.closest("tr"), td = el.closest("td, th");
    if (!table || !tr || !td || !table.rows || same.some((x) => x.closest("tr") !== tr) || el.closest("label") && text(el.closest("label"))) return null;
    const top = [...table.rows].find((r) => r !== tr && r.cells.length === tr.cells.length && !r.querySelector(ANY));
    if (!top || !text(tr.cells[0]) || !text(top.cells[td.cellIndex])) return null;
    return { row: row(text(tr.cells[0])), option: text(top.cells[td.cellIndex]) };
  }
  function choiceText(r) {
    const grid = gridOf(r);
    return grid && grid.option || text((r.id && home(r).querySelector('label[for="' + CSS.escape(r.id) + '"]')) || r.closest("label")) || clean(r.getAttribute("aria-label")) || r.value;
  }

  // A block about another person: a referee, somebody to call in an emergency.
  const OTHER = /\breferees?\b|\breferences?\b(?! ?(number|no\b|code|id\b|:|#))|\breferrer\b|emergency contact|in case of emergency|next of kin|\bguardian\b|referenz(en|geber|person)|notfallkontakt|r[ée]f[ée]rent|personnes? [àa] contacter|r[ée]f[ée]rences professionnelles|referencias?\b|contacto de emergencia|refer[êe]ncias|referenti|referenties|noodcontact|osoba do kontaktu|推薦者|緊急連絡先/i;
  function otherPerson(el) {
    const fs = el.closest("fieldset"), legend = fs && fs.querySelector("legend");
    if (legend && OTHER.test(text(legend)) && fs.querySelectorAll(ANY).length > 1) return text(legend);
    const heads = all("h1, h2, h3, h4, h5, h6, legend").filter((h) => visible(h) && home(h) === home(el) && h.compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING);
    const last = heads[heads.length - 1];
    return last && last.tagName !== "H1" && text(last).length < 90 && OTHER.test(text(last)) ? text(last) : "";
  }

  // "Year", "Month" and "Day" say nothing without the question they belong to.
  const PART = /^(year|month|day|yyyy|mm|dd|jahr|monat|tag|ann[ée]e|mois|jour|a[ñn]o|mes|d[íi]a|jaar|maand|dag|anno|mese|giorno|ano|m[êe]s|dia|rok|miesi[ąa]c|dzie[ńn]|年|月|日)$/i;
  function partOf(el) {
    for (let c = el.parentElement, i = 0; c && i < 9; c = c.parentElement, i++) {
      const l = c.tagName === "FIELDSET" ? c.querySelector("legend") : c.tagName === "TR" ? c.querySelector("th") : c.previousElementSibling && (c.previousElementSibling.matches(NAMED) || visible(c.previousElementSibling) && !c.previousElementSibling.querySelector(ANY + ", " + DRAWN) && !c.previousElementSibling.matches(ANY) && text(c.previousElementSibling).length < 60) ? c.previousElementSibling : [...c.children].find((x) => x.matches(NAMED) && !x.control && !x.contains(el));
      if (l && /\p{L}/u.test(text(l)) && !PART.test(text(l))) return text(l).replace(/\s*(required|optional|必須|任意)$/i, "");
    }
    return "";
  }

  let counter = 0; // ids stay unique across pages of one form
  function scan() {
    markBadges();
    nameDrawn();
    const fields = [];
    const groups = {};
    const nodes = all("input, textarea, select");
    for (const el of nodes) {
      const type = (el.getAttribute("type") || el.tagName).toLowerCase();
      if (["hidden", "submit", "button", "image", "reset", "password", "search"].includes(type)) continue;
      if (el.disabled || !shown(el)) continue;
      const away = drawnAfter(el) && readable(el) && visible(drawnAfter(el)) ? null : el.closest('[aria-hidden="true"]');
      if (away && (type !== "file" || away !== el && away.matches('[role=dialog], [class*="modal" i]') && el.dataset.tgMenu !== "1")) continue;
      if (TOKEN.test(el.name || el.id) || cookieBox(el) || typedCheck(el)) continue;
      if (el.hidden && /^(text|tel|email|number)$/.test(type)) continue; // the page keeps something there for itself
      const behind = selectBehind(el), before = el.closest(".select2-container")?.previousElementSibling;
      if (behind && readable(behind) || drawnAfter(before) && readable(before)) continue; // the select was read
      if (el.tagName === "SELECT" && !visible(el) && !readable(el) && boxOf(el)) continue; // its box will be
      if (!el.dataset.tg) el.dataset.tg = "f" + counter++;
      if (type === "radio" || (type === "checkbox" && el.name && home(el).querySelectorAll('input[type=checkbox][name="' + CSS.escape(el.name) + '"]').length > 1)) {
        const ring = circle(el);
        if (ring && !ring.dataset.tgRing) ring.dataset.tgRing = "r" + counter++;
        const key = type + ":" + (el.name || ring && ring.dataset.tgRing || questionOf(el));
        let g = groups[key];
        if (!g) {
          g = groups[key] = { id: el.dataset.tg, kind: type === "radio" ? "radio" : "checkboxes", label: gridOf(el)?.row || inFull(el, questionOf(ring || el) || clean(el.name)), name: el.name, required: false, options: [], value: "" };
          fields.push(g);
        }
        const own = choiceText(el);
        g.options.push(own);
        g.required = g.required || isRequired(el, g.label);
        g.error = g.error || errorOf(el) || undefined;
        if (el.checked) g.value = own;
        if (!g.hint && !/[?？]/.test(g.label)) g.hint = smallPrint(el) || undefined;
        continue;
      }
      if (sideForm(el)) continue;
      let label = labelOf(el);
      if (el.tagName === "SELECT" && /name|nom\b/i.test(label) && [...el.options].every((o) => !o.value || MISTER.test(clean(o.text)))) label = "Salutation"; // it shares the line of the first name
      if (/(leave|keep) (this|it)( field)? (blank|empty)|do not fill|(feld|dieses) .{0,12}(leer|frei) lassen|laissez.{0,12}vide|laat .{0,12}leeg|dej[ae] .{0,14}(vac[ií]o|en blanco)/i.test(label)) continue; // a trap for robots; people never see it
      if (!label && el.tagName === "SELECT" && el.options.length && PART.test(text(el.options[0]))) { // three boxes that only say "Year", "Month" and "Day"
        const row = el.closest("tr, fieldset, [role=group]"), word = text(el.options[0]);
        const twin = row ? [...row.querySelectorAll("select")].filter((x) => x.options.length && text(x.options[0]) === word) : [];
        const of = partOf(el);
        label = twin.length === 2 ? (twin[0] === el ? "From: " : "To: ") + word + (REQUIRED.test(of) ? " *" : "") : (of ? of.replace(REQUIRED, "").trim() + ": " : "") + word + (REQUIRED.test(of) ? " *" : "");
      } else if (el.tagName === "SELECT" && el.options.length && PART.test(text(el.options[0])) && !PART.test(label.replace(/[\s*]+$/, "")) && !label.includes(text(el.options[0])) &&
        [...(el.parentElement.parentElement || el.parentElement).querySelectorAll("select")].filter((x) => x.options.length && PART.test(text(x.options[0]))).length > 1) {
        label = label.replace(REQUIRED, "").trim() + ": " + text(el.options[0]) + (REQUIRED.test(label) ? " *" : ""); // "Start date" stands once before a year and a month
      } else if (PART.test(label.replace(/[\s*]+$/, ""))) { const of = partOf(el); if (of) label = of.replace(REQUIRED, "").trim() + ": " + label + (REQUIRED.test(of) && !REQUIRED.test(label) ? " *" : ""); }
      if (/^(text|tel|input)$/.test(type) && /^[^\p{L}]*(address|住所)/iu.test(label) && /\d{3}-\d{4}/.test(el.placeholder)) label = "Postal code" + (REQUIRED.test(label) ? " *" : "");
      const whose = /^(text|email|tel|input|url)$/.test(type) ? otherPerson(el) : "";
      if (whose && !OTHER.test(label)) label = whose + ": " + label;
      if (el.tagName === "SELECT" || el.tagName === "TEXTAREA" || el.getAttribute("role") === "combobox") label = inFull(el, label);
      const f = { id: el.dataset.tg, label, name: el.name || home(el).host?.getAttribute("name") || "", auto: (el.getAttribute("autocomplete") || "").toLowerCase().split(/\s+/).pop().replace(/^(on|off)$/, ""), required: isRequired(el, label), options: [], value: "" };
      if (el.tagName === "SELECT") {
        f.kind = "select";
        f.options = [...el.options].filter((o, i) => o.value !== "" || i && text(o)).map(optText).filter((t) => t && !/^(select|choose|please select|--)/i.test(t) && !SHOWN.test(t));
        f.value = el.selectedIndex > 0 ? optText(el.options[el.selectedIndex]) : "";
        const box = !visible(el) && boxOf(el);
        if (box && isRequired(box, label)) f.required = true;
        if (lib(el)) {
          f.options = choicesOf(el).map((o) => o.name);
          if (!f.options.length) f.kind = "combobox"; // it looks the choices up as somebody types
          const now = [].concat(lib(el).getValue()).filter(Boolean);
          f.value = now.map((v) => (choicesOf(el).find((o) => o.key === String(v)) || {}).name || v).join("; ");
        }
      } else if (el.tagName === "TEXTAREA") {
        f.kind = "textarea";
        f.value = el.value;
      } else if (type === "file") {
        f.kind = "file";
        f.name = el.name || el.id || "";
        if (!label) { // nothing but a button beside it: "Upload resume"
          const go = [el.nextElementSibling, el.previousElementSibling].find((x) => x && visible(x) && (x.matches("button, [role=button]") || x.querySelector("button")));
          label = f.label = go ? text(go) : "";
        }
        if (BARE.test(label)) { // only a button's word: the heading says which file
          const group = el.closest("[role=group][aria-labelledby], [role=group][aria-label]");
          const said = group ? clean((group.getAttribute("aria-labelledby") || "").split(/\s+/).map((id) => text(byId(el, id))).join(" ")) || clean(group.getAttribute("aria-label")) : questionOf(el);
          if (said) { f.label = said; f.required = isRequired(el, said); }
        }
        f.value = el.files && el.files.length ? el.files[0].name : "";
        f.accept = el.getAttribute("accept") || "";
      } else if (type === "checkbox") {
        f.kind = "checkbox";
        f.value = el.checked ? "yes" : "";
      } else if (typeahead(el)) {
        f.kind = "combobox";
        const shown = el.closest('[class*="select__control"], [aria-haspopup=listbox], [class*="control"]');
        f.value = shown ? text(shown.querySelector(CHOSEN)) : "";
      } else {
        f.kind = ["email", "tel", "url", "number", "date"].includes(type) ? type : "text";
        f.value = el.value;
        f.prefix = codeBeside(el) || undefined;
      }
      if (el.maxLength > 0) f.max = el.maxLength;
      const wrong = errorOf(el);
      if (wrong) f.error = wrong;
      if (el.form && !el.form.noValidate && el.matches(":user-invalid")) f.blocked = clean(el.validationMessage); // the browser itself holds the form back
      if (/^(numeric|decimal)$/.test(el.inputMode) && f.kind === "text") f.digits = true;
      const ph = clean(el.getAttribute("placeholder"));
      if (type === "month") f.placeholder = "yyyy-mm";
      else if (ph && ph !== label) f.placeholder = ph.slice(0, 120);
      const hint = hintOf(el);
      if (hint) f.hint = hint;
      fields.push(f);
    }
    // Dropdowns drawn as a box or a button that opens a list.
    for (const el of all('[role=combobox]:not(input):not(select), button[aria-haspopup=listbox]')) {
      if (!visible(el) || el.closest('[aria-hidden="true"]') || el.querySelector("input:not([type=hidden])") || cookieBox(el)) continue;
      const behind = el.closest(".select2-container")?.previousElementSibling;
      if (drawnAfter(behind) && readable(behind)) continue;
      const label = boxLabel(el).replace(/[,:\s]+([^,:]*)$/, (all, last) => SHOWN.test(last) || last && last === text(el) ? "" : all); // "Salutation, please choose"
      if (!label || fields.some((f) => bareWords(f.label) === bareWords(label))) continue; // a real field behind it was read already
      if (!el.dataset.tg) el.dataset.tg = "f" + counter++;
      const list = byId(el, el.getAttribute("aria-controls") || el.getAttribute("aria-owns") || "");
      const now = text(el) === label ? "" : text(el);
      fields.push({ id: el.dataset.tg, kind: "combobox", label, name: el.getAttribute("name") || home(el).host?.getAttribute("name") || "", required: isRequired(el, label),
        options: list ? [...list.querySelectorAll("[role=option]")].map((o) => clean(o.textContent)).filter((t) => t && !SHOWN.test(t)) : [], value: EMPTY.test(now) || SHOWN.test(now) ? "" : now });
    }
    // Choices drawn as buttons (Yes / No pills) instead of real radio inputs.
    for (const g of all('[role=radiogroup]')) {
      const opts = [...g.querySelectorAll('[role=radio]')].filter((o) => o.tagName !== "INPUT" && visible(o));
      if (!opts.length || g.querySelector("input[type=radio]") || cookieBox(g)) continue;
      if (!g.dataset.tg) g.dataset.tg = "f" + counter++;
      const by = g.getAttribute("aria-labelledby");
      const label = (by && clean(by.split(/\s+/).map((id) => text(byId(g, id))).join(" "))) || clean(g.getAttribute("aria-label")) || questionOf(g);
      const hidden = g.parentElement && g.parentElement.querySelector("input[type=hidden]");
      const on = opts.find((o) => o.getAttribute("aria-checked") === "true");
      fields.push({ id: g.dataset.tg, kind: "radio", label, name: g.dataset.name || (hidden && hidden.name) || "", required: g.getAttribute("aria-required") === "true" || /\*\s*$/.test(label), options: opts.map(text), value: on ? text(on) : "" });
    }
    // "Add your CV [Select]": the file field comes only once the button is pressed.
    for (const b of all("button[aria-haspopup]")) {
      if (!visible(b) || cookieBox(b)) continue;
      const by = (b.getAttribute("aria-labelledby") || "").split(/\s+/).filter(Boolean).map((id) => text(byId(b, id))).join(" ");
      const label = clean(by) || clean(b.getAttribute("aria-label")) || questionOf(b);
      if (!/r[eé]sum[eé]\b|\bcv\b|curriculum|lebenslauf|cover letter/i.test(label) || label.length > 90 || fields.some((f) => f.kind === "file" && f.label === label)) continue;
      if (!b.dataset.tg) b.dataset.tg = "f" + counter++;
      fields.push({ id: b.dataset.tg, kind: "file", label, name: "", required: b.getAttribute("aria-required") === "true" || REQUIRED.test(label), options: [], value: "" });
    }
    addressParts(fields);
    // "Please answer every question unless it says optional."
    if (/(answer|complete|fill in|fill out) (every|all)( of)?( the)? (questions?|fields?)[^.]{0,20}(unless|except)|(all|every) (fields?|questions?) (are|is|must be) (required|mandatory|answered|completed)[^.]{0,20}(unless|except)/i.test(text(document.body).slice(0, 20000)))
      for (const f of fields) if (f.kind !== "checkbox" && f.kind !== "file" && !/optional/i.test(f.label + " " + (f.hint || ""))) f.required = true;
    return { url: location.href, title: document.title, fields, ...signals() };
  }

  function buttons() {
    const real = [...all('button, input[type=submit], input[type=button], [role=button], a')];
    // Buttons drawn from other elements, such as <ukg-button> or a div with a click handler.
    const drawn = [...all('[onclick], [class*="button" i], [class*="btn" i]')].concat(all("*").filter((e) => /-.*button|button.*-/i.test(e.tagName)));
    return [...new Set(real.concat(drawn))].filter(visible);
  }
  const slotted = (b) => [...b.querySelectorAll("slot")].flatMap((x) => x.assignedNodes()).map((n) => n.textContent).join(" "); // words the page hands to a component's button
  const btnText = (b) => clean(b.innerText || b.value || b.getAttribute("aria-label") || slotted(b) || "").replace(/[\u2018\u2019]/g, "'").replace(/^[^\p{L}\p{N}]+(?=\p{L})|[\s→›»>]+$/gu, "");

  // What the buttons say, in the languages most careers pages are written in.
  const WORDS = {
    apply: /^(apply|apply (now|here|online|today)|apply (for|to) (this |the )?(job|position|role|vacancy|opening)|i'?m interested|apply manually|(log ?in|sign ?in|register) (and|to|&) apply|logg? ?inn? og søk|start (your |my )?application|(jetzt |online |hier |direkt )?bewerben|(zum |online-?)?bewerbungsformular( ausfüllen| öffnen| starten)?|online-?bewerbung( starten)?|zur bewerbung|jetzt bewerben!?|postuler( maintenant| en ligne| ici)?|postuler à (cette offre|ce poste)|je postule|solliciteer( nu| direct| hier)?|solliciteren|(postular|postúlate|postularme|inscribirme|inscríbete|aplicar)( ahora)?|solicitar( empleo| ahora)?|candidat(i|ati|ar-se|e-se)( ora| agora)?|ansök( nu| här)?|sök( här| nu)?|(logga in och )?sök (jobbet|tjänsten)|søk( på)?( stillingen| jobben| her| nå)?|søg (jobbet|stillingen|her)|ansøg( nu| her)?|hae (paikkaa|työpaikkaa|tehtävää|nyt)|jätä hakemus|aplikuj( teraz| tutaj)?|odpovědět( na (inzerát|nabídku))?|mám zájem|jelentkezem|jelentkezés|aplică( acum)?|(hemen )?başvur|応募(する|はこちら|フォームへ|画面へ(進む)?)?|この求人に応募(する)?|エントリー(する)?|(立即|马上)?申请|(立即)?投递(简历)?|(입사)?지원(하기)?)$/iu,
    more: /^(add (an? |another |more |new )*(job|position|role|employer|employment|work( experience| history)?|experience|previous job)s?|weitere[rns]? (position|stelle|berufserfahrung|t[äa]tigkeit) hinzuf[üu]gen|ajouter (une? )?(autre )?(exp[ée]rience|poste|emploi)( professionnelle)?|a[ñn]adir (otr[oa] )?(experiencia|puesto|empleo)|(nog een )?(functie|werkervaring|baan) toevoegen|adicionar (outr[oa] )?(experi[êe]ncia|cargo)|aggiungi (un.altra )?(esperienza|posizione))$/iu,
    next: /^(next|continue|start|begin|let.s (go|start)|proceed|(proceed|go|continue) to (the )?(next (step|page)|confirmation( page| screen)?|review|summary|check)|(check|review|confirm) (your |my |the )?(answers|details|entries|application|input|contents?)|next question|zur (zusammenfassung|[üu]bersicht|pr[üu]fung)|angaben pr[üu]fen|v[ée]rifier( (mes|vos) r[ée]ponses)?|revisar|rever|controleren|controlla|入力内容(を|の)確認(する)?|確認画面(へ|に)(進む)?|save and continue|save & continue|next step|review|weiter|nächster schritt|zu[mr] nächsten (schritt|seite)|nächste seite|étape suivante|volgende stap|siguiente paso|następny krok|seuraava|další|suivant|continuer|volgende|verder|siguiente|continuar|avanti|continua|próximo|seguinte|nästa|neste|næste|dalej|次へ|次に進む|確認(する|画面へ)?|下一步|다음)$/iu,
    submit: /^((submit|send)( (it|this|now|off))?|(submit|send)( in)? (my |your |the |this )?(job )?(application|form|application form|details|cv|resume|entry|registration|answers)( now)?|complete (my |your |the )?(entry|registration)|この内容で(送信|応募)(する)?|apply|apply now|finish|complete application|(finish|complete) (my |your |the )?application|(meine |ihre |deine )?(bewerbung )?(jetzt |nun )?(absenden|abschicken|senden|einreichen)|jetzt bewerben|envoyer( (ma|votre|la) candidature)?|soumettre( (ma|votre|la) candidature)?|postuler|(je )?valide[rz]? (ma |votre |la )?candidature|lähetä( hakemus)?|odeslat( (přihlášku|žádost|formulář))?|(mijn |je |uw )?(sollicitatie )?(versturen|verzenden|verstuur|verzend|indienen)|(verstuur|verzend) (mijn |je |uw |de |deze )?sollicitatie|solliciteer|enviar( (mi |la |minha |a )?(solicitud|candidatura|inscripción))?|invia( (la )?(tua |mia )?(candidatura|domanda))?|skicka( (in )?ansökan| in)?|send( inn)? (søknad(en)?|ansøgning(en)?)|wyślij( (aplikację|zgłoszenie))?|応募する|送信(する)?|(提交|发送)(申请|简历)?|(지원서 )?제출(하기)?)$/iu,
  };

  // "OK" closes cookie banners too, so it goes on only where it stands in a form with a question.
  const pressable = (which) => buttons().filter((b) => !cookieBox(b)).filter((b) => (WORDS[which].test(btnText(b)) && !sideForm(b)) || which === "next" && /^(ok|okay)$/i.test(btnText(b)) && b.closest("form") && [...b.closest("form").querySelectorAll(ANY)].some(shown));
  const find = (which) => pressable(which)[0];

  // The only button that sends the form, whatever it says ("Proceed to confirmation").
  const NOT_SEND = /search|log ?in|sign ?in|back|cancel|reset|clear|upload|browse|attach|choose|close|language|filter|such|suche|zur[üu]ck|abbrechen|retour|annuler|atr[áa]s|cancelar|voltar|indietro|annulla|terug|wstecz/i;
  function lone() {
    const forms = [...document.forms].filter((f) => visible(f) && !sideForm(f) && [...f.querySelectorAll(ANY)].filter(shown).length);
    const hits = forms.flatMap((f) => [...f.querySelectorAll("button, input[type=submit]")].filter((b) => b.type === "submit" && visible(b) && !b.disabled && btnText(b) && !NOT_SEND.test(btnText(b))));
    if (hits.length === 1) return hits[0];
    // "Apply for this position" under the last question sends the form; over the first it opens it.
    const asked = all(ANY).filter((e) => shown(e) && !sideForm(e) && !cookieBox(e));
    if (asked.length < 3) return undefined;
    return pressable("apply").find((b) => asked[asked.length - 1].compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING);
  }

  // A small form beside the application: "Email me new jobs". It is not the application.
  const SIDE = /job ?(alert|agent|abo)|jobs? by e-?mail|notify me|newsletter|new (jobs|openings|vacancies)|subscri|powiadomie|nowa oferta|ofert[ay]? pracy drog|stellenabo|neue stellen|alertes? (emploi|e-?mail)|nouvelles offres|alertas? de (empleo|emprego|vagas|trabajo)|nuevas ofertas|novas vagas|vacature-?alert|nieuwe vacatures|avvisi di lavoro|nuove offerte|jobbevakning|求人(メール|通知)/i;
  function sideForm(el) {
    const f = el.closest("form");
    if (!f || f.querySelector("input[type=file], textarea")) return false;
    const asks = [...f.querySelectorAll(ANY)].filter((x) => shown(x) && !/^(checkbox|radio)$/.test(x.type));
    if (!asks.length || asks.length > 12) return false;
    const go = [...f.querySelectorAll("button, input[type=submit]")].filter(visible).map(btnText);
    if (go.some((t) => WORDS.apply.test(t) || WORDS.next.test(t) || /applicat|bewerb|candidat|sollicit|zg[łl]oszen|応募/i.test(t))) return false;
    if (asks.length > 3) return SIDE.test(text(f).slice(0, 200)); // "Job alert: choose the categories, the places …"
    const over = f.previousElementSibling, box = f.parentElement;
    const near = text(f) + " " + go.join(" ") + " " + (box && box !== document.body && box.querySelectorAll("form").length === 1 && text(box).length < 600 ? text(box) : over ? text(over) : "");
    return SIDE.test(near) || /newsletter|subscri|job.?alert/i.test([f.id, f.getAttribute("name"), f.getAttribute("action"), ...asks.map((x) => x.name)].join(" "));
  }

  function signals() {
    const inside = roots().slice(1).flatMap((r) => [...r.children]).filter((x) => !/^(STYLE|SCRIPT|SLOT)$/.test(x.tagName) && visible(x)).map(text).join(" ");
    const body = (text(document.body) + " " + inside).slice(0, 20000);
    const frames = all("iframe").filter(visible).map((f) => f.src || "");
    // An invisible reCAPTCHA badge does not block; a checkbox or challenge does.
    // A whole page that only asks whether a person is there.
    const wall = /^(just a moment|attention required|security check|access denied|human verification|are you a robot)/i.test(document.title) ||
      body.length < 700 && /verify (that )?you are (a )?human|checking your browser|security check|unusual traffic|are you a robot|not a robot/i.test(body);
    const captcha = wall || all("input").some((e) => visible(e) && typedCheck(e)) || frames.some((s) => /recaptcha\/(api2|enterprise)\/(anchor|bframe)/.test(s) && !/size=invisible/.test(s)) ||
      frames.some((s) => /hcaptcha\.com/.test(s) && !/size=invisible/.test(s)) || frames.some((s) => /challenges\.cloudflare\.com|captcha-delivery\.com|arkoselabs\.com|funcaptcha\.com|captcha\.px-cloud\.net/.test(s));
    const login = all("input[type=password]").some(visible);
    const errors = [...all('[role=alert], [class*="error" i], [class*="invalid" i], [aria-invalid="true"], [id$="-error" i], [id$="_error" i]')]
      .filter((e) => visible(e) && [...e.querySelectorAll(ANY)].filter(visible).length < 2) // a class such as "no-errors" on the whole form is no message
      .map(text).filter((t) => t && t.length < 300).slice(0, 8);
    // A form inside a frame: the company's page shows the form of its hiring system.
    const frame = [...document.querySelectorAll("iframe")].filter((f) => visible(f) && f.offsetHeight > 200 && f.offsetWidth > 250 && /^https?:/.test(f.src) &&
      !/captcha|cloudflare|youtube|vimeo|indeed\.com|linkedin\.com|twitter\.com|google\.com\/maps|doubleclick|facebook|intercom|hotjar/i.test(f.src)).sort((a, b) => b.offsetHeight * b.offsetWidth - a.offsetHeight * a.offsetWidth)[0];
    const top = body.slice(0, 3000);
    const asks = all("input:not([type=hidden])").filter((e) => visible(e) && !sideForm(e) && !cookieBox(e));
    const send = find("submit") || !find("next") && lone();
    // "Unfortunately we cannot process your application, please try again" is a fault, not a no.
    const lost = /(unable to|cannot|can.t|could ?n.t|could not|failed to|not able to) (be )?(process|submit|send|sav|complet|upload|receiv|record|accept)[^.]{0,60}(application|form|request|file|cv|resume)|application[^.]{0,20}(could not|couldn.t|cannot|can.t|was not|wasn.t|has not been|failed to) (be )?(process|submit|sent|send|sav|complet|receiv|record)|(try|submit|apply|versuchen sie es)( it)? (again|erneut|later|noch einmal)|réessayer|inténtalo de nuevo|vuelve a intentarlo|もう一度/i.test(top);
    return {
      // A code sent by email or text message has to be typed in to finish.
      code: asks.length > 0 && asks.length < 9 && asks.some((e) => /one-time-code/.test(e.autocomplete || "") || /code|コード|код|kod\b/i.test(labelOf(e))) &&
        /(security|verification|confirmation|one-time|access|passcode|6-digit|8-character)[ -]?(code|pin)|code (that )?(we|was|has been) (just )?(sent|emailed|texted)|we (just |have )?(sent|emailed|texted)[^.]{0,60}\bcode\b|(bestätigungs|sicherheits|verifizierungs)code|code de (vérification|sécurité|confirmation)|código de (verificación|seguridad|confirmación|verificação|segurança)|認証コード|確認コード|kod weryfikacyjny/i.test(top),
      closed: asks.length === 0 && /no longer (accepting|available|open|active|taking)|(position|job|role|vacancy) (has been|is|was) (now )?(filled|closed|removed)|applications? (are|is|have|has) (now )?(been )?closed|job (you are looking for|posting) (is|has|no)[^.]{0,30}(expired|closed|exist)|(stelle|position) ist (nicht mehr|bereits)|offre (n.est plus|pourvue|expirée)|募集(は)?(を)?終了|nieaktualn|(rekrutacja|nab[óo]r)[^.!?]{0,60}(zako[ńn]czon|zamkni[ęe])|nie przyjmujemy (ju[żz] )?(zg[łl]osze|aplikacji)|bewerbungsfrist[^.!?]{0,30}(abgelaufen|vorbei)|(stelle|position|ausschreibung)[^.!?]{0,40}(bereits |inzwischen |schon )?besetzt|bewerbungen[^.!?]{0,30}nicht mehr|(poste|offre)[^.!?]{0,30}([ée]t[ée] pourvu|cl[ôo]tur|expir)|candidatures? (sont |est )?(d[ée]sormais |maintenant )?(closes?|cl[ôo]tur[ée]e?s?|termin[ée]e?s?)|(proceso|oferta|vacante|plazo)[^.!?]{0,60}(cerrad[oa]|finalizad[oa]|cubierta|caducad[oa])|(vaga|recrutamento|candidaturas?|prazo)[^.!?]{0,60}(encerrad[oa]s?|preenchida|terminou|terminad[oa]s?)|(selezione|candidature|posizione)[^.!?]{0,60}(chius[ae]|scadut[ae]|terminat[ae]|coperta)|(vacature|functie|sollicitatie)[^.!?]{0,40}(gesloten|vervuld|verlopen)|ans[öo]kningstiden[^.!?]{0,20}(gått ut|slut)|recruitment (for this (role|position|job) )?(has |is )?(now )?(ended|closed|finished)|applications? closed (on|in)/i.test(top),
      already: /you(’|')?(ve| have) already (applied|submitted)|already (applied|submitted an application) (for|to) this|duplicate application|bereits (auf diese stelle )?beworben|déjà postulé|ya (te )?has (inscrito|postulado|aplicado)|応募済み/i.test(top),
      turned: asks.length === 0 && !lost && /(unfortunately|we regret|we.re sorry|leider|malheureusement|lamentablemente|niestety)[^.]{0,200}(not (be )?(mov|proceed|progress|consider|able|select|eligible|qualif)|(do|did|does|are|were) not|don.t|cannot|can.t|unable|no longer|nicht|pas|nie\b)/i.test(top),
      busy: !!send && (send.disabled || send.getAttribute("aria-disabled") === "true") && /upload|reading|parsing|processing|analy[sz]ing|please wait|wird (hochgeladen|gelesen)|en cours|loading/i.test(body),
      // "Your application has not been sent. Please correct the following", often on a page of its own.
      refused: /application\b[^.!?]{0,60}\b(has not been|was not|wasn.t|hasn.t been|is not|could not be|couldn.t be) (yet )?(sent|submitted|received|accepted)|problems? with your application|(please )?(correct|fix|check) the (following|highlighted|marked) (errors?|fields?|problems?)|sollicitatie is (nog )?niet (verstuurd|verzonden|ontvangen)|bewerbung (wurde|konnte|ist) (noch )?nicht[^.!?]{0,20}(gesendet|versendet|abgeschickt|[üu]bermittelt)|candidature n.a pas ([ée]t[ée]|pu [êe]tre)[^.!?]{0,20}(envoy|transmis)|(solicitud|candidatura) no (se )?(ha|pudo|fue)[^.!?]{0,20}(enviad|env[íi]o|enviar)|candidatura non [èe] stata inviata|candidatura (ainda )?n[ãa]o (foi|p[ôo]de ser)[^.!?]{0,20}(enviad|submetid|recebid)|(aplikacja|zg[łl]oszenie) nie zosta[łl]|送信(でき|され)(ませんでした|ていません)/i.test(top),
      captcha, login, errors, frame: frame ? frame.src : "",
      broken: /internal server error|something went wrong|bad gateway|service (is )?(temporarily )?unavailable|too many requests|(was|were|is) not saved|gateway time-?out|unexpected error/i.test(top) || asks.length === 0 && lost,
      submit: !!send,
      lone: !!send && !find("submit"), // not known to be the last button
      next: !!find("next"),
      apply: !!find("apply"),
      confirmation: !lost && /thank(s| you) for your (message|submission|details)\b|\byour (message|details|form|submission) (has|have|was|were)( been)? (now |successfully )?(sent|submitted|received)\b/i.test(body) || asks.length === 0 && !lost && body.length < 1500 && /^[^.!?。]{0,60}\b(thanks|thank you|danke|merci|gracias|bedankt|dank je|dank u|grazie|obrigad[oa]|takk|tack|dzi[ęe]kujemy)\b|^.{0,40}ありがとうございま/im.test(headText()) && !/(confirm|verify|activate) your (e-?mail|application|address)|no longer|closed|filled|sorry|unfortunately|\bbut\b|error|wrong|not (been )?(sent|submitted|saved)|leider|malheureusement|helaas|lamentablemente/i.test(body) || /\bwe(.ve| have)? (got|received) (it|your (application|details|cv|resume))\b/i.test(top) || /(your|the) application\b[^.!?\n]{0,90}\b(has been|was|is) (now |successfully )?(submitted|received|sent|delivered)\b/i.test(top) || /thank(s| you) for (applying|your application|your interest)|(your |the )?(application( form)?|entry|registration) (has been |was |is )?(now |successfully )?(submitted|received|sent|completed)|we(’|')?ve received your application|successfully (submitted|applied)|your application is (on its way|complete)|dank für (ihre|deine) bewerbung|bewerbung (wurde |ist )?(erfolgreich )?(übermittelt|gesendet|versendet|eingegangen)|merci (pour|d.avoir)[^.]{0,30}(candidature|postulé)|candidature (a (bien )?été |bien )?(envoyée|reçue|transmise)|bedankt voor (je|uw|jouw) sollicitatie|sollicitatie (is )?(goed )?(verzonden|verstuurd|ontvangen)|gracias por (aplicar|postular|tu (solicitud|candidatura))|(solicitud|candidatura) (ha sido |foi )?(enviada|recibida|recebida)|grazie per (la tua candidatura|esserti candidat)|candidatura (è stata )?inviata|tack för din ansökan|takk for (din )?søknad|tak for din ansøgning|ご応募(いただき)?.{0,6}ありがとう|応募(が|を)?(完了|受け付け)|(sua |a )?candidatura (foi |j[áa] foi )?(enviada|recebida|submetida)( com sucesso)?|(aplikacja|zg[łl]oszenie) zosta[łl][ao]? (wys[łl]an|przyj[ęe]t)|(申请|投递)(已)?(提交)?成功|지원(이|서가)? ?(완료|접수)/i.test(body),
      text: body.slice(0, 4000),
    };
  }

  // What the page says first: its heading, or else its first words.
  const headText = () => { const h = [...document.querySelectorAll("h1, h2, h3")].find((x) => visible(x) && /thank|dank|merci|gracias|grazie|obrigad|takk|tack|dzi|ありがとう/i.test(text(x))); return h ? text(h) : text(document.querySelector("main") || document.body).slice(0, 120); };

  const setNative = (el, v) => {
    const proto = el.tagName === "TEXTAREA" ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
    Object.getOwnPropertyDescriptor(proto, "value").set.call(el, v);
    el.dispatchEvent(new Event("input", { bubbles: true }));
    el.dispatchEvent(new Event("change", { bubbles: true }));
  };
  const norm = (s) => clean(s).toLowerCase().replace(/[^\p{L}\p{N} ]/gu, "");
  function best(options, want) {
    const w = norm(want);
    if (!w) return undefined;
    // whole words only: "No" is not the start of "None of these" or "Not sure"
    const words = (s) => " " + norm(s).replace(/\s+/g, " ").trim() + " ";
    const mine = words(want);
    const exact = options.find((o) => norm(o) === w);
    if (exact) return exact;
    const [first, ...rest] = String(want).split(",").map(words).filter((x) => x.trim()); // "Dublin, Ireland" is "Dublin, County Dublin, Ireland", never "Dublin, Ohio"
    if (rest.length) {
      const fit = options.filter((o) => words(o).startsWith(first) && rest.every((x) => words(o).includes(x)));
      if (fit.length === 1) return fit[0];
    }
    return options.find((o) => words(o).startsWith(mine)) || options.find((o) => words(o).includes(mine)) || options.find((o) => norm(o) && mine.includes(words(o)));
  }
  const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

  async function fillOne(id, value) {
    const el = at(id);
    if (!el) return "field is gone";
    const type = (el.getAttribute("type") || el.tagName).toLowerCase();
    if (type === "password") return "password fields are left to you";
    if (el.getAttribute("role") === "radiogroup") {
      const opts = [...el.querySelectorAll('[role=radio]')].filter(visible);
      const pick = best(opts.map(text), Array.isArray(value) ? value[0] : value);
      const o = opts.find((x) => text(x) === pick);
      if (!o) return "no option like " + value;
      if (o.getAttribute("aria-checked") !== "true") o.click();
      return "";
    }
    if (type === "radio" || type === "checkbox" && el.name && home(el).querySelectorAll('input[type=checkbox][name="' + CSS.escape(el.name) + '"]').length > 1) {
      const group = siblings(el);
      const wants = Array.isArray(value) ? value : [value];
      let hit = 0;
      for (const w of wants) {
        const labels = group.map((r) => choiceText(r));
        const pick = best(labels, w);
        const r = group[labels.indexOf(pick)];
        if (r) { if (!r.checked) (r.closest("label") || r).click(); if (!r.checked) r.click(); hit++; }
      }
      return hit ? "" : "no option like " + wants.join(", ");
    }
    if (type === "checkbox") {
      const want = value === true || /^(yes|true|on|1|checked)$/i.test(String(value));
      if (el.checked !== want) el.click();
      return el.checked === want ? "" : "could not tick it";
    }
    el.scrollIntoView({ block: "center" });
    el.focus();
    if (el.tagName === "SELECT" && lib(el)) {
      const box = lib(el), want = [String(value)].concat(String(value).includes(",") ? String(value).split(",")[0].trim() : []);
      for (const w of want) {
        for (let i = 0; i < 16; i++) {
          const all = choicesOf(el), hit = all.find((o) => o.name === best(all.map((x) => x.name), value));
          if (hit) {
            box.setValue(hit.key);
            if (box.close) box.close();
            return [].concat(box.getValue()).map(String).includes(hit.key) ? "" : "could not pick " + value;
          }
          if (i === 0) { // some lists are fetched as somebody types
            if (box.setTextboxValue) box.setTextboxValue(w);
            if (box.onSearchChange) box.onSearchChange(w); else if (box.load) box.load(w);
          }
          await sleep(200);
        }
      }
      if (box.setTextboxValue) box.setTextboxValue("");
      return "no option like " + value;
    }
    if (el.tagName === "SELECT") {
      const opts = [...el.options];
      const pick = best(opts.map(optText), value);
      const o = opts.find((x) => optText(x) === pick);
      if (!o) return "no option like " + value;
      el.value = o.value;
      el.dispatchEvent(new Event("input", { bubbles: true }));
      el.dispatchEvent(new Event("change", { bubbles: true }));
      if (window.jQuery && !visible(el)) try { window.jQuery(el).trigger("chosen:updated"); } catch { /* the box beside it keeps its old words; the answer is in */ }
      return "";
    }
    if (el.tagName !== "INPUT" && el.tagName !== "TEXTAREA") { // a drawn dropdown: open it, pick, check
      const was = text(el);
      el.click();
      for (let i = 0; i < 12; i++) {
        await sleep(150);
        const list = byId(el, el.getAttribute("aria-controls") || el.getAttribute("aria-owns") || "");
        const opts = (list ? [...list.querySelectorAll("[role=option]")] : all("[role=option]")).filter(visible);
        const o = opts.find((x) => text(x) === best(opts.map(text), value));
        if (o) {
          const picked = text(o);
          o.dispatchEvent(new MouseEvent("mousedown", { bubbles: true }));
          o.click();
          await sleep(150);
          return text(el) !== was || text(el).includes(picked) ? "" : "could not pick " + value;
        }
        if (i === 3 && !opts.length) el.dispatchEvent(new MouseEvent("mousedown", { bubbles: true }));
      }
      return "no option like " + value;
    }
    if (typeahead(el)) {
      const taken = () => { const box = el.closest('[class*="select__control"], [aria-haspopup=listbox], [class*="control"]'), now = box && text(box.querySelector(CHOSEN)); return !!now && best([now], value) === now; };
      if (taken()) return ""; // some lists leave out what is chosen already
      const typed = [String(value)];
      if (typed[0].includes(",")) typed.push(typed[0].split(",")[0].trim()); // some lists know "Dublin" and not "Dublin, Ireland"
      const before = new Set([...document.querySelectorAll("li")].filter(visible));
      for (let i = 0; i < 12 * typed.length; i++) {
        if (i % 12 === 0) {
          setNative(el, typed[i / 12]);
          el.dispatchEvent(new KeyboardEvent("keydown", { bubbles: true, key: "ArrowDown" }));
        }
        await sleep(150);
        let opts = all('[role=option], [class*="select__option"], [class*="option"]').filter(visible);
        if (!opts.length) opts = [...document.querySelectorAll("li")].filter((x) => visible(x) && !before.has(x)); // a plain list that opened while typing
        const pick = best(opts.map(text), value);
        const o = opts.find((x) => text(x) === pick);
        if (o) {
          o.dispatchEvent(new MouseEvent("mousedown", { bubbles: true }));
          o.click();
          return "";
        }
      }
      return taken() ? "" : "no option like " + value;
    }
    setNative(el, String(value));
    el.dispatchEvent(new Event("blur", { bubbles: true }));
    return "";
  }

  // The file field of a question, opening the menu it is in first. Gives the id to use.
  async function fileField(id) {
    const el = at(id);
    if (!el || el.tagName !== "BUTTON") return id;
    const inputs = () => all("input[type=file]");
    const inside = (x) => { for (let c = x.parentElement; c && c !== document.body; c = c.parentElement) if (visible(c) && c.matches("[role=dialog], [role=menu], [class*=menu i], [class*=dropdown i], [class*=attach i], [class*=popover i]")) return true; return false; };
    const before = new Set(inputs().filter(inside));
    el.click();
    for (let i = 0; i < 15; i++) {
      await sleep(100);
      const hit = inputs().find((x) => inside(x) && !before.has(x));
      if (hit) { hit.dataset.tg = id + "-file"; hit.dataset.tgMenu = "1"; return hit.dataset.tg; }
    }
    return "";
  }

  async function fill(values) {
    const failed = {};
    for (const [id, v] of Object.entries(values)) {
      try {
        const why = await fillOne(id, v);
        if (why) failed[id] = why;
      } catch (e) {
        failed[id] = String(e);
      }
      await sleep(40);
    }
    return failed;
  }

  function click(which) {
    // "Apply" can stand on a tab and on a button: when the first did nothing, take the next.
    const hits = pressable(which);
    let b = which === "apply" && hits.find((x) => !x.dataset.tgPressed) || hits[0] || which === "submit" && lone();
    if (!b) return "";
    const said = btnText(b);
    if (b.shadowRoot) b = b.shadowRoot.querySelector("button, [role=button], a") || b; // the button inside the component is the one that listens
    // Stay in this tab: a form that opens in another one would be out of sight.
    const link = b.closest("a[target]");
    if (link) link.target = "_self";
    for (const f of document.querySelectorAll('form[target="_blank"]')) f.target = "_self";
    window.open = (u) => { if (u) location.href = u; return window; };
    b.scrollIntoView({ block: "center" });
    b.dataset.tgPressed = "1";
    // Some buttons act when the mouse goes down, not on the click.
    const how = { bubbles: true, cancelable: true, composed: true, button: 0, view: window };
    b.dispatchEvent(new PointerEvent("pointerdown", how));
    b.dispatchEvent(new MouseEvent("mousedown", how));
    if (b.focus) b.focus({ preventScroll: true });
    b.dispatchEvent(new PointerEvent("pointerup", how));
    b.dispatchEvent(new MouseEvent("mouseup", how));
    b.click();
    return said;
  }

  window.__tg = { scan, fill, fileField, click, signals, at };
})();
