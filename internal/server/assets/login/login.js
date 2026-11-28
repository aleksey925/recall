(function () {
  function offline() {
    var note = document.querySelector('[data-testid=login-offline]');
    if (note) note.hidden = navigator.onLine;
  }
  window.addEventListener('online', offline);
  window.addEventListener('offline', offline);
  document.addEventListener('DOMContentLoaded', offline);
})();
