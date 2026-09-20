// Muestra en un toast los errores de peticiones htmx: htmx no swapea
// respuestas 4xx/5xx, así que sin esto el usuario no ve nada al fallar
// un voto, un follow, un guardado, etc. (sesión expirada, CSRF, 404...).
// El contenedor vive en base.html como región live (role="status") y se
// muestra sacándole la clase sr-only, para que los lectores de pantalla
// también anuncien el mensaje.
(function () {
  var toast = document.getElementById("htmx-toast");
  if (!toast) return;
  var timer = null;

  function show(msg) {
    toast.textContent = msg || "algo salió mal";
    toast.classList.remove("sr-only");
    clearTimeout(timer);
    timer = setTimeout(function () {
      toast.classList.add("sr-only");
      toast.textContent = "";
    }, 4000);
  }

  document.body.addEventListener("htmx:responseError", function (evt) {
    var xhr = evt.detail.xhr;
    show(((xhr && xhr.responseText) || "").trim());
  });

  document.body.addEventListener("htmx:sendError", function () {
    show("sin conexión: no se pudo enviar la petición");
  });
})();
