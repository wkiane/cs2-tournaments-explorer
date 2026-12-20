import type { Team } from '../types/cs2';

type TeamLogoProps = { team: Team; size?: number };

export default function TeamLogo({ team, size = 32 }: TeamLogoProps) {
  const box = { width: size, height: size };
  return team.logoUrl ? (
    <img src={team.logoUrl} alt="" style={box} className="shrink-0 object-contain" />
  ) : (
    <span aria-hidden="true" style={box} className="grid shrink-0 place-items-center bg-line text-xs font-bold text-mist">
      {team.tag.slice(0, 2)}
    </span>
  );
}
