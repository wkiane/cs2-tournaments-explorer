export const formatDate = (iso: string | null) =>
  iso ? new Date(iso).toLocaleDateString('pt-BR', { day: '2-digit', month: 'short', year: 'numeric', timeZone: 'UTC' }) : 'Data a definir';

export const formatMoney = (value: number | null, currency: string | null) =>
  value === null ? null : new Intl.NumberFormat('en-US', { style: 'currency', currency: currency ?? 'USD', maximumFractionDigits: 0 }).format(value);

export const formatPlacement = (from: number | null, to: number | null) =>
  from === null ? 'Sem colocação' : from === to || to === null ? `${from}º` : `${from}º-${to}º`;

/** Hora se for hoje, senão dia e mês curtos. */
export const formatShort = (iso: string, now = new Date()) => {
  const d = new Date(iso);
  return d.toDateString() === now.toDateString()
    ? d.toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })
    : d.toLocaleDateString('pt-BR', { day: '2-digit', month: 'short' });
};
