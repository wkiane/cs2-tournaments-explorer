import { Link } from 'react-router-dom';
import type { Team } from '../types/cs2';
import TeamLogo from './TeamLogo';

type TeamLinkProps = { team: Team; size?: number; className?: string };

export default function TeamLink({ team, size, className = '' }: TeamLinkProps) {
  return (
    <Link
      to={`/teams/${team.slug}`}
      className={`inline-flex items-center gap-2 hover:underline focus-visible:outline-2 focus-visible:outline-gold ${className}`}
    >
      <TeamLogo team={team} size={size} />
      <span>{team.name}</span>
    </Link>
  );
}
