/* Étude du look du 2026-12-05 : looks de l'application mobile et dessin des
   maquettes. Partagé par la planche (index.html) et l'atelier (atelier.html).
   Un look = des couleurs et réglages (vars) + des choix de mise en page (opt).
   Rien ici n'est décidé : ce sont des propositions (docs/05-identite-marque.md
   §15 reste le look en vigueur). */

const IMG = {
  logo: "../../assets/logo/nautilink-icone.svg",
  sponsor: "../../../app/assets/sponsor-srt.png",
};

/* Réglages par défaut = look de l'application 0.5.23 (§15, D-157, D-178, D-207). */
const BASE = {
  vars: {
    bg: "#F4FAFE", bg2: "#DDEFFB", surface: "#FFFFFF", ink: "#0B2A55", ink2: "#4A6380",
    primary: "#0B7F86", "on-primary": "#FFFFFF", soft: "#D9F2F3", "on-soft": "#0B2A55",
    sos: "#D94343", "on-sos": "#FFFFFF", pan: "#D94343", "on-pan": "#FFFFFF",
    line: "#D6E6F2", link: "#1565C0", radius: "22px", "btn-radius": "999px", "btn-h": "44px",
    font: "Inter, system-ui, sans-serif", "title-font": "Inter, system-ui, sans-serif",
    "title-weight": "800", "title-transform": "none", "num-font": "Inter, system-ui, sans-serif",
    shadow: "0 4px 14px rgba(11,42,85,.10)", "hero-color": "#0B2A55", "hero-ink": "#0B2A55",
    scale: "0.92",
  },
  opt: {
    fond: "eau",          // eau | uni | degrade | papier | lignes | photo
    hero: "photo",        // photo | aplat | carte | drapeau | aucun
    disposition: "liste", // liste | tuiles | barre
    terminer: "plein",    // plein | contour | texte
    pan: "plein",         // plein | contour
    reprendre: "off",     // off (grisé) | cache (masqué quand rien à reprendre)
    icones: "non",        // non | oui : icônes dans le menu ⋮
  },
};

