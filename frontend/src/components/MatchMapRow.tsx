import type { Match, MatchMap } from '../types/cs2';

type MatchMapRowProps = { map: MatchMap; match: Match };

export default function MatchMapRow({ map, match }: MatchMapRowProps) {
  const tag = (slug: string | null) => [match.team1, match.team2].find((t) => t.slug === slug)?.tag ?? null;
  const winner = tag(map.winner);
  const picker = tag(map.pickedBy);
  const s1Wins = map.winner === match.team1.slug;
  const s2Wins = map.winner === match.team2.slug;
  return (
    <li className="flex items-center gap-3 py-1.5 text-sm">
      <span className="w-24 font-semibold">{map.name}</span>
      <span className="w-20 font-display text-lg font-bold tabular-nums">
        <span className={s1Wins ? 'text-gold' : 'text-mist'}>{map.team1Score}</span>
        <span className="text-mist"> - </span>
        <span className={s2Wins ? 'text-gold' : 'text-mist'}>{map.team2Score}</span>
      </span>
      <span className="text-mist">
        {winner ? `${winner} venceu` : 'Sem vencedor'} · {picker ? `escolha ${picker}` : 'decisivo'}
      </span>
    </li>
  );
}
