import { cs2Service } from '../services/cs2Service';
import type { MatchesQuery } from '../types/cs2';
import { useResource } from './useResource';

export const useEvents = () => useResource('events', cs2Service.events);
export const useStandings = (slug: string) => useResource(`st:${slug}`, () => cs2Service.standings(slug));
export const useTeam = (slug: string) => useResource(`team:${slug}`, () => cs2Service.team(slug));
export const useMatches = (q: MatchesQuery) =>
  useResource(`m:${q.event}:${q.team}:${q.page}:${q.perPage}`, () => cs2Service.matches(q));
