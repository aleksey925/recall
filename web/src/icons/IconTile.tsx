import { iconUrl, initials } from './icons';
import s from './icons.module.css';

export function IconTile({ icon, name }: { icon: string | null; name: string }) {
  const url = iconUrl(icon);
  return (
    <span className={s.tile} aria-hidden="true">
      {url === undefined ? <span className={s.letters}>{initials(name)}</span> : <img className={s.image} src={url} alt="" />}
    </span>
  );
}

export function IconMark({ icon, name }: { icon: string | null; name: string }) {
  const url = iconUrl(icon);
  return url === undefined ? (
    <span className={`${s.mark} ${s.markLetters}`} aria-hidden="true" data-testid="icon-letters">
      {initials(name).slice(0, 2)}
    </span>
  ) : (
    <img className={s.mark} src={url} alt="" />
  );
}

export function RowMark({ icon, name }: { icon: string | null; name: string }) {
  return (
    <span className={s.rowMark}>
      <IconMark icon={icon} name={name} />
    </span>
  );
}
