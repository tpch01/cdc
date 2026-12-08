// Los enlaces ya compartidos solo llevan el fragmento, que el servidor no recibe.
(function () {
  function resolveComment() {
    var match = /^#c([1-9][0-9]*)$/.exec(window.location.hash);
    if (!match || document.getElementById("c" + match[1])) {
      return;
    }
    var url = new URL(window.location.href);
    if (url.searchParams.has("comentario")) {
      return;
    }
    url.searchParams.delete("pagina");
    url.searchParams.set("comentario", match[1]);
    window.location.replace(url.href);
  }

  resolveComment();
  window.addEventListener("hashchange", resolveComment);
})();
