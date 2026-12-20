import { useParams } from 'react-router-dom';
import MatchList from '../components/MatchList';
import ResourceState from '../components/ResourceState';
import TeamEventRow from '../components/TeamEventRow';
import TeamLogo from '../components/TeamLogo';
import { useTeam } from '../hooks/useCs2';

export default function TeamPage() {
  const slug = useParams().slug ?? '';
  const { data, error, loading } = useTeam(slug);

  return (
    <ResourceState loading={loading} error={error} notFound="Equipe não encontrada.">
      {data && (
        <>
          <header className="mb-8 flex items-center gap-5">
            <TeamLogo team={data.team} size={88} />
            <div>
              <h1 className="font-display text-5xl font-extrabold">{data.team.name}</h1>
              <p className="text-mist">
                {data.team.countryCode ?? 'País desconhecido'} · {data.record.wins} vitórias, {data.record.losses} derrotas
              </p>
            </div>
          </header>
          {data.events.length > 0 && (
            <section aria-labelledby="team-events" className="mb-8">
              <h2 id="team-events" className="mb-3 font-display text-2xl font-bold">Colocações</h2>
              <ul className="space-y-2">{data.events.map((e) => <TeamEventRow key={e.slug} event={e} />)}</ul>
            </section>
          )}
          <section aria-labelledby="team-matches">
            <h2 id="team-matches" className="mb-3 font-display text-2xl font-bold">Partidas</h2>
            <MatchList team={slug} />
          </section>
        </>
      )}
    </ResourceState>
  );
}
