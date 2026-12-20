import { useMatches } from '../hooks/useCs2';
import { usePaging } from '../hooks/usePaging';
import MatchCard from './MatchCard';
import Pagination from './Pagination';
import ResourceState from './ResourceState';
import StateMessage from './StateMessage';

type MatchListProps = { event?: string; team?: string };

export default function MatchList({ event, team }: MatchListProps) {
  const { page, perPage, setPage, setPerPage } = usePaging();
  const { data, error, loading } = useMatches({ event, team, page, perPage });

  return (
    <ResourceState loading={loading} error={error} notFound="Evento ou equipe não encontrado.">
      {data && data.total === 0 ? (
        <StateMessage kind="empty">Nenhuma partida encontrada.</StateMessage>
      ) : (
        data && (
          <>
            <ul className="space-y-3">{data.matches.map((m) => <MatchCard key={m.id} match={m} />)}</ul>
            {data.matches.length === 0 && <StateMessage kind="empty">Esta página não tem partidas.</StateMessage>}
            <Pagination page={page} totalPages={data.totalPages} perPage={perPage} onPage={setPage} onPerPage={setPerPage} />
          </>
        )
      )}
    </ResourceState>
  );
}
