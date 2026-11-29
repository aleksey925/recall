import type { ReactNode } from 'react';

import f from './form.module.css';

interface FillFieldProps {
  filling: boolean;
  arrived: boolean;
  text: string;
  lang?: string;
  children: ReactNode;
}

export function FillField({ filling, arrived, text, lang, children }: FillFieldProps) {
  const className = [f.field, filling ? f.filling : '', arrived ? f.arrived : ''].filter((c) => c !== '').join(' ');
  return (
    <div className={className}>
      {children}
      {filling && (
        <span className={f.shimmer} aria-hidden="true">
          <span lang={lang}>{text}</span>
        </span>
      )}
    </div>
  );
}
