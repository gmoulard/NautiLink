// Log de nav (TODO-6.21) : la fenêtre d'aperçu d'une navigation s'ouvre à
// droite de la ligne, en dessous, ou au-dessus quand la place manque en bas
// de l'écran (selon le défilement). Sans JavaScript : toujours en dessous.
(function () {
  function placer(li) {
    var bulle = li.querySelector(".bulle");
    if (!bulle) return;
    li.classList.remove("au-dessus");
    var r = bulle.getBoundingClientRect();
    if (r.height === 0) return;
    var haut = li.getBoundingClientRect().top;
    if (r.bottom > window.innerHeight && haut > r.height + 8) {
      li.classList.add("au-dessus");
    }
  }
  var actif = null;
  document.querySelectorAll("ul.log li.navigation").forEach(function (li) {
    function ouvrir() { actif = li; placer(li); }
    li.addEventListener("mouseenter", ouvrir);
    li.addEventListener("focusin", ouvrir);
    li.addEventListener("mouseleave", function () { if (actif === li) actif = null; });
  });
  window.addEventListener("scroll", function () { if (actif) placer(actif); }, { passive: true });
})();
