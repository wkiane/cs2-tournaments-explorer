import { useNavigate, useParams } from 'react-router-dom';
import EventSelect from '../components/EventSelect';
import ResourceState from '../components/ResourceState';
import StandingRow from '../components/StandingRow';
import StateMessage from '../components/StateMessage';
import { useStandings } from '../hooks/useCs2';

const DEFAULT_EVENT = 'pgl-major-singapore-2026';

export default function StandingsPage() {
  const slug = useParams().slug ?? DEFAULT_EVENT;
  const navigate = useNavigate();
  const { data, error, loading } = useStandings(slug);

  return (
    <section aria-labelledby="standings-title">
      <div className="mb-6 flex flex-wrap items-end justify-between gap-4">
        <h1 id="standings-title" className="font-display text-5xl font-extrabold">
          {data?.event.name ?? 'Classificação'}
        </h1>
        <EventSelect value={slug} onChange={(s) => navigate(`/events/${s}`)} />
      </div>
      <ResourceState loading={loading} error={error} notFound="Evento não encontrado.">
        {data && data.standings.length === 0 ? (
          <StateMessage kind="empty">Este evento ainda não tem classificação.</StateMessage>
        ) : (
          <ol className="space-y-2">
            {data?.standings.map((g) => <StandingRow key={g.placementFrom ?? 'none'} group={g} />)}
          </ol>
        )}
      </ResourceState>
    </section>
  );
}
