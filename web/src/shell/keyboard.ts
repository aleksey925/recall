export interface KeyboardInsets {
  top: number;
  bottom: number;
}

export function keyboardInsets(innerHeight: number, viewport: Pick<VisualViewport, 'height' | 'offsetTop' | 'scale'>): KeyboardInsets {
  const bottom = Math.round(innerHeight - viewport.height - viewport.offsetTop);
  if (viewport.scale > 1.01 || bottom <= 0) {
    return { top: 0, bottom: 0 };
  }
  return { top: Math.max(0, Math.round(viewport.offsetTop)), bottom };
}

function setLength(name: string, px: number): void {
  if (px === 0) {
    document.documentElement.style.removeProperty(name);
  } else {
    document.documentElement.style.setProperty(name, `${px}px`);
  }
}

export function watchKeyboard(): void {
  const viewport = window.visualViewport;
  if (viewport === null) {
    return;
  }
  const update = () => {
    const insets = keyboardInsets(window.innerHeight, viewport);
    setLength('--keyboard-top', insets.top);
    setLength('--keyboard', insets.bottom);
  };
  viewport.addEventListener('resize', update);
  viewport.addEventListener('scroll', update);
}
