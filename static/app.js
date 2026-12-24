const $ = (sel, el = document) => el.querySelector(sel);
const view = () => $("#view");

const I18N = {
  en: {
    nav_preview: "Preview", importance: "Front page priority (1 = highest)", nav_feeds: "Feeds", nav_articles: "Articles", nav_settings: "Settings",
    nav_devices: "Devices", nav_logs: "Logs", sign_out: "Sign out",
    login_tagline: "Local news and weather for reMarkable.", username: "Username", password: "Password", sign_in: "Sign in",
    preview_title: "Tablet preview", preview_help: "Same 1404×1872 render the reMarkable will show. Click the screen to use homepage buttons, categories, More, weather, sports, tablet Settings, and article Back.",
    prev: "Prev", next: "Next", page: "page", zoom: "Zoom", article: "Article", font: "Font", category: "Category",
    preview_sports: "Click the sports score on the homepage to open the team overview.",
    team: "Team",
    font_small: "small", font_medium: "medium", font_large: "large",
    feeds: "Feeds", add_feed: "Add feed", poll_now: "Poll now",
    categories: "Categories", add_category: "Add category", category_name: "Category name",
    category_help: "Built-in categories stay put. Choose an icon for your own categories, then pin them from the tablet More page.",
    choose_icon: "Choose an icon",
    builtin: "Built-in", custom: "Custom",
    title: "Title", url: "URL", last_poll: "Last poll", remove: "Remove", no_feeds: "No feeds yet.",
    enable: "Enable", disable: "Disable", enabled: "Enabled", disabled: "Disabled", status: "Status",
    articles: "Articles", extract: "Extract", hide: "Hide", show: "Show", retry: "Retry",
    poll_to_load: "Poll feeds to load articles.",
    language: "Display language", english: "English", french: "Français",
    city: "City / weather label", timezone: "Timezone", suspend_times: "Suspend screen update times",
    city_help: "Open-Meteo looks up the city. “Montréal” is enough; the province and country are optional.",
    font_size: "Font size", calendar: "Google Calendar / iCal URLs",
    calendar_help: "Google Calendar: open calendar.google.com → Settings → choose the calendar → Integrate calendar → copy “Secret address in iCal format”. Paste one URL per line. Other iCal feeds work the same way.",
    quotes: "Quotes on the sleep screen", quotes_help: "Quotes stay in the local database. Turn this on to show one on the suspend dashboard.",
    favorite_teams: "Favorite teams (NHL)", add_team: "+ Add team",
    save_settings: "Save settings", settings_saved: "Settings saved.",
    server_version: "Server version", version_unavailable: "Unavailable",
    geocode_fail: "Could not find that city. Coordinates were left unchanged.",
    devices: "Devices", register: "Register tablet", name: "Name", status: "Status", battery: "Battery", last_seen: "Last seen",
    revoke: "Revoke", no_tablets: "No tablets yet. Preview pairing is optional for the web UI.",
    devices_help: "The tablet fetches screens from this server with its own token. Registering issues a pairing code; it does not use a reMarkable cloud account. Logs record each refresh.",
    pairing: "Pairing code", pairing_help: "enter it on the tablet within", minutes: "minutes",
    logs: "Logs", time: "Time", device: "Device", slot: "Slot", result: "Result", stage: "Stage", error: "Error",
    no_logs: "No events yet.", revoked: "revoked", pending: "pending", registered: "registered",
    tab_suspend: "suspend", tab_home: "home", tab_weather: "weather", tab_sports: "sports", tab_article: "article",
    model: "Model", firmware: "Firmware",
  },
  fr: {
    nav_preview: "Aperçu", importance: "Priorité à la une (1 = maximale)", nav_feeds: "Flux", nav_articles: "Articles", nav_settings: "Réglages",
    nav_devices: "Appareils", nav_logs: "Journaux", sign_out: "Déconnexion",
    login_tagline: "Actualités et météo locales pour reMarkable.", username: "Identifiant", password: "Mot de passe", sign_in: "Connexion",
    preview_title: "Aperçu tablette", preview_help: "Même rendu 1404×1872 que la reMarkable. Cliquez l’écran pour utiliser les boutons, les catégories, Plus, la météo, le sport, les réglages tablette et Retour sur un article.",
    prev: "Préc.", next: "Suiv.", page: "page", zoom: "Zoom", article: "Article", font: "Police", category: "Catégorie",
    preview_sports: "Cliquez sur le match à l’accueil pour ouvrir la fiche de l’équipe.",
    team: "Équipe",
    font_small: "petit", font_medium: "moyen", font_large: "grand",
    feeds: "Flux", add_feed: "Ajouter un flux", poll_now: "Actualiser",
    categories: "Catégories", add_category: "Ajouter une catégorie", category_name: "Nom de la catégorie",
    category_help: "Les catégories de base restent en place. Choisissez une icône pour vos catégories, puis épinglez-les depuis Plus sur la tablette.",
    choose_icon: "Choisir une icône",
    builtin: "Base", custom: "Perso",
    title: "Titre", url: "URL", last_poll: "Dernière lecture", remove: "Retirer", no_feeds: "Aucun flux pour l’instant.",
    enable: "Activer", disable: "Désactiver", enabled: "Activé", disabled: "Désactivé", status: "État",
    articles: "Articles", extract: "Extraction", hide: "Masquer", show: "Afficher", retry: "Réessayer",
    poll_to_load: "Actualisez les flux pour charger des articles.",
    language: "Langue d’affichage", english: "English", french: "Français",
    city: "Ville / libellé météo", timezone: "Fuseau horaire", suspend_times: "Heures de mise à jour de l’écran de veille",
    city_help: "Open-Meteo trouve la ville. « Montréal » suffit; la province et le pays sont facultatifs.",
    font_size: "Taille du texte", calendar: "Google Agenda / adresses iCal",
    calendar_help: "Google Agenda : ouvrez calendar.google.com → Paramètres → choisissez l’agenda → Intégrer l’agenda → copiez « Adresse secrète au format iCal ». Collez une URL par ligne. Les autres flux iCal fonctionnent de la même façon.",
    quotes: "Citations sur l’écran de veille", quotes_help: "Les citations restent dans la base locale. Activez l’option pour en afficher une sur le tableau de veille.",
    favorite_teams: "Équipes favorites (LNH)", add_team: "+ Ajouter une équipe",
    save_settings: "Enregistrer", settings_saved: "Réglages enregistrés.",
    server_version: "Version du serveur", version_unavailable: "Indisponible",
    geocode_fail: "Ville introuvable. Les coordonnées n’ont pas été modifiées.",
    devices: "Appareils", register: "Enregistrer la tablette", name: "Nom", status: "État", battery: "Batterie", last_seen: "Vu pour la dernière fois",
    revoke: "Révoquer", no_tablets: "Aucune tablette pour l’instant. L’appariement est facultatif pour l’interface web.",
    devices_help: "La tablette interroge ce serveur avec son propre jeton. L’enregistrement fournit un code d’appariement; aucun compte reMarkable cloud n’est utilisé. Les journaux gardent chaque actualisation.",
    pairing: "Code d’appariement", pairing_help: "saisissez-le sur la tablette dans les", minutes: "minutes",
    logs: "Journaux", time: "Heure", device: "Appareil", slot: "Créneau", result: "Résultat", stage: "Étape", error: "Erreur",
    no_logs: "Aucun événement pour l’instant.", revoked: "révoqué", pending: "en attente", registered: "enregistré",
    tab_suspend: "veille", tab_home: "accueil", tab_weather: "météo", tab_sports: "sports", tab_article: "article",
    model: "Modèle", firmware: "Micrologiciel",
  },
};

