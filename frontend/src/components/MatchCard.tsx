import type { Match } from '../types/cs2';
import { formatDate } from '../utils/format';
import MatchMapRow from './MatchMapRow';
import MatchSide from './MatchSide';

type MatchCardProps = { match: Match };

export default function MatchCard({ match }: MatchCardProps) {
  return (
    <li className="border border-line bg-panel p-4">
      <p className="mb-3 text-sm text-mist">
        {match.stage} · {formatDate(match.startsAt)} · {match.event.name}
        {match.bestOf ? ` · MD${match.bestOf}` : ''}
      </p>
      <div className="flex items-center gap-3">
        <MatchSide match={match} team={match.team1} score={match.team1Score} />
        <span className="text-mist" aria-hidden="true">x</span>
        <MatchSide match={match} team={match.team2} score={match.team2Score} right />
      </div>
      {match.maps.length > 0 && (
        <ul aria-label="Mapas" className="mt-3 divide-y divide-line border-t border-line pt-1">
          {match.maps.map((m) => <MatchMapRow key={m.number} map={m} match={match} />)}
        </ul>
      )}
    </li>
  );
}
