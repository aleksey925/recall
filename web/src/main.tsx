import '@mantine/core/styles/baseline.css';
import '@mantine/core/styles/default-css-variables.css';
import '@mantine/core/styles/global.css';
import '@mantine/core/styles/ModalBase.css';
import '@mantine/core/styles/Modal.css';
import '@mantine/core/styles/Overlay.css';
import '@mantine/core/styles/Paper.css';
import '@fontsource-variable/inter/wght.css';
import 'virtual:recall-themes.css';
import './global.css';

import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';

import { App } from './App.tsx';
import { watchUpdates } from './offline/update';
import { watchKeyboard } from './shell/keyboard';
import { applyTheme, themeChoice } from './theme';
import { warmUpOnFirstTap } from './tts/speech';

applyTheme(themeChoice());
watchKeyboard();
warmUpOnFirstTap();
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
