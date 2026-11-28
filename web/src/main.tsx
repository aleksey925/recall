import '@mantine/core/styles.css';
import '@fontsource-variable/inter/wght.css';
import 'virtual:recall-themes.css';
import './global.css';

import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';

import { App } from './App.tsx';
import { watchUpdates } from './offline/update';
import { applyTheme, themeChoice } from './theme';

applyTheme(themeChoice());
document.addEventListener('touchstart', () => undefined, { passive: true });

const root = document.getElementById('recall-root');
if (root !== null) {
  createRoot(root).render(
    <StrictMode>
      <App />
    </StrictMode>,
  );
}

if ('serviceWorker' in navigator && window.isSecureContext) {
  window.addEventListener('load', () => {
    navigator.serviceWorker
      .register('/sw.js')
      .then(watchUpdates)
      .catch((error: unknown) => console.error('service worker', error));
  });
}
