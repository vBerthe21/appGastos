// Modo oscuro. Este archivo se carga en el <head>, antes de dibujar la página,
// para que si elegiste oscuro no se vea un "flash" blanco al entrar.

// 1. Al cargar cualquier pantalla: si quedó guardado "oscuro", lo aplicamos.
if (localStorage.getItem("tema") === "oscuro") {
  document.documentElement.dataset.tema = "oscuro"; // <html data-tema="oscuro">
}

// 2. Lo llama el interruptor de Ajustes cada vez que lo tocás.
function cambiarTema(oscuro) {
  if (oscuro) {
    document.documentElement.dataset.tema = "oscuro";
    localStorage.setItem("tema", "oscuro");
  } else {
    delete document.documentElement.dataset.tema;
    localStorage.removeItem("tema");
  }
}

// 3. Cuando la página terminó de cargar, dejamos el interruptor en la posición correcta.
document.addEventListener("DOMContentLoaded", function () {
  const interruptor = document.getElementById("modo-oscuro");
  if (interruptor) {
    interruptor.checked = localStorage.getItem("tema") === "oscuro";
  }
});

// 4. Registrar el service worker (lo necesita la app instalable).
if ("serviceWorker" in navigator) {
  navigator.serviceWorker.register("/sw.js");
}
