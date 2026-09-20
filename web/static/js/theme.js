// Aplica tema (paleta) y modo (claro/oscuro/auto) leyendo data-tema y
// data-theme del <html>, que el servidor setea desde las cookies cdc_tema y
// cdc_theme. Se carga sin defer en <head> para evitar el flash del tema
// incorrecto antes del primer paint.
(function () {
  var root = document.documentElement;
  var tema = root.getAttribute("data-tema") || "azul";
  var modo = root.getAttribute("data-theme") || "auto";
  var mq = window.matchMedia("(prefers-color-scheme: dark)");

  if (tema !== "azul") {
    root.classList.add("tema-" + tema);
  }

  function apply() {
    var dark = modo === "oscuro" || (modo === "auto" && mq.matches);
    root.classList.toggle("dark", dark);
  }

  apply();
  if (modo === "auto" && mq.addEventListener) {
    mq.addEventListener("change", apply);
  }
})();
