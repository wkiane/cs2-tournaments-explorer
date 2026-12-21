/** Espera em segundos, legível: "42 s", "5 min", "1 h 30 min". Arredonda para cima. */
export function waitText(s: number): string {
  if (s < 60) return `${s} s`;
  if (s < 3600) return `${Math.ceil(s / 60)} min`;
  const total = Math.ceil(s / 60);
  const h = Math.floor(total / 60);
  const m = total % 60;
  return m ? `${h} h ${m} min` : `${h} h`;
}