const LOOKS = [
  {
    id: "actuel", num: "0.5.23", nom: "Look actuel (application 0.5.23)",
    idee: "Le look en vigueur : photo du bateau en bandeau, fond d'eau sous toutes les pages, boutons pilule turquoise foncé, SOS et PAN en rouge plein.",
    vars: {}, opt: {},
  },
  {
    id: "evolution", num: "Proposition 0", nom: "Évolution du look actuel",
    idee: "On garde tout ce qui a été choisi (D-157, D-178, D-207) et on corrige les défauts vus sur les captures : texte posé sur l'eau, actions toutes pareilles, contenu sous la barre du téléphone. Voir evolution-0.5.23.md.",
    charte: "Respecte la charte §15 ; revient sur D-185 (« Terminer la navigation » en contour) et sur l'aspect de « PAN - Incident » (D-207, D-225) : à trancher.",
    pour: ["Aucun changement d'identité : les utilisateurs retrouvent leurs repères", "Texte lisible en plein soleil : fond uni sous le contenu, eau seulement en haut", "Moins d'erreurs de manipulation : « Terminer » et « PAN » se distinguent du SOS et des actions courantes"],
    contre: ["Moins d'« ambiance mer » sous les listes", "Demande de revenir sur deux choix récents (D-185, PAN)"],
    vars: { bg: "#F4FAFE", bg2: "#CFE6F7", scale: "0.95" },
    opt: { fond: "degrade", terminer: "contour", pan: "contour", reprendre: "cache", icones: "oui" },
  },
  {
    id: "passerelle", num: "Proposition 1", nom: "Passerelle",
    idee: "Comme les instruments d'une passerelle de navire : fond très sombre, grands chiffres lumineux, rien de superflu. Pensé pour la nuit et pour ne pas éblouir le chef de bord.",
    charte: "Thème sombre de la charte de l'époque (D-97, remplacé depuis par D-235) poussé plus loin ; turquoise lumineux pour les actions ; rouge réservé au SOS.",
    pour: ["Lisible la nuit sans perdre la vision nocturne", "Chiffres (durée, prochain envoi) visibles de loin", "Économise la batterie sur écran OLED"],
    contre: ["Austère en journée, peu « vacances »", "Le thème clair reste à dessiner à part"],
    vars: { bg: "#050F1C", bg2: "#0A1B2E", surface: "#0F2438", ink: "#E3EEF7", ink2: "#8FA9BF", primary: "#2BC0C6", "on-primary": "#04121F", soft: "#15314D", "on-soft": "#E3EEF7", sos: "#E35D5D", "on-sos": "#fff", pan: "#E35D5D", line: "#1D3A57", link: "#5AAEE6", radius: "14px", "btn-radius": "12px", "num-font": "ui-monospace, 'SF Mono', Menlo, Consolas, monospace", shadow: "none", "hero-color": "#0A1B2E", "hero-ink": "#E3EEF7", scale: "0.95" },
    opt: { fond: "uni", hero: "carte", disposition: "barre", terminer: "contour", pan: "contour", reprendre: "cache", icones: "oui" },
  },
  {
    id: "carte", num: "Proposition 2", nom: "Carte marine",
    idee: "Le papier des cartes du SHOM : fond crème quadrillé, encre bleu marine, titres à empattements, isobathes en décor du bandeau.",
    charte: "Couleurs de la charte (bleu marine, turquoise foncé) sur un fond crème hors charte ; titres en police à empattements (la charte dit Inter partout).",
    pour: ["Très « marin », reconnaissable", "Chaleureux, rappelle la table à cartes", "Le quadrillage aide à aligner les informations"],
    contre: ["Le quadrillage peut charger les écrans longs", "Deuxième police à embarquer"],
    vars: { bg: "#F6F1E4", bg2: "#EFE7D2", surface: "#FFFDF7", ink: "#1B2F4A", ink2: "#5B6B7E", primary: "#0B5F78", soft: "#E3ECE6", "on-soft": "#1B2F4A", line: "#E6DCC4", link: "#0B5F78", radius: "8px", "btn-radius": "8px", "title-font": "Georgia, 'Source Serif 4', 'Times New Roman', serif", "title-weight": "700", shadow: "0 1px 0 #E6DCC4", "hero-color": "#CFE3EA", "hero-ink": "#1B2F4A", scale: "0.95" },
    opt: { fond: "papier", hero: "carte", terminer: "contour", pan: "contour", reprendre: "cache" },
  },
  {
    id: "pavillons", num: "Proposition 3", nom: "Pavillons",
    idee: "Le code international des signaux : aplats francs bleu, jaune et blanc, angles vifs, titres en capitales. Des tuiles carrées pour les actions, comme une rangée de pavillons.",
    charte: "Bleu marine et blanc de la charte ; jaune hors charte (proche du jaune SRT) ; rouge réservé au SOS.",
    pour: ["Très lisible, contrasté", "Grosses tuiles faciles à toucher", "Identité forte, différente des autres applications"],
    contre: ["Capitales moins lisibles dans les textes longs", "Jaune difficile à doser (fatigue)"],
    vars: { bg: "#FFFFFF", bg2: "#FFFFFF", surface: "#F1F4F8", ink: "#0B2A55", ink2: "#4A6380", primary: "#0B2A55", "on-primary": "#FFFFFF", soft: "#FFD43B", "on-soft": "#0B2A55", line: "#DCE3EC", link: "#0B5FB0", radius: "6px", "btn-radius": "6px", "title-transform": "uppercase", shadow: "none", "hero-color": "#0B2A55", "hero-ink": "#FFFFFF", "card-border": "2px solid #0B2A55", scale: "0.95" },
    opt: { fond: "uni", hero: "aplat", disposition: "tuiles", terminer: "contour", pan: "contour", reprendre: "cache", icones: "oui" },
  },
  {
    id: "grandlarge", num: "Proposition 4", nom: "Grand large",
    idee: "La photo de mer derrière tout l'écran, et le contenu sur des panneaux de verre dépoli. L'eau reste visible partout, mais jamais directement sous le texte.",
    charte: "Couleurs de la charte ; photo de canette-mer.jpg (D-178) étendue à toute la page sous un voile foncé.",
    pour: ["Le plus « évasion » des looks", "Garde la photo choisie par l'utilisateur", "Moderne (style iOS récent)"],
    contre: ["Flou coûteux sur les vieux téléphones Android", "Contraste à surveiller selon la photo"],
    vars: { bg: "#0D3D63", surface: "rgba(255,255,255,.80)", ink: "#0B2A55", ink2: "#3D5672", soft: "rgba(255,255,255,.65)", line: "rgba(255,255,255,.5)", radius: "24px", shadow: "0 6px 20px rgba(0,0,0,.18)", "hero-ink": "#FFFFFF" },
    opt: { fond: "photo", hero: "aucun", terminer: "contour", pan: "plein", reprendre: "cache", verre: true },
  },
  {
    id: "cire", num: "Proposition 5", nom: "Ciré jaune",
    idee: "Pensé pour le cockpit mouillé : boutons très hauts (60 px) utilisables avec des gants, contraste maximal noir sur jaune, une seule action principale par ligne.",
    charte: "Hors charte pour le jaune ; bleu marine pour le texte ; rouge réservé au SOS. Accessibilité AAA visée.",
    pour: ["Utilisable avec des gants et sous les embruns", "Lisible en plein soleil", "Rassurant, « matériel de sécurité »"],
    contre: ["Peu élégant au port", "Les grands boutons allongent les écrans"],
    vars: { bg: "#FFF8D6", bg2: "#FFE95C", surface: "#FFFFFF", ink: "#111111", ink2: "#3B3B3B", primary: "#111111", "on-primary": "#FFE14D", soft: "#FFE14D", "on-soft": "#111111", line: "#E9D98A", link: "#0B2A55", radius: "16px", "btn-radius": "16px", "btn-h": "60px", shadow: "0 3px 0 rgba(0,0,0,.25)", "hero-color": "#FFD60A", "hero-ink": "#111111", "card-border": "2px solid #111", scale: "1.02" },
    opt: { fond: "uni", hero: "aplat", terminer: "contour", pan: "contour", reprendre: "cache" },
  },
  {
    id: "epure", num: "Proposition 6", nom: "Épure",
    idee: "Blanc, filets fins, une seule couleur d'action. Tout le caractère vient de la typographie et des espaces. Le style des grandes applications de bord récentes.",
    charte: "Charte respectée (bleu marine, turquoise foncé, Inter) ; plus de photo ni d'eau sous les pages.",
    pour: ["Très lisible, calme", "Rapide à afficher, sobre en batterie", "Vieillit bien"],
    contre: ["Perd l'ambiance mer et la photo du bateau", "Peut sembler froid"],
    vars: { bg: "#FFFFFF", bg2: "#FFFFFF", surface: "#FFFFFF", soft: "#EEF5F7", line: "#E3E9EF", radius: "12px", "btn-radius": "12px", shadow: "none", "card-border": "1px solid #E3E9EF", "hero-ink": "#0B2A55" },
    opt: { fond: "uni", hero: "aucun", terminer: "texte", pan: "contour", reprendre: "cache", icones: "oui" },
  },
  {
    id: "tableau", num: "Proposition 7", nom: "Tableau de bord",
    idee: "La navigation en cours comme un tableau de bord : tuiles de chiffres (durée, prochain envoi, distance, météo), barre du bas avec le SOS au centre, toujours au même endroit.",
    charte: "Couleurs de la charte ; disposition nouvelle (barre du bas) qui touche le parcours (docs/03-parcours-utilisateur.md).",
    pour: ["Toutes les informations d'un coup d'œil", "SOS toujours au même endroit, sous le pouce", "Familier (applications de sport, de GPS)"],
    contre: ["Plus gros travail de développement", "Barre du bas à faire accepter sur iPhone et Android"],
    vars: { bg: "#EEF3F8", bg2: "#E2ECF5", surface: "#FFFFFF", radius: "18px", "btn-radius": "14px", shadow: "0 2px 8px rgba(11,42,85,.08)", "hero-color": "#0B2A55", "hero-ink": "#FFFFFF" },
    opt: { fond: "uni", hero: "aplat", disposition: "barre", terminer: "contour", pan: "contour", reprendre: "cache", icones: "oui" },
  },
  {
    id: "journal", num: "Proposition 8", nom: "Journal de bord",
    idee: "L'application comme un carnet : papier ligné, titres en italique à empattements, journal de bord mis en avant avec une frise. « Your story » de la signature devient visible.",
    charte: "Bleu marine et turquoise foncé de la charte sur papier crème ; titres à empattements hors charte.",
    pour: ["Met en valeur le journal de bord, cœur du produit", "Chaleureux, personnel", "Se prête bien au récapitulatif et à l'export PDF"],
    contre: ["Moins « sécurité »", "Les lignes du papier gênent un peu les tableaux"],
    vars: { bg: "#FBF8F1", bg2: "#F3EEE2", surface: "#FFFFFF", ink: "#1E2B3C", ink2: "#66707C", primary: "#0B6B72", soft: "#E6F0EE", "on-soft": "#1E2B3C", line: "#E9E2D2", radius: "14px", "btn-radius": "999px", "title-font": "Georgia, 'Source Serif 4', serif", "title-weight": "700", shadow: "0 2px 6px rgba(60,40,10,.08)", "hero-color": "#E9E2D2", "hero-ink": "#1E2B3C" },
    opt: { fond: "lignes", hero: "photo", terminer: "contour", pan: "contour", reprendre: "cache", titreItalique: true },
  },
  {
    id: "lagon", num: "Proposition 9", nom: "Lagon",
    idee: "Doux et lumineux : dégradés turquoise et aqua, formes très rondes, ombres colorées. Le côté « plaisir de naviguer » plutôt que « sécurité ».",
    charte: "Turquoise et aqua de la charte (§6) mis en avant ; bleu marine pour le texte ; rouge réservé au SOS.",
    pour: ["Joyeux, accueillant pour les débutants", "Garde l'univers mer sans photo sous le texte", "Ressemble au site vitrine"],
    contre: ["Turquoise clair moins contrasté : à vérifier (AA)", "Moins sérieux pour le SOS"],
    vars: { bg: "#F0FBFB", bg2: "#BFEFF0", surface: "#FFFFFF", primary: "#0A7C82", soft: "#C9F0EF", "on-soft": "#0B2A55", line: "#CDEDEE", link: "#0A6E9E", radius: "28px", "btn-radius": "999px", "btn-h": "48px", shadow: "0 8px 22px rgba(10,138,143,.18)", "btn-shadow": "0 6px 14px rgba(10,138,143,.30)", "hero-color": "#7EDDE4", "hero-ink": "#0B2A55" },
    opt: { fond: "degrade", hero: "photo", terminer: "contour", pan: "contour", reprendre: "cache" },
  },
  {
    id: "srt", num: "Proposition 10", nom: "Guidon SRT",
    idee: "Les couleurs du guidon du sponsor (bleu SRT et jaune) deviennent celles de NautiLink, comme la proposition 11 de la planche de designs (TODO-3.9).",
    charte: "Remplace le turquoise des actions par le bleu SRT #1E3296 ; jaune en accent. Le guidon lui-même reste inchangé (§13).",
    pour: ["Lien fort avec le club sponsor", "Bleu et jaune très lisibles", "Couleurs nautiques classiques"],
    contre: ["Identité liée au sponsor : à revoir si le sponsor change", "Le turquoise du logo ne suit plus"],
    vars: { bg: "#F5F7FC", bg2: "#E3E8F7", surface: "#FFFFFF", ink: "#14215F", ink2: "#4B5684", primary: "#1E3296", "on-primary": "#FFFFFF", soft: "#FFF4B0", "on-soft": "#14215F", line: "#DDE2F2", link: "#1E3296", radius: "18px", "btn-radius": "999px", shadow: "0 4px 12px rgba(30,50,150,.10)", "hero-color": "#1E3296", "hero-color2": "#F8D818", "hero-ink": "#FFFFFF" },
    opt: { fond: "degrade", hero: "drapeau", terminer: "contour", pan: "contour", reprendre: "cache", icones: "oui" },
  },
];

