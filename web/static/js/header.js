(function () {
  var header = document.querySelector(".site-header");
  var root = document.documentElement;

  function updateScrollPadding() {
    root.style.setProperty("--site-header-height", header.offsetHeight + "px");
  }

  // Medir antes de que el navegador resuelva el fragmento inicial.
  updateScrollPadding();
  new ResizeObserver(updateScrollPadding).observe(header);
})();
