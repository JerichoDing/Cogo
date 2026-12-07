import './workspace.css';

import type { CSSProperties } from 'react';

interface ApiField {
  default: string;
  doc: string;
  name: string;
  type: string;
  values?: string[];
}

type ApiData = Record<string, { fields: ApiField[] }>;

interface GoApiProps {
  data: ApiData;
  name: string;
}

const mono: CSSProperties = { fontFamily: 'var(--docs-font-mono)', fontSize: '0.75rem' };

export function GoApi({ data, name }: GoApiProps) {
  const api = data[name];
  if (!api) throw new Error(`GoApi: no ${name} in the generated api.json`);

  return (
    <dl className="cogo-api" style={{ color: 'var(--cogo-muted)', marginBlock: '0.75rem 2rem' }}>
      {api.fields.map((field) => (
        <div key={field.name}>
          <dt>
            <code style={{ ...mono, color: 'var(--cogo-text)', fontWeight: 600 }}>{field.name}</code>
          </dt>
          <dd style={{ display: 'grid', gap: '0.375rem', margin: 0 }}>
            <code style={{ ...mono, color: 'var(--cogo-link)' }}>{field.type}</code>
            {field.values ? (
              <p style={{ fontSize: '0.8125rem', margin: 0 }}>
                One of <code style={{ ...mono, color: 'var(--cogo-text)' }}>{field.values.join(', ')}</code>.
              </p>
            ) : null}
            {field.doc ? <p style={{ fontSize: '0.875rem', margin: 0 }}>{field.doc.replaceAll('\n', ' ')}</p> : null}
            {field.default ? (
              <p style={{ fontSize: '0.8125rem', margin: 0 }}>
                Defaults to <code style={{ ...mono, color: 'var(--cogo-text)' }}>{field.default}</code>.
              </p>
            ) : null}
          </dd>
        </div>
      ))}
    </dl>
  );
}