function lookComplet(l) {
  return { ...l, vars: { ...BASE.vars, ...(l.vars || {}) }, opt: { ...BASE.opt, ...(l.opt || {}) } };
}

/* ---------- Icônes (traits simples, 24 × 24) ---------- */
const P = {
  play: '<path d="M8 5v14l11-7z" fill="currentColor" stroke="none"/>',
  hist: '<path d="M3 12a9 9 0 1 0 3-6.7L3 8"/><path d="M3 3v5h5"/><path d="M12 7v5l3 3"/>',
  target: '<circle cx="12" cy="12" r="7"/><circle cx="12" cy="12" r="2.5" fill="currentColor"/><path d="M12 2v3M12 19v3M2 12h3M19 12h3"/>',
  note: '<path d="M4 6h10M4 10h10M4 14h6"/><path d="M14 20l1-4 6-6 3 3-6 6z"/>',
  cam: '<path d="M4 8h3l2-3h6l2 3h3v11H4z"/><circle cx="12" cy="13" r="3.5"/>',
  mic: '<rect x="9" y="3" width="6" height="11" rx="3"/><path d="M5 11a7 7 0 0 0 14 0M12 18v3"/>',
  warn: '<path d="M12 3l10 18H2z"/><path d="M12 10v5M12 18v.5"/>',
  flag: '<path d="M5 21V4h12l-2 4 2 4H5"/>',
  fin: '<path d="M5 21V4"/><path d="M5 4h14v9H5" /><path d="M5 4h4v3H5zM13 4h4v3h-4zM9 7h4v3H9zM5 10h4v3H5zM13 10h4v3h-4z" fill="currentColor" stroke="none"/>',
  pin: '<path d="M12 21s-7-6.5-7-12a7 7 0 0 1 14 0c0 5.5-7 12-7 12z"/><circle cx="12" cy="9" r="2.5"/>',
  cloud: '<path d="M7 18h10a4 4 0 0 0 .5-8A6 6 0 0 0 6 10.5 3.8 3.8 0 0 0 7 18z"/>',
  dots: '<circle cx="12" cy="5" r="1.6" fill="currentColor"/><circle cx="12" cy="12" r="1.6" fill="currentColor"/><circle cx="12" cy="19" r="1.6" fill="currentColor"/>',
  back: '<path d="M20 12H5M11 5l-7 7 7 7"/>',
  map: '<path d="M3 6l6-2 6 2 6-2v14l-6 2-6-2-6 2z"/><path d="M9 4v14M15 6v14"/>',
  tune: '<path d="M4 7h10M18 7h2M4 17h4M12 17h8"/><circle cx="16" cy="7" r="2"/><circle cx="10" cy="17" r="2"/>',
  shield: '<path d="M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6z"/><path d="M12 9v6M9 12h6"/>',
  home: '<path d="M3 11l9-7 9 7"/><path d="M5 10v10h14V10"/>',
  list: '<path d="M8 6h13M8 12h13M8 18h13"/><circle cx="4" cy="6" r="1" fill="currentColor"/><circle cx="4" cy="12" r="1" fill="currentColor"/><circle cx="4" cy="18" r="1" fill="currentColor"/>',
  user: '<circle cx="12" cy="8" r="4"/><path d="M4 21c1-4 4-6 8-6s7 2 8 6"/>',
  gear: '<circle cx="12" cy="12" r="3"/><path d="M12 2v3M12 19v3M2 12h3M19 12h3M4.9 4.9l2.1 2.1M17 17l2.1 2.1M4.9 19.1L7 17M17 7l2.1-2.1"/>',
  bell: '<path d="M6 16V11a6 6 0 0 1 12 0v5l2 2H4z"/><path d="M10 21h4"/>',
  out: '<path d="M14 4h6v16h-6M10 8l-4 4 4 4M6 12h11"/>',
  help: '<circle cx="12" cy="12" r="9"/><path d="M9.5 9.5a2.5 2.5 0 1 1 3.5 2.3c-.7.3-1 .9-1 1.7M12 17v.5"/>',
  card: '<rect x="3" y="6" width="18" height="12" rx="2"/><path d="M3 10h18"/>',
  people: '<circle cx="9" cy="8" r="3.5"/><path d="M2 20c.8-3.5 3.5-5 7-5s6.2 1.5 7 5"/><circle cx="17" cy="9" r="2.5"/><path d="M17 14c2.5 0 4.3 1.3 5 4"/>',
};
const ic = (n) => `<svg class="ic" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">${P[n]}</svg>`;

