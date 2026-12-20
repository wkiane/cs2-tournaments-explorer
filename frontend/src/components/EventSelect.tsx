import { useEvents } from '../hooks/useCs2';

type EventSelectProps = { value: string; onChange: (slug: string) => void; allowAll?: boolean };

export default function EventSelect({ value, onChange, allowAll = false }: EventSelectProps) {
  const { data: events } = useEvents();
  return (
    <label className="flex items-center gap-2 text-sm text-mist">
      Evento
      <select
        value={value}
        onChange={(e) => onChange(e.target.value)}
        className="border border-line bg-panel px-2 py-1.5 text-white focus-visible:outline-2 focus-visible:outline-gold"
      >
        {allowAll && <option value="">Todos os eventos</option>}
        {(events ?? []).map((ev) => (
          <option key={ev.slug} value={ev.slug}>{ev.name}</option>
        ))}
      </select>
    </label>
  );
}
