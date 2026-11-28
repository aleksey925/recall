(function () {
  try {
    var choice = localStorage.getItem('recall.theme');
    if (choice === 'light' || choice === 'dark') {
      document.documentElement.setAttribute('data-recall-theme', choice);
    }
  } catch (e) {}
  function offline() {
    var note = document.querySelector('[data-testid=login-offline]');
    if (note) note.hidden = navigator.onLine;
  }
  window.addEventListener('online', offline);
  window.addEventListener('offline', offline);
  document.addEventListener('DOMContentLoaded', offline);
})();