const vague = (c1, c2) => `<svg class="wave" viewBox="0 0 300 26" preserveAspectRatio="none"><path d="M0 12 Q75 0 150 12 T300 10 V26 H0z" fill="${c1}"/><path d="M0 18 Q80 8 160 18 T300 16 V26 H0z" fill="${c2}"/></svg>`;

const carteSvg = (trace) => `<svg viewBox="0 0 280 150" preserveAspectRatio="xMidYMid slice">
  <rect width="280" height="150" fill="#E9E4DA"/>
  <path d="M0 40 C60 20 110 70 170 45 S260 20 280 30 V95 C220 110 160 80 100 105 S20 120 0 110z" fill="#AAD3DF"/>
  <path d="M0 0h280M40 0v150M120 0v150M210 0v150M0 130h280" stroke="#fff" stroke-width="3" opacity=".7"/>
  <path d="M30 60 L60 70 L95 64 L130 74 L160 66" stroke="${trace}" stroke-width="3" fill="none" stroke-linecap="round" ${trace ? "" : 'style="display:none"'}/>
  <circle cx="160" cy="66" r="6" fill="#1565C0" stroke="#fff" stroke-width="2"/>
</svg><div class="att">© OpenStreetMap · © OpenSeaMap</div>`;

/* ---------- Écrans ---------- */
function statusBar() { return `<div class="status"><span>07:52</span><span>▂▄▆ 100 %</span></div>`; }
function sysBar() { return `<div class="navbar-sys"></div>`; }
function appbar(titre) { return `<div class="appbar t"><span class="back">${ic("back")}</span><span>${titre}</span></div>`; }

