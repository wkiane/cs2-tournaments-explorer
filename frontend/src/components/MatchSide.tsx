import type { Match, Team } from '../types/cs2';
import TeamLink from './TeamLink';

type MatchSideProps = { match: Match; team: Team; score: number; right?: boolean };

export default function MatchSide({ match, team, score, right }: MatchSideProps) {
  const won = match.winner === team.slug;
  return (
    <div className={`flex flex-1 items-center gap-3 ${right ? 'flex-row-reverse text-right' : ''}`}>
      <TeamLink team={team} size={36} className={`font-display text-2xl font-bold ${won ? 'text-gold' : 'text-mist'} ${right ? 'flex-row-reverse' : ''}`} />
      <span aria-label={won ? 'vencedor' : undefined} className={`font-display text-4xl font-extrabold tabular-nums ${won ? 'text-gold' : 'text-mist'}`}>
        {score}
      </span>
    </div>
  );
}
