// Muestra en un toast los errores de peticiones htmx: htmx no swapea
// respuestas 4xx/5xx, así que sin esto el usuario no ve nada al fallar
// un voto, un follow, un guardado, etc. (sesión expirada, CSRF, 404...).
(function () {
  var toast = document.getElementById("htmx-toast");
  if (!toast) return;
  var timer = null;
  document.body.addEventListener("htmx:responseError", function (evt) {
    var xhr = evt.detail.xhr;
    var msg = (xhr && xhr.responseText || "").trim();
    toast.textContent = msg || "algo salió mal";
    toast.classList.remove("hidden");
    clearTimeout(timer);
    timer = setTimeout(function () {
      toast.classList.add("hidden");
    }, 4000);
  });
})();