function ecranAccueil(L, menu) {
  const o = L.opt;
  const hero = o.hero;
  const onDark = ["aplat", "drapeau"].includes(hero) || o.fond === "photo";
  const reprendre = o.reprendre === "off" ? `<div class="b off">${ic("hist")} Reprendre la dernière navigation</div>` : "";
  const menuHtml = menu ? `<div class="card" style="position:absolute; right:10px; top:56px; z-index:5; padding:6px 0; min-width:190px; font-size:1.05em">
     ${[["people","Contacts"],["gear","Paramètres"],["card","Quota et abonnement"],["map","Mes amis en mer"],["bell","Alertes SOS"],["help","Assistance"],["out","Se déconnecter"]].map(([i,t]) => `<div style="padding:7px 14px; display:flex; gap:10px; align-items:center">${o.icones === "oui" ? `<span style="color:var(--primary)">${ic(i)}</span>` : ""}${t}</div>`).join("")}
   </div>` : "";
  return `${statusBar()}
  <div class="hero" data-hero="${hero}">
    <div class="brand"><img src="${IMG.logo}" alt=""><div><div class="nom t">NautiLink</div><div class="sig">Your sea, your safety, your story.</div></div></div>
    <div class="dots">${ic("dots")}</div>
    ${vague(o.fond === "photo" ? "transparent" : "var(--primary)", o.fond === "photo" ? "transparent" : (o.fond === "degrade" || o.fond === "uni" ? "var(--bg2)" : "var(--bg)"))}
  </div>
  ${menuHtml}
  <div class="body" style="gap:12px; padding-top:${hero === "aucun" ? 14 : 16}px">
    <div class="b">${ic("play")} Démarrer navigation</div>
    ${reprendre}
    <div class="b ${o.reprendre === "cache" ? "soft" : ""}">${ic("hist")} Navigations enregistrées</div>
    <div style="height:6px"></div>
    <div class="b sos big">SOS - Mayday</div>
    <div class="center muted" style="font-size:.92em; ${onDark && o.fond === "photo" ? "color:#fff" : ""}">En cas de détresse, alertez d'abord par le canal 16 de la VHF ou le 196.</div>
    <div class="lk center" style="${o.fond === "photo" ? "color:#fff" : ""}">${ic("shield")} Règles de sécurité en mer</div>
    <div class="sponsor"><img src="${IMG.sponsor}" alt="Guidon SRT"></div>
    <div class="center ul" style="font-size:.95em; ${o.fond === "photo" ? "color:#fff" : ""}">Version gratuite</div>
  </div>${sysBar()}`;
}

