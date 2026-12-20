import { useSearchParams } from 'react-router-dom';
import { PER_PAGE_OPTIONS } from '../components/Pagination';

/** page e perPage na query string. Valores inválidos caem no padrão (1 e 20). */
export function usePaging() {
  const [params, setParams] = useSearchParams();
  const page = Math.max(1, Math.floor(Number(params.get('page'))) || 1);
  const rawPer = Number(params.get('perPage'));
  const perPage = PER_PAGE_OPTIONS.includes(rawPer) ? rawPer : 20;

  const update = (changes: Record<string, string | null>) =>
    setParams((prev) => {
      const next = new URLSearchParams(prev);
      for (const [k, v] of Object.entries(changes)) {
        if (v) next.set(k, v);
        else next.delete(k);
      }
      return next;
    });

  return {
    params,
    page,
    perPage,
    setPage: (p: number) => update({ page: String(p) }),
    setPerPage: (n: number) => update({ perPage: String(n), page: null }),
    update,
  };
}
