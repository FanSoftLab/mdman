(function () {
  // Use system preference as initial theme to avoid flash
  // The app will update to user preference after IndexedDB loads
  var resolved = 'dark';
  try {
    resolved = window.matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark';
  } catch (e) { resolved = 'dark'; }
  var isLight = resolved === 'light';
  document.documentElement.dataset.theme = resolved;
  document.documentElement.classList.toggle('theme-light', isLight);
  document.documentElement.classList.toggle('theme-dark', !isLight);
  document.documentElement.style.colorScheme = resolved;
  document.documentElement.style.backgroundColor = isLight ? '#ffffff' : '#0d1117';
})();
