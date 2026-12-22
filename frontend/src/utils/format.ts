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

const tokenWord = (n: number) => (n === 1 ? 'token' : 'tokens');

/** "3.357 tokens" */
export const formatTokens = (n: number) => `${n.toLocaleString('pt-BR')} ${tokenWord(n)}`;

/** "3,4 mil tokens"; a partir de um milhão o português pede "de". */
export const formatTokensShort = (n: number) => {
  const short = new Intl.NumberFormat('pt-BR', { notation: 'compact', maximumFractionDigits: 1 }).format(n);
  return `${short} ${/\s(mi|bi|tri)$/.test(short) ? 'de ' : ''}${tokenWord(n)}`;
};
