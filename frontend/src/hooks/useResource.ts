import { useEffect, useState } from 'react';

type State<T> = { key: string; data: T | null; error: unknown };

/** Carrega `load` quando `key` muda. `loading` é derivado: a chave pedida ainda não tem resposta. */
export function useResource<T>(key: string, load: () => Promise<T>) {
  const [state, setState] = useState<State<T> | null>(null);

  useEffect(() => {
    let live = true;
    load().then(
      (data) => live && setState({ key, data, error: null }),
      (error: unknown) => live && setState({ key, data: null, error }),
    );
    return () => {
      live = false;
    };
    // `load` é recriado a cada render; `key` identifica a requisição.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key]);

  const ready = state?.key === key ? state : null;
  return { data: ready?.data ?? null, error: ready?.error ?? null, loading: ready === null };
}