const TIMEZONES = [
  "America/Toronto", "America/Montreal", "America/Vancouver", "America/Edmonton", "America/Winnipeg",
  "America/Halifax", "America/St_Johns", "America/New_York", "America/Chicago", "America/Denver",
  "America/Los_Angeles", "America/Phoenix", "America/Anchorage", "Pacific/Honolulu",
  "Europe/Paris", "Europe/London", "Europe/Brussels", "Europe/Berlin", "Europe/Madrid",
  "Europe/Rome", "Europe/Zurich", "Europe/Amsterdam", "UTC",
];

const NHL_TEAMS = [
  { espnId: "ana", abbrev: "ANA", name: "Anaheim Ducks" },
  { espnId: "bos", abbrev: "BOS", name: "Boston Bruins" },
  { espnId: "buf", abbrev: "BUF", name: "Buffalo Sabres" },
  { espnId: "cgy", abbrev: "CGY", name: "Calgary Flames" },
  { espnId: "car", abbrev: "CAR", name: "Carolina Hurricanes" },
  { espnId: "chi", abbrev: "CHI", name: "Chicago Blackhawks" },
  { espnId: "col", abbrev: "COL", name: "Colorado Avalanche" },
  { espnId: "cbj", abbrev: "CBJ", name: "Columbus Blue Jackets" },
  { espnId: "dal", abbrev: "DAL", name: "Dallas Stars" },
  { espnId: "det", abbrev: "DET", name: "Detroit Red Wings" },
  { espnId: "edm", abbrev: "EDM", name: "Edmonton Oilers" },
  { espnId: "fla", abbrev: "FLA", name: "Florida Panthers" },
  { espnId: "la", abbrev: "LA", name: "Los Angeles Kings" },
  { espnId: "min", abbrev: "MIN", name: "Minnesota Wild" },
  { espnId: "mtl", abbrev: "MTL", name: "Montréal Canadiens" },
  { espnId: "nsh", abbrev: "NSH", name: "Nashville Predators" },
  { espnId: "nj", abbrev: "NJ", name: "New Jersey Devils" },
  { espnId: "nyi", abbrev: "NYI", name: "New York Islanders" },
  { espnId: "nyr", abbrev: "NYR", name: "New York Rangers" },
  { espnId: "ott", abbrev: "OTT", name: "Ottawa Senators" },
  { espnId: "phi", abbrev: "PHI", name: "Philadelphia Flyers" },
  { espnId: "pit", abbrev: "PIT", name: "Pittsburgh Penguins" },
  { espnId: "sj", abbrev: "SJ", name: "San Jose Sharks" },
  { espnId: "sea", abbrev: "SEA", name: "Seattle Kraken" },
  { espnId: "stl", abbrev: "STL", name: "St. Louis Blues" },
  { espnId: "tb", abbrev: "TB", name: "Tampa Bay Lightning" },
  { espnId: "tor", abbrev: "TOR", name: "Toronto Maple Leafs" },
  { espnId: "utah", abbrev: "UTAH", name: "Utah Mammoth" },
  { espnId: "van", abbrev: "VAN", name: "Vancouver Canucks" },
  { espnId: "vgk", abbrev: "VGK", name: "Vegas Golden Knights" },
  { espnId: "wsh", abbrev: "WSH", name: "Washington Capitals" },
  { espnId: "wpg", abbrev: "WPG", name: "Winnipeg Jets" },
];

const HOME_CATS = [
  ["top", { en: "Top Stories", fr: "À la une" }],
  ["technology", { en: "Technology", fr: "Technologie" }],
  ["science", { en: "Science", fr: "Science" }],
  ["gaming", { en: "Gaming", fr: "Jeux" }],
  ["sports", { en: "Sports", fr: "Sports" }],
  ["world", { en: "World", fr: "Monde" }],
  ["business", { en: "Business", fr: "Affaires" }],
  ["environment", { en: "Environment", fr: "Environnement" }],
];

