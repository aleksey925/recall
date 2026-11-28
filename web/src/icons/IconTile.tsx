import { iconUrl } from './icons';
import s from './icons.module.css';

export function initials(name: string): string {
  return [...(name.trim().split(/\s+/)[0] ?? '')].slice(0, 3).join('');
}

export function IconTile({ icon, name, large = false }: { icon: string | null; name: string; large?: boolean }) {
  const url = iconUrl(icon);
  return (
    <span className={large ? `${s.tile} ${s.large}` : s.tile} aria-hidden="true">
      {url === undefined ? <span className={s.letters}>{initials(name)}</span> : <img className={s.image} src={url} alt="" />}
    </span>
  );
}

export function IconMark({ icon, name }: { icon: string | null; name: string }) {
  const url = iconUrl(icon);
  return url === undefined ? (
    <span className={`${s.mark} ${s.markLetters}`} aria-hidden="true">
      {initials(name).slice(0, 2)}
    </span>
  ) : (
    <img className={s.mark} src={url} alt="" />
  );
}
