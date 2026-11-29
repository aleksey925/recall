import type { ReactNode } from 'react';

import f from './form.module.css';

interface FillFieldProps {
  filling: boolean;
  arrived: boolean;
  text: string;
  children: ReactNode;
}

export function FillField({ filling, arrived, text, children }: FillFieldProps) {
  const className = [f.field, filling ? f.filling : '', arrived ? f.arrived : ''].filter((c) => c !== '').join(' ');
  return (
    <div className={className}>
      {children}
      {filling && (
        <span className={f.shimmer} aria-hidden="true">
          <span>{text}</span>
        </span>
      )}
    </div>
  );
}
