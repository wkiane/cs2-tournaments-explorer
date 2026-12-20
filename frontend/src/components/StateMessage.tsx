type StateMessageProps = { kind: 'loading' | 'empty' | 'error'; children: string };

export default function StateMessage({ kind, children }: StateMessageProps) {
  const tone = kind === 'error' ? 'border-red-400/50 text-red-300' : 'border-line text-mist';
  return (
    <p role={kind === 'error' ? 'alert' : 'status'} className={`border border-dashed p-8 text-center ${tone}`}>
      {kind === 'loading' ? 'Carregando…' : children}
    </p>
  );
}
