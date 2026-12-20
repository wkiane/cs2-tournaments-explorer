import type { ReactNode } from 'react';
import { ApiError } from '../services/api';
import StateMessage from './StateMessage';

type ResourceStateProps = { loading: boolean; error: unknown; notFound: string; children: ReactNode };

/** Mostra carregando ou erro; só renderiza `children` quando há dados. */
export default function ResourceState({ loading, error, notFound, children }: ResourceStateProps) {
  if (loading) return <StateMessage kind="loading">Carregando</StateMessage>;
  if (error instanceof ApiError && error.status === 404) return <StateMessage kind="error">{notFound}</StateMessage>;
  if (error) return <StateMessage kind="error">Não foi possível carregar os dados. Confira se a API está no ar e recarregue a página.</StateMessage>;
  return <>{children}</>;
}