function ecranDemarrer(L) {
  const r = (n, a, e, s) => `<tr><td>${n}</td><td class="c"><span class="ck ${a ? "" : "no"}">${a ? "✓" : ""}</span></td><td class="c"><span class="ck ${e ? "" : "no"}">${e ? "✓" : ""}</span></td><td class="c"><span class="ck ${s ? "" : "no"}">${s ? "✓" : ""}</span></td></tr>`;
  return `${statusBar()}${appbar("Démarrer navigation")}
  <div class="body">
    <div class="t h" style="margin:0">Bateau : Canette</div>
    <div class="field"><span class="muted">Destination (facultative)</span></div>
    <div class="lk">${ic("map")} Choisir sur la carte</div>
    <div class="row">
      <div class="field"><span class="lab">Personnes à bord</span><span class="val">2 <span>▾</span></span></div>
      <div class="field"><span class="lab">Envoi automatique</span><span class="val">30 min <span>▾</span></span></div>
    </div>
    <div class="b">${ic("play")} Début de navigation</div>
    <div class="lk">${ic("tune")} Paramètres de cette navigation</div>
    <div class="card">
      <div class="t" style="font-size:1.1em; margin-bottom:4px">Personnes alertées</div>
      <table class="amis"><tr><th></th><th>Alerte seulement</th><th>E-mail</th><th>SMS</th></tr>
        ${r("Guigui le Nav2", 1, 1, 1)}${r("nav4", 1, 1, 0)}${r("test", 1, 1, 1)}
      </table>
      <div class="lk" style="margin-top:6px">${ic("user")} Ajouter une personne</div>
    </div>
  </div>${sysBar()}`;
}

