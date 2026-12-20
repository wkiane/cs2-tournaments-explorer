import EventSelect from '../components/EventSelect';
import MatchList from '../components/MatchList';
import { usePaging } from '../hooks/usePaging';

export default function MatchesPage() {
  const { params, update } = usePaging();
  const event = params.get('event') ?? '';

  return (
    <section aria-labelledby="matches-title">
      <div className="mb-6 flex flex-wrap items-end justify-between gap-4">
        <h1 id="matches-title" className="font-display text-5xl font-extrabold">Partidas</h1>
        <EventSelect allowAll value={event} onChange={(s) => update({ event: s, page: null })} />
      </div>
      <MatchList event={event || undefined} />
    </section>
  );
}