function catLabel(cat) {
  const found = HOME_CATS.find(([slug]) => slug === cat.slug);
  if (found) return found[1][uiLang] || found[1].en;
  return cat.name;
}

let uiLang = "fr";
let settingsCache = null;

function t(key) {
  return (I18N[uiLang] && I18N[uiLang][key]) || I18N.en[key] || key;
}

function icon(name, cls = "icon") {
  return `<img class="${cls}" src="/assets/ui/${escapeAttr(name)}.png" alt="">`;
}

function iconBtn(name, title, attrs, primary = false) {
  return `<button type="button" class="icon-btn${primary ? " primary" : ""}" title="${escapeAttr(title)}" aria-label="${escapeAttr(title)}" ${attrs}>${icon(name)}</button>`;
}

function fontLabel(size) {
  return t("font_" + (size || "medium"));
}

function categoryChip(cat, label) {
  return `<span class="cat-chip" data-category-icon="${cat?.id || ""}">${icon(cat?.icon || "rss")} ${escapeHtml(label || "")}</span>`;
}

function categoryIconSummary(choice) {
  const label = choice[uiLang] || choice.en;
  return `${icon(choice.id)} <span>${escapeHtml(label)}</span> ${icon("chevron_right", "category-icon-chevron")}`;
}

function categoryIconPicker(choices, selected, categoryId = "") {
  const current = choices.find(choice => choice.id === selected) || choices[0];
  return `<details class="category-icon-picker" data-category-id="${categoryId}">
    <summary title="${escapeAttr(t("choose_icon"))}">${categoryIconSummary(current)}</summary>
    <input type="hidden" name="icon" value="${escapeAttr(current.id)}">
    <div class="category-icon-options" role="group" aria-label="${escapeAttr(t("choose_icon"))}">
      ${choices.map(choice => `<button type="button" class="category-icon-option" data-icon-choice="${escapeAttr(choice.id)}" aria-pressed="${choice.id === current.id}">
        ${icon(choice.id)}<span>${escapeHtml(choice[uiLang] || choice.en)}</span>
      </button>`).join("")}
    </div>
  </details>`;
}

function applyChrome() {
  document.documentElement.lang = uiLang;
  document.querySelectorAll("[data-i18n]").forEach((el) => {
    el.textContent = t(el.getAttribute("data-i18n"));
  });
  const tag = $("#login-tagline");
  if (tag) tag.textContent = t("login_tagline");
  const ul = $("#login-user-label");
  if (ul) ul.textContent = t("username");
  const pl = $("#login-pass-label");
  if (pl) pl.textContent = t("password");
  const sb = $("#login-submit");
  if (sb) sb.textContent = t("sign_in");
}

async function api(path, opts = {}) {
  const res = await fetch(path, {
    headers: { "Content-Type": "application/json", ...(opts.headers || {}) },
    credentials: "same-origin",
    ...opts,
  });
  if (res.status === 401) {
    showLogin();
    throw new Error("login required");
  }
  const ct = res.headers.get("content-type") || "";
  if (ct.includes("application/json")) {
    const data = await res.json();
    if (!res.ok) throw new Error(data.error || res.statusText);
    return data;
  }
  if (!res.ok) throw new Error(res.statusText);
  return res;
}

function showLogin() {
  $("#login").hidden = false;
  $("#shell").hidden = true;
}

function showShell() {
  $("#login").hidden = true;
  $("#shell").hidden = false;
}