function ecranEnCours(L) {
  const o = L.opt;
  const pan = `<div class="b pan ${o.pan === "contour" ? "contour" : ""}">${ic("warn")} PAN - Incident</div>`;
  const sos = `<div class="b sos">SOS - Mayday</div>`;
  const term = `<div class="b ${o.terminer === "plein" ? "" : o.terminer}">${ic("fin")} Terminer la navigation</div>`;
  const journal = `<div class="t h">Journal de bord</div>
    <div class="journal">
      <div class="ev"><span class="ico">${ic("tune")}</span><div><b>07:52 · Paramètres navigation</b><span class="muted">bateau Canette ; 2 personnes ; positions : 30 min</span></div></div>
      <div class="ev"><span class="ico">${ic("flag")}</span><div><b>07:52 · Début de navigation</b><span class="muted">48.81912, 2.24844</span></div></div>
    </div>`;
  if (o.disposition === "tuiles") {
    return `${statusBar()}${appbar("Canette")}
    <div class="body">
      <div class="tiles">
        <div class="stat"><div class="k">Depuis le début</div><div class="v">00:00:08</div></div>
        <div class="stat"><div class="k">Prochain envoi</div><div class="v">08:22</div></div>
      </div>
      <div class="tiles">
        <div class="b tile">${ic("target")} Position</div>
        <div class="b tile soft">${ic("note")} Note</div>
        <div class="b tile soft">${ic("cam")} Photo</div>
        <div class="b tile soft">${ic("mic")} Vocal</div>
      </div>
      <div class="row">${pan}${sos}</div>
      <div class="lk center">${ic("cloud")} Météo marine</div>
      ${term}${journal}
    </div>${sysBar()}`;
  }
  if (o.disposition === "barre") {
    return `${statusBar()}${appbar("Canette")}
    <div class="body">
      <div class="tiles">
        <div class="stat"><div class="k">Durée</div><div class="v">00:00:08</div></div>
        <div class="stat"><div class="k">Prochain envoi</div><div class="v">08:22</div></div>
        <div class="stat"><div class="k">Distance</div><div class="v">0,0 M</div></div>
        <div class="stat"><div class="k">Météo</div><div class="v" style="font-size:1em">${ic("cloud")} SO 12 nd</div></div>
      </div>
      <div class="b">${ic("target")} Envoyer position</div>
      <div class="row"><div class="b col soft">${ic("note")}Note</div><div class="b col soft">${ic("cam")}Photo</div><div class="b col soft">${ic("mic")}Vocal</div></div>
      ${pan}
      ${term}${journal}
      <div style="height:40px"></div>
    </div>
    <div class="tabbar"><span class="on">${ic("home")}Navigation</span><span>${ic("list")}Journal</span><span class="fab">SOS</span><span>${ic("map")}Carte</span><span>${ic("people")}Amis</span></div>${sysBar()}`;
  }
  return `${statusBar()}${appbar("Canette")}
  <div class="body">
    <div class="t" style="font-size:1.15em">Canette — 2026-12-05 07:52</div>
    <div class="card chrono"><div class="muted">Depuis le début</div><div class="n">00:00:08</div></div>
    <div class="muted center">Dernier envoi 07:52, prochain prévu 08:22</div>
    <div class="lk">${ic("cloud")} Météo marine</div>
    <div class="b">${ic("target")} Envoyer position</div>
    <div class="row"><div class="b col">${ic("note")}Note</div><div class="b col">${ic("cam")}Photo</div><div class="b col">${ic("mic")}Vocal</div></div>
    <div class="row">${pan}${sos}</div>
    ${term}${journal}
  </div>${sysBar()}`;
}

