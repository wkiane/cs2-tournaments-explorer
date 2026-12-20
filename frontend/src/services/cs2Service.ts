import { request } from './api';
import type { EventSummary, MatchesPage, MatchesQuery, StandingsResponse, TeamResponse } from '../types/cs2';

export const cs2Service = {
  events: () => request<{ events: EventSummary[] }>('/events').then((r) => r.events),
  standings: (slug: string) => request<StandingsResponse>(`/events/${encodeURIComponent(slug)}/standings`),
  team: (slug: string) => request<TeamResponse>(`/teams/${encodeURIComponent(slug)}`),
  matches: ({ event, team, page, perPage }: MatchesQuery) => {
    const q = new URLSearchParams({ page: String(page), perPage: String(perPage) });
    if (event) q.set('event', event);
    if (team) q.set('team', team);
    return request<MatchesPage>(`/matches?${q}`);
  },
};
