import type { StandingGroup } from '../types/cs2';
import { formatMoney, formatPlacement } from '../utils/format';
import TeamLink from './TeamLink';

type StandingRowProps = { group: StandingGroup };

export default function StandingRow({ group }: StandingRowProps) {
  const first = group.placementFrom === 1;
  const prize = formatMoney(group.prize, group.currency);
  return (
    <li className={`flex items-center gap-4 border-l-4 bg-panel p-4 ${first ? 'border-gold' : 'border-line'}`}>
      <span className={`w-24 shrink-0 font-display font-extrabold leading-none ${first ? 'text-6xl text-gold' : 'text-4xl text-mist'}`}>
        {formatPlacement(group.placementFrom, group.placementTo)}
      </span>
      <ul className="flex flex-1 flex-wrap gap-x-6 gap-y-2 font-display text-xl font-bold">
        {group.teams.map((t) => (
          <li key={t.slug}><TeamLink team={t} size={first ? 40 : 28} /></li>
        ))}
      </ul>
      {prize && <span className="shrink-0 text-sm text-mist">{prize}</span>}
    </li>
  );
}