function ecranRecap(L) {
  return `${statusBar()}${appbar("Récapitulatif")}
  <div class="body">
    <div class="t" style="font-size:1.2em">Canette — 2026-12-05 07:52</div>
    <div class="tiles">
      <div class="stat"><div class="k">Durée</div><div class="v">00:01</div></div>
      <div class="stat"><div class="k">Distance</div><div class="v">0,0 M</div></div>
    </div>
    <div class="card"><dl class="fiche" style="margin:0">
      <dt>Bateau</dt><dd>Canette</dd><dt>À bord</dt><dd>2 personnes</dd><dt>Chef de bord</dt><dd>Guillaume M.</dd>
      <dt>Départ</dt><dd>5 déc. 2026, 07:52</dd><dt>Lieu</dt><dd>Les Chartreux</dd></dl></div>
    <div class="map">${carteSvg("#0B7F86")}</div>
    <div class="t h">Journal de bord</div>
    <div class="journal">
      <div class="ev"><span class="ico">${ic("fin")}</span><div><b>07:53 · Fin de navigation</b><span class="muted">48.81909, 2.24848</span></div></div>
      <div class="ev"><span class="ico">${ic("pin")}</span><div><b>07:52 · Position envoyée</b><span class="muted">Les Chartreux · 48.81911, 2.24846</span></div></div>
    </div>
    <div class="b">${ic("home")} Retour à l'accueil</div>
  </div>${sysBar()}`;
}

const ECRANS = {
  accueil: { titre: "Accueil", f: (L) => ecranAccueil(L, false) },
  menu: { titre: "Menu ⋮", f: (L) => ecranAccueil(L, true) },
  demarrer: { titre: "Démarrer navigation", f: ecranDemarrer },
  encours: { titre: "Navigation en cours", f: ecranEnCours },
  recap: { titre: "Récapitulatif", f: ecranRecap },
};

/* Dessine un téléphone pour le look L (complet) et l'écran donné. */
function telephone(L, ecran) {
  const el = document.createElement("div");
  el.className = "phone";
  el.dataset.fond = L.opt.fond;
  for (const [k, v] of Object.entries(L.vars)) el.style.setProperty("--" + k, v);
  el.innerHTML = `<div class="screen">${ECRANS[ecran].f(L)}</div>`;
  if (L.opt.verre) el.querySelectorAll(".card, .stat, .field").forEach((c) => c.classList.add("glass"));
  if (L.opt.titreItalique) el.querySelectorAll(".t").forEach((t) => (t.style.fontStyle = "italic"));
  if (L.opt.fond === "photo") el.querySelectorAll(".appbar, .status, .t.h").forEach((t) => (t.style.color = "#fff"));
  el.querySelectorAll(".map svg path[stroke-width='3'][fill='none']").forEach((p) => p.setAttribute("stroke", L.vars.primary));
  return el;
}

/* Contraste WCAG entre deux couleurs #RRGGBB (les couleurs translucides sont ignorées). */
function contraste(a, b) {
  const lum = (h) => {
    const m = /^#([0-9a-f]{6})$/i.exec((h || "").trim());
    if (!m) return null;
    const n = parseInt(m[1], 16);
    return [n >> 16, (n >> 8) & 255, n & 255].map((c) => { c /= 255; return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4; })
      .reduce((s, c, i) => s + c * [0.2126, 0.7152, 0.0722][i], 0);
  };
  const x = lum(a), y = lum(b);
  if (x === null || y === null) return null;
  return (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05);
}
