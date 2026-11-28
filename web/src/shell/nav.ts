import { useNavigate } from 'react-router';

export function historyIndex(): number {
  return (window.history.state as { idx?: number } | null)?.idx ?? 0;
}

export function useBack(fallback: string): () => void {
  const navigate = useNavigate();
  return () => {
    if (historyIndex() > 0) {
      void navigate(-1);
    } else {
      void navigate(fallback, { replace: true });
    }
  };
}

export function isStandalone(): boolean {
  const ios = (navigator as Navigator & { standalone?: boolean }).standalone === true;
  return ios || (typeof matchMedia !== 'undefined' && matchMedia('(display-mode: standalone)').matches);
}