function route() {
  return (location.hash.replace(/^#/, "") || "/preview");
}

function setActive() {
  document.querySelectorAll("nav a").forEach((a) => {
    a.classList.toggle("active", a.getAttribute("href") === "#" + route());
  });
}

async function loadLanguage() {
  try {
    settingsCache = await api("/api/settings");
    uiLang = settingsCache.language === "en" ? "en" : "fr";
    if (settingsCache.fontSize) preview.font = settingsCache.fontSize;
  } catch {
    uiLang = "fr";
  }
  applyChrome();
}

async function boot() {
  document.addEventListener("click", (e) => {
    document.querySelectorAll(".category-icon-picker[open]").forEach(picker => {
      if (!picker.contains(e.target)) picker.open = false;
    });
  });
  document.addEventListener("keydown", (e) => {
    const picker = e.target.closest(".category-icon-picker[open]");
    if (e.key === "Escape" && picker) {
      picker.open = false;
      picker.querySelector("summary").focus();
    }
  });
  $("#login-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    const fd = new FormData(e.target);
    try {
      await api("/api/login", { method: "POST", body: JSON.stringify({ username: fd.get("username"), password: fd.get("password") }) });
      $("#login-error").textContent = "";
      showShell();
      await loadLanguage();
      render();
    } catch (err) {
      $("#login-error").textContent = err.message;
    }
  });
  $("#logout").onclick = async () => {
    await api("/api/logout", { method: "POST", body: "{}" });
    showLogin();
  };
  window.addEventListener("hashchange", render);
  applyChrome();
  try {
    await api("/api/me");
    showShell();
    await loadLanguage();
    render();
  } catch {
    showLogin();
  }
}

async function render() {
  if ($("#shell").hidden) return;
  setActive();
  applyChrome();
  const r = route();
  if (r.startsWith("/preview")) return renderPreview();
  if (r.startsWith("/feeds")) return renderFeeds();
  if (r.startsWith("/articles")) return renderArticles();
  if (r.startsWith("/settings")) return renderSettings();
  if (r.startsWith("/devices")) return renderDevices();
  if (r.startsWith("/logs")) return renderLogs();
  renderPreview();
}

let preview = { tab: "home", page: 0, zoom: 50, articleId: "", font: "medium", category: "top", teamId: "", teamHits: [], teamReturn: null, articleReturn: null };
let previewRenderVersion = 0;

async function renderPreview() {
  const version = ++previewRenderVersion;
  const oldScreen = $("#screen");
  if (oldScreen) oldScreen.onclick = null;
  const [articles, currentSettings, cats] = await Promise.all([
    api("/api/articles"),
    preview.tab === "sports" ? api("/api/settings") : Promise.resolve(settingsCache),
    api("/api/categories")
  ]);
  if (version !== previewRenderVersion || !route().startsWith("/preview")) return;
  if (currentSettings) settingsCache = currentSettings;
  if (!preview.articleId && articles[0]) preview.articleId = String(articles[0].id);
  const teams = (settingsCache?.favoriteTeams || []).filter(team => String(team.league).toLowerCase() === "nhl");
  let src = previewSrc();
  let teamError = "";
  let teamHits = [];
  if (preview.tab === "sports" && teams.length) {
    if (!teams.some(team => String(team.id) === preview.teamId)) preview.teamId = String(teams[0].id);
    try {
      const screen = await api(`/preview/team?id=${encodeURIComponent(preview.teamId)}`);
      src = `data:image/png;base64,${screen.png}`;
      teamHits = screen.hits || [];
    } catch (err) {
      teamError = err.message;
    }
  }
  if (version !== previewRenderVersion || !route().startsWith("/preview")) return;
  preview.teamHits = teamHits;
  view().innerHTML = `
    <div class="preview-wrap">
      <div class="panel">
        <h2>${t("preview_title")}</h2>
        <p class="muted">${t("preview_help")}</p>
        <div class="tabs" id="tabs">
          ${["suspend","home","weather","sports","article"].map(tab => `<button data-tab="${tab}" class="${preview.tab===tab?"active":""}">${t("tab_"+tab)}</button>`).join("")}
        </div>
        <div class="row" style="margin-top:12px">
          ${iconBtn("chevron_left", t("prev"), `id="prev"`)}
          ${iconBtn("chevron_right", t("next"), `id="next"`)}
          <span class="muted">${t("page")} ${preview.page + 1}</span>
        </div>
        <label>${t("category")}
          <select id="category">${[["top", HOME_CATS[0][1][uiLang] || HOME_CATS[0][1].en], ...cats.map(c => [c.slug, catLabel(c)])].map(([slug, label]) => `<option value="${slug}" ${preview.category===slug?"selected":""}>${escapeHtml(label)}</option>`).join("")}</select>
        </label>
        ${preview.tab === "sports" && teams.length ? `<label>${t("team")}
          <select id="team-select">${teams.map(team => `<option value="${team.id}" ${String(team.id) === preview.teamId ? "selected" : ""}>${escapeHtml(team.name)}</option>`).join("")}</select>
        </label>` : ""}
        <label>${t("zoom")}
          <select id="zoom"><option ${preview.zoom===50?"selected":""}>50</option><option ${preview.zoom===100?"selected":""}>100</option></select>
        </label>
        <label>${t("article")}
          <select id="article">${articles.map(a => `<option value="${a.id}" ${String(a.id)===preview.articleId?"selected":""}>${escapeHtml(a.title)}</option>`).join("")}</select>
        </label>
        <label>${t("font")}
          <select id="font">${["small","medium","large"].map(f => `<option value="${f}" ${preview.font===f?"selected":""}>${fontLabel(f)}</option>`).join("")}</select>
        </label>
        <p class="muted">${t("preview_sports")}</p>
        ${teamError ? `<p class="error">${escapeHtml(teamError)}</p>` : ""}
      </div>
      <div class="device"><img id="screen" alt="preview" src="${src}"></div>
    </div>`;
  $("#tabs").onclick = (e) => {
    const tab = e.target.dataset.tab;
    if (!tab) return;
    if (tab === "sports" && preview.tab === "home") preview.teamReturn = { tab: "home", category: preview.category, page: preview.page };
    if (tab === "article") preview.articleReturn = null;
    preview.tab = tab;
    preview.page = 0;
    renderPreview();
  };
  const teamSelect = $("#team-select");
  if (teamSelect) teamSelect.onchange = (e) => { preview.teamId = e.target.value; renderPreview(); };
  if (preview.tab === "sports" && preview.teamHits.length) {
    $("#prev").disabled = true;
    $("#next").disabled = true;
  }
  $("#prev").onclick = () => { preview.page = Math.max(0, preview.page - 1); renderPreview(); };
  $("#next").onclick = () => { preview.page += 1; renderPreview(); };
  $("#zoom").onchange = (e) => { preview.zoom = Number(e.target.value); applyZoom(); };
  $("#category").onchange = (e) => { preview.category = e.target.value; preview.tab = "home"; preview.page = 0; renderPreview(); };
  $("#article").onchange = (e) => { preview.articleId = e.target.value; preview.page = 0; preview.tab = "article"; preview.articleReturn = null; renderPreview(); };
  $("#font").onchange = (e) => {
    preview.font = e.target.value;
    if (preview.tab !== "article") preview.articleReturn = null;
    preview.tab = "article";
    preview.page = 0;
    renderPreview();
  };
  $("#screen").onclick = (e) => previewClick(e);
  applyZoom();
}

function previewSrc() {
  const ts = Date.now();
  if (preview.tab === "suspend") return `/preview/suspend.png?t=${ts}`;
  if (preview.tab === "weather") return `/preview/weather.png?t=${ts}`;
  if (preview.tab === "more") return `/preview/more.png?t=${ts}`;
  if (preview.tab === "settings") return `/preview/settings.png?font=${encodeURIComponent(preview.font || "medium")}&t=${ts}`;
  if (preview.tab === "article") return `/preview/article.png?id=${preview.articleId}&page=${preview.page}&font=${preview.font}&t=${ts}`;
  const category = preview.tab === "sports" ? "sports" : preview.category;
  const cat = category && category !== "top" ? `&category=${encodeURIComponent(category)}` : "";
  return `/preview/home.png?page=${preview.page}${cat}&t=${ts}`;
}

function applyZoom() {
  const img = $("#screen");
  if (!img) return;
  const scale = preview.zoom / 100;
  img.style.width = 1404 * scale + "px";
  img.style.height = 1872 * scale + "px";
}

async function previewClick(e) {
  const img = e.currentTarget;
  const rect = img.getBoundingClientRect();
  const x = Math.round((e.clientX - rect.left) * 1404 / rect.width);
  const y = Math.round((e.clientY - rect.top) * 1872 / rect.height);
  if (preview.tab === "article") {
    try {
      const meta = await api(`/preview/article?id=${preview.articleId}&font=${preview.font}`);
      const back = (meta.hits || []).find(h => h.id === "back");
      if (back && hit(back, x, y)) {
        Object.assign(preview, preview.articleReturn || { tab: "home", page: 0 });
        preview.articleReturn = null;
        return renderPreview();
      }
    } catch {}
    if (x < 1404 / 3) preview.page = Math.max(0, preview.page - 1);
    else if (x > 2 * 1404 / 3) preview.page += 1;
    return renderPreview();
  }
  if (preview.tab === "weather") {
    preview.tab = "home";
    preview.page = 0;
    return renderPreview();
  }
  if (preview.tab === "settings") {
    let meta;
    try { meta = await api("/preview/settings"); } catch { return; }
    for (const h of meta.hits || []) {
      if (!hit(h, x, y)) continue;
      if (h.id === "back") {
        preview.tab = "home";
        preview.page = 0;
        return renderPreview();
      }
      if (h.id.startsWith("font:")) {
        preview.font = h.id.slice(5);
        return renderPreview();
      }
    }
    return;
  }
  if (preview.tab === "more") {
    let meta;
    try { meta = await api("/preview/more"); } catch { return; }
    for (const h of meta.hits || []) {
      if (!hit(h, x, y)) continue;
      if (h.id === "back") {
        preview.tab = "home";
        preview.page = 0;
        return renderPreview();
      }
      if (h.id.startsWith("pin:") || h.id.startsWith("unpin:")) {
        const pinned = h.id.startsWith("pin:");
        const slug = h.id.slice(pinned ? 4 : 6);
        try {
          await api("/api/home-pins", { method: "PATCH", body: JSON.stringify({ slug, pinned }) });
        } catch {}
        return renderPreview();
      }
      if (h.id.startsWith("cat:")) {
        preview.category = h.id.slice(4);
        preview.tab = "home";
        preview.page = 0;
        return renderPreview();
      }
    }
    return;
  }
  if (preview.tab === "sports" && preview.teamHits.length) {
    const target = preview.teamHits.find(h => hit(h, x, y));
    if (!target) return;
    if (target.id === "back") {
      Object.assign(preview, preview.teamReturn || { tab: "home", page: 0 });
      return renderPreview();
    }
    if (target.id.startsWith("article:")) {
      preview.articleReturn = { tab: "sports", page: 0 };
      preview.articleId = target.id.slice(8);
      preview.tab = "article";
      preview.page = 0;
      return renderPreview();
    }
    return;
  }
  if (preview.tab !== "home" && preview.tab !== "sports") return;
  const cat = preview.tab === "sports" ? "sports" : preview.category;
  const q = cat && cat !== "top" ? `?category=${encodeURIComponent(cat)}&page=${preview.page}` : `?page=${preview.page}`;
  let hp;
  try { hp = await api("/preview/home" + q); } catch { return; }
  for (const h of hp.hits || []) {
    if (!hit(h, x, y)) continue;
    if (h.id === "exit") return location.assign("#/feeds");
    if (h.id === "settings") {
      preview.tab = "settings";
      return renderPreview();
    }
    if (h.id === "cat:more") {
      preview.tab = "more";
      return renderPreview();
    }
    if (h.id === "weather") { preview.tab = "weather"; return renderPreview(); }
    if (h.id === "sports") {
      if (hp.sports?.teamId) {
        preview.teamReturn = { tab: "home", category: preview.category, page: preview.page };
        preview.teamId = String(hp.sports.teamId);
        preview.tab = "sports";
      } else {
        preview.tab = "home";
        preview.category = "sports";
      }
      preview.page = 0;
      return renderPreview();
    }
    if (h.id === "first") { preview.category = "top"; preview.page = 0; return renderPreview(); }
    if (h.id === "reload") {
      try { await api("/api/feeds/poll", { method: "POST", body: "{}" }); } catch {}
      preview.page = 0;
      return renderPreview();
    }
    if (h.id.startsWith("article:")) {
      preview.articleReturn = { tab: preview.tab, category: preview.category, page: preview.page };
      preview.articleId = h.id.slice(8);
      preview.tab = "article";
      preview.page = 0;
      return renderPreview();
    }
    if (h.id.startsWith("cat:")) {
      preview.category = h.id.slice(4);
      preview.tab = "home";
      preview.page = 0;
      return renderPreview();
    }
  }
}

function hit(h, x, y) {
  return x >= h.x && y >= h.y && x < h.x + h.w && y < h.y + h.h;
}

async function renderFeeds() {
  const [feeds, cats, choices] = await Promise.all([api("/api/feeds"), api("/api/categories"), api("/api/category-icons")]);
  view().innerHTML = `
    <div class="panel">
      <h2>${icon("rss")} ${t("categories")}</h2>
      <p class="help">${t("category_help")}</p>
      <form id="add-category" class="row">
        <input name="name" placeholder="${escapeAttr(t("category_name"))}" required>
        ${categoryIconPicker(choices, "rss")}
        <button class="icon-text" title="${escapeAttr(t("add_category"))}">${icon("plus")} ${t("add_category")}</button>
      </form>
      <p id="category-error" class="error" role="alert" hidden></p>
      <div class="cat-list">
        ${cats.map(c => `<div class="cat-row">
          ${categoryChip(c, catLabel(c))}
          ${c.builtin ? "" : categoryIconPicker(choices, c.icon, c.id)}
          <span class="badge ${c.builtin ? "badge-on" : "badge-off"}">${t(c.builtin ? "builtin" : "custom")}</span>
          ${c.builtin ? "" : iconBtn("trash", t("remove"), `data-del-cat="${c.id}"`)}
        </div>`).join("")}
      </div>
    </div>
    <div class="panel" style="margin-top:16px">
      <h2>${icon("rss")} ${t("feeds")}</h2>
      <form id="add-feed" class="row">
        <input name="url" placeholder="https://www.lapresse.ca/manchettes/rss" size="48" required>
        <select name="categoryId">${cats.map(c => `<option value="${c.id}">${escapeHtml(catLabel(c))}</option>`).join("")}</select>
        <label>${t("importance")} <input type="number" name="importance" min="1" max="10" value="5" required style="width:5em"></label>
        <button class="icon-text" title="${escapeAttr(t("add_feed"))}">${icon("plus")} ${t("add_feed")}</button>
        ${iconBtn("refresh", t("poll_now"), `id="poll"`)}
      </form>
      <table>
        <thead><tr><th>${t("title")}</th><th>${t("category")}</th><th>${t("url")}</th><th>${t("status")}</th><th>${t("importance")}</th><th>${t("last_poll")}</th><th></th></tr></thead>
        <tbody>
          ${feeds.map(f => `<tr class="${f.enabled ? "" : "feed-off"}">
            <td>${escapeHtml(f.title)}</td>
            <td>${categoryChip(cats.find(c => c.id === f.categoryId), f.category)}</td>
            <td class="muted">${escapeHtml(f.url)}</td>
            <td><span class="badge ${f.enabled ? "badge-on" : "badge-off"}">${t(f.enabled ? "enabled" : "disabled")}</span></td>
            <td><select data-priority="${f.id}" aria-label="${t("importance")} - ${escapeAttr(f.title)}">${Array.from({length:10},(_,i)=>`<option ${i+1===f.importance?"selected":""}>${i+1}</option>`).join("")}</select></td>
            <td>${f.lastError ? `<span class="error">${escapeHtml(f.lastError)}</span>` : (f.lastPoll || "—")}</td>
            <td class="feed-actions">
              ${iconBtn(f.enabled ? "eye_off" : "eye", f.enabled ? t("disable") : t("enable"), `data-toggle="${f.id}" data-enabled="${f.enabled ? "0" : "1"}"`)}
              ${iconBtn("trash", t("remove"), `data-del="${f.id}"`)}
            </td>
          </tr>`).join("") || `<tr><td colspan="7" class="muted">${t("no_feeds")}</td></tr>`}
        </tbody>
      </table>
    </div>`;
  $("#add-category").onsubmit = async (e) => {
    e.preventDefault();
    const fd = new FormData(e.target);
    const error = $("#category-error");
    error.hidden = true;
    try {
      await api("/api/categories", { method: "POST", body: JSON.stringify({ name: fd.get("name"), icon: fd.get("icon") }) });
      renderFeeds();
    } catch (err) {
      error.textContent = err.message;
      error.hidden = false;
    }
  };
  document.querySelectorAll("[data-priority]").forEach(select => {
    select.onchange = async () => {
      select.disabled = true;
      try {
        await api("/api/feeds/" + select.dataset.priority, {method:"PATCH", body:JSON.stringify({importance:Number(select.value)})});
      } catch (err) {
        alert(err.message);
      } finally {
        await renderFeeds();
      }
    };
  });
  $("#add-feed").onsubmit = async (e) => {
    e.preventDefault();
    const fd = new FormData(e.target);
    await api("/api/feeds", { method: "POST", body: JSON.stringify({ url: fd.get("url"), importance: Number(fd.get("importance")), categoryId: Number(fd.get("categoryId")) }) });
    renderFeeds();
  };
  $("#poll").onclick = async () => { await api("/api/feeds/poll", { method: "POST", body: "{}" }); renderFeeds(); };
  view().onclick = async (e) => {
    const btn = e.target.closest("button");
    if (!btn) return;
    if (btn.dataset.iconChoice) {
      const picker = btn.closest(".category-icon-picker");
      const choice = choices.find(choice => choice.id === btn.dataset.iconChoice);
      const categoryId = picker.dataset.categoryId;
      const error = $("#category-error");
      const input = picker.querySelector("input[name=icon]");
      const summary = picker.querySelector("summary");
      error.hidden = true;
      const options = picker.querySelectorAll("[data-icon-choice]");
      options.forEach(option => { option.disabled = true; });
      try {
        if (categoryId && input.value !== choice.id) {
          await api("/api/categories/" + categoryId, { method: "PATCH", body: JSON.stringify({ icon: choice.id }) });
          view().querySelectorAll(`[data-category-icon="${categoryId}"] img`).forEach(img => { img.src = `/assets/ui/${choice.id}.png`; });
        }
        input.value = choice.id;
        summary.innerHTML = categoryIconSummary(choice);
        options.forEach(option => option.setAttribute("aria-pressed", String(option === btn)));
        picker.open = false;
        summary.focus();
      } catch (err) {
        error.textContent = err.message;
        error.hidden = false;
      } finally {
        options.forEach(option => { option.disabled = false; });
      }
      return;
    }
    if (btn.dataset.delCat) {
      await api("/api/categories/" + btn.dataset.delCat, { method: "DELETE" });
      renderFeeds();
      return;
    }
    if (btn.dataset.toggle) {
      await api("/api/feeds/" + btn.dataset.toggle, {
        method: "PATCH",
        body: JSON.stringify({ enabled: btn.dataset.enabled === "1" }),
      });
      renderFeeds();
      return;
    }
    const id = btn.dataset.del;
    if (!id) return;
    await api("/api/feeds/" + id, { method: "DELETE" });
    renderFeeds();
  };
}

async function renderArticles() {
  const [articles, cats] = await Promise.all([api("/api/articles"), api("/api/categories")]);
  view().innerHTML = `
    <div class="panel">
      <h2>${icon("book_open")} ${t("articles")}</h2>
      <table>
        <thead><tr><th>${t("title")}</th><th>${t("category")}</th><th>${t("extract")}</th><th></th></tr></thead>
        <tbody>
          ${articles.map(a => `<tr>
            <td>${a.unread ? "● " : ""}${escapeHtml(a.title)}<div class="muted">${escapeHtml(a.synopsis || "")}</div></td>
            <td>${categoryChip(cats.find(c => c.id === a.categoryId), a.category)}</td>
            <td>${escapeHtml(a.extractStatus)}</td>
            <td class="icon-actions">
              ${iconBtn(a.homepageHide ? "eye" : "eye_off", a.homepageHide ? t("show") : t("hide"), `data-hide="${a.id}"`)}
              ${iconBtn("refresh", t("retry"), `data-retry="${a.id}"`)}
            </td>
          </tr>`).join("") || `<tr><td colspan="4" class="muted">${t("poll_to_load")}</td></tr>`}
        </tbody>
      </table>
    </div>`;
  view().onclick = async (e) => {
    const hideBtn = e.target.closest("[data-hide]");
    if (hideBtn) {
      const art = articles.find(a => String(a.id) === hideBtn.dataset.hide);
      await api("/api/articles/" + art.id, { method: "PATCH", body: JSON.stringify({ homepageHide: !art.homepageHide }) });
      renderArticles();
    }
    const retryBtn = e.target.closest("[data-retry]");
    if (retryBtn) {
      await api("/api/articles/" + retryBtn.dataset.retry + "/retry", { method: "POST", body: "{}" });
      renderArticles();
    }
  };
}

function teamById(id) {
  return NHL_TEAMS.find(t => t.espnId === String(id || "").toLowerCase()) || null;
}

function teamOptions(selected) {
  const sel = String(selected || "").toLowerCase();
  return NHL_TEAMS.map(tm => `<option value="${tm.espnId}" ${tm.espnId===sel?"selected":""}>${escapeHtml(tm.name)}</option>`).join("");
}

function teamRow(team) {
  const id = (team && (team.espnId || team.abbrev) || "mtl").toLowerCase();
  return `<div class="team-row">
    <select class="team-league"><option value="nhl" selected>NHL</option></select>
    <select class="team-pick">${teamOptions(id)}</select>
    <button type="button" class="icon-btn team-remove" title="${escapeAttr(t("remove"))}">${icon("close")}</button>
  </div>`;
}

function timezoneOptions(current) {
  const zones = TIMEZONES.slice();
  if (current && !zones.includes(current)) zones.unshift(current);
  return zones.map(z => `<option value="${escapeAttr(z)}" ${z===current?"selected":""}>${escapeHtml(z)}</option>`).join("");
}

async function renderSettings() {
  const [st, health] = await Promise.all([
    api("/api/settings"),
    api("/healthz", { cache: "no-store" }).catch(() => null),
  ]);
  settingsCache = st;
  uiLang = st.language === "en" ? "en" : "fr";
  applyChrome();
  const teams = (st.favoriteTeams && st.favoriteTeams.length) ? st.favoriteTeams : [{ espnId: "mtl" }];
  view().innerHTML = `
    <form id="settings" class="panel grid-2">
      <div class="row span-2">
        <span class="muted">${t("server_version")}</span>
        <strong>${escapeHtml(health?.version || t("version_unavailable"))}</strong>
      </div>
      <label>${t("language")}
        <select name="language">
          <option value="fr" ${st.language!=="en"?"selected":""}>${t("french")}</option>
          <option value="en" ${st.language==="en"?"selected":""}>${t("english")}</option>
        </select>
      </label>
      <label>${t("city")}
        <span class="field-label">
          <input name="weatherLabel" value="${escapeAttr(st.weatherLabel)}">
          <button type="button" class="info-tip" aria-label="${escapeAttr(t("city_help"))}">
            ${icon("info")}
            <span class="tip">${escapeHtml(t("city_help"))}</span>
          </button>
        </span>
      </label>
      <label>${t("timezone")}
        <select name="timezone">${timezoneOptions(st.timezone)}</select>
      </label>
      <label>${t("suspend_times")} <input name="suspendSlots" value="${escapeAttr((st.suspendSlots||[]).join(","))}"></label>
      <label>${t("font_size")}
        <select name="fontSize">${["small","medium","large"].map(f => `<option value="${f}" ${st.fontSize===f?"selected":""}>${fontLabel(f)}</option>`).join("")}</select>
      </label>
      <div class="span-2">
        <label>${t("calendar")}
          <textarea name="calendarUrls" rows="4">${escapeHtml((st.calendarUrls||[]).join("\n"))}</textarea>
        </label>
        <p class="help">${t("calendar_help")}</p>
      </div>
      <label class="span-2 toggle">
        <input type="checkbox" name="quotesEnabled" ${st.quotesEnabled !== false ? "checked" : ""}>
        <span>${t("quotes")}</span>
      </label>
      <p class="help span-2">${t("quotes_help")}</p>
      <div class="span-2">
        <div>${t("favorite_teams")}</div>
        <div id="team-list" class="team-list">${teams.map(teamRow).join("")}</div>
        <div class="row" style="margin-top:8px"><button type="button" class="secondary" id="add-team">${t("add_team")}</button></div>
      </div>
      <div><button class="icon-text">${icon("save")} ${t("save_settings")}</button> <span id="settings-msg" class="muted"></span></div>
    </form>`;
  $("#add-team").onclick = () => {
    $("#team-list").insertAdjacentHTML("beforeend", teamRow({ espnId: "mtl" }));
  };
  $("#team-list").onclick = (e) => {
    const btn = e.target.closest(".team-remove");
    if (!btn) return;
    const row = btn.closest(".team-row");
    if (row && $("#team-list").children.length > 1) row.remove();
    else if (row) {
      row.querySelector(".team-pick").value = "mtl";
    }
  };
  $("#settings").onsubmit = async (e) => {
    e.preventDefault();
    const fd = new FormData(e.target);
    const favoriteTeams = [...$("#team-list").querySelectorAll(".team-row")].map((row, i) => {
      const pick = teamById(row.querySelector(".team-pick").value) || NHL_TEAMS.find(x => x.espnId === "mtl");
      return { league: "nhl", espnId: pick.espnId, abbrev: pick.abbrev, name: pick.name, sort: i + 1 };
    });
    const body = {
      language: fd.get("language"),
      weatherLabel: fd.get("weatherLabel"),
      timezone: fd.get("timezone"),
      weatherLat: st.weatherLat,
      weatherLon: st.weatherLon,
      suspendSlots: String(fd.get("suspendSlots")).split(",").map(s => s.trim()).filter(Boolean),
      fontSize: fd.get("fontSize"),
      calendarUrls: String(fd.get("calendarUrls")).split(/\n/).map(s => s.trim()).filter(Boolean),
      quotesEnabled: fd.get("quotesEnabled") === "on",
      dashboardBands: st.dashboardBands,
      homeCategories: st.homeCategories,
      favoriteTeams,
    };
    try {
      const saved = await api("/api/settings", { method: "PUT", body: JSON.stringify(body) });
      uiLang = saved.language === "en" ? "en" : "fr";
      preview.font = saved.fontSize || preview.font;
      applyChrome();
      await renderSettings();
      const msg = $("#settings-msg");
      if (msg) msg.textContent = t("settings_saved");
    } catch (err) {
      const msg = $("#settings-msg");
      if (msg) msg.textContent = err.message || t("geocode_fail");
    }
  };
}

async function renderDevices() {
  const devices = await api("/api/devices");
  view().innerHTML = `
    <div class="panel">
      <h2>${icon("server")} ${t("devices")}</h2>
      <p class="help">${t("devices_help")}</p>
      <div class="row">
        <input id="dev-name" placeholder="reMarkable 1" value="reMarkable 1">
        <button id="register" class="icon-text">${icon("link")} ${t("register")}</button>
      </div>
      <div id="pair"></div>
      <table>
        <thead><tr><th>${t("name")}</th><th>${t("status")}</th><th>${t("battery")}</th><th>${t("last_seen")}</th><th></th></tr></thead>
        <tbody>
          ${devices.map(d => `<tr>
            <td>${escapeHtml(d.name)}<div class="muted">${escapeHtml([d.model, d.firmware, d.agentVersion].filter(Boolean).join(" · ") || d.id)}</div></td>
            <td>${d.revokedAt ? t("revoked") : d.pending ? t("pending") : t("registered")}</td>
            <td>${d.lastBattery ?? "—"}</td>
            <td>${d.lastSeenAt || "—"}</td>
            <td>${d.revokedAt ? "" : iconBtn("trash", t("revoke"), `data-revoke="${d.id}"`)}</td>
          </tr>`).join("") || `<tr><td colspan="5" class="muted">${t("no_tablets")}</td></tr>`}
        </tbody>
      </table>
    </div>`;
  $("#register").onclick = async () => {
    const data = await api("/api/devices/register", { method: "POST", body: JSON.stringify({ name: $("#dev-name").value }) });
    $("#pair").innerHTML = `<p>${t("pairing")}: <strong style="font-size:28px">${data.code}</strong> — ${t("pairing_help")} ${Math.round(data.expiresIn/60)} ${t("minutes")}.</p>`;
    renderDevicesKeepPair(data);
  };
  view().onclick = async (e) => {
    const btn = e.target.closest("[data-revoke]");
    if (!btn) return;
    await api("/api/devices/" + btn.dataset.revoke + "/revoke", { method: "POST", body: "{}" });
    renderDevices();
  };
}

async function renderDevicesKeepPair(data) {
  const html = $("#pair").innerHTML;
  await renderDevices();
  $("#pair").innerHTML = html;
}

async function renderLogs() {
  const logs = await api("/api/logs");
  view().innerHTML = `
    <div class="panel">
      <h2>${icon("clock")} ${t("logs")}</h2>
      <table>
        <thead><tr><th>${t("time")}</th><th>${t("device")}</th><th>${t("slot")}</th><th>${t("result")}</th><th>${t("stage")}</th><th>${t("battery")}</th><th>${t("error")}</th></tr></thead>
        <tbody>
          ${logs.map(l => `<tr>
            <td>${l.receivedAt}</td>
            <td>${escapeHtml(l.deviceName || l.deviceId)}</td>
            <td>${escapeHtml(l.slot)}</td>
            <td>${escapeHtml(l.result)}</td>
            <td>${escapeHtml(l.stage)}</td>
            <td>${l.battery ?? "—"}</td>
            <td class="muted">${escapeHtml(l.error || l.detail || "")}</td>
          </tr>`).join("") || `<tr><td colspan="7" class="muted">${t("no_logs")}</td></tr>`}
        </tbody>
      </table>
    </div>`;
}

function escapeHtml(s) {
  return String(s ?? "").replace(/[&<>"']/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
}
function escapeAttr(s) { return escapeHtml(s); }

boot();
