import { Link } from 'react-router-dom';
import type { TeamEvent } from '../types/cs2';
import { formatMoney, formatPlacement } from '../utils/format';

type TeamEventRowProps = { event: TeamEvent };

export default function TeamEventRow({ event }: TeamEventRowProps) {
  const prize = formatMoney(event.prize, event.currency);
  return (
    <li className="flex items-baseline gap-4 border-l-4 border-gold bg-panel p-3">
      <span className="w-20 font-display text-3xl font-extrabold text-gold">{formatPlacement(event.placementFrom, event.placementTo)}</span>
      <Link to={`/events/${event.slug}`} className="flex-1 hover:underline focus-visible:outline-2 focus-visible:outline-gold">{event.name}</Link>
      {prize && <span className="text-sm text-mist">{prize}</span>}
    </li>
  );
}
