import s from './main.module.css';

export function Main() {
  return (
    <div className={s.main}>
      <div className={s.logo} data-testid="app-title">
        <span className={s.accent}>Re</span>call
      </div>
    </div>
  );
}
