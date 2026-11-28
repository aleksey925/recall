(function () {
  var choice = null;
  try {
    choice = localStorage.getItem('recall.theme');
  } catch (e) {}
  if (choice === 'light' || choice === 'dark') {
    document.documentElement.setAttribute('data-recall-theme', choice);
  }
})();
