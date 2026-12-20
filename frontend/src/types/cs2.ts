export type Team = { slug: string; name: string; tag: string; logoUrl: string | null; countryCode: string | null };

export type EventSummary = {
  slug: string;
  name: string;
  startsAt: string | null;
  endsAt: string | null;
  location: string | null;
  prizePool: number | null;
  currency: string | null;
};

export type MatchMap = {
  number: number;
  name: string;
  team1Score: number;
  team2Score: number;
  winner: string | null;
  pickedBy: string | null;
};

export type Match = {
  id: number;
  event: { slug: string; name: string };
  stage: string;
  bestOf: number | null;
  startsAt: string | null;
  team1: Team;
  team2: Team;
  team1Score: number;
  team2Score: number;
  winner: string | null;
  maps: MatchMap[];
};

export type StandingGroup = {
  placement: string;
  placementFrom: number | null;
  placementTo: number | null;
  prize: number | null;
  currency: string | null;
  teams: Team[];
};

export type StandingsResponse = { event: EventSummary; standings: StandingGroup[] };

export type MatchesPage = { matches: Match[]; total: number; page: number; perPage: number; totalPages: number };

export type MatchesQuery = { event?: string; team?: string; page: number; perPage: number };

export type TeamEvent = {
  slug: string;
  name: string;
  placement: string;
  placementFrom: number | null;
  placementTo: number | null;
  prize: number | null;
  currency: string | null;
};

export type TeamResponse = {
  team: Team;
  record: { wins: number; losses: number };
  events: TeamEvent[];
  matches: Match[];
};
