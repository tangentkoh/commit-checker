export interface StatusResponse {
  username: string;
  affection_score: number;
  emotional_status: "tsun" | "dere" | "akire" | "anshun";
  latest_message: string;
  last_pushed_at?: string;
  minutes_since_push?: number;
  time_formatted?: string;
  personality?: Personality;
}

export type Personality =
  | "tsundere"
  | "strict"
  | "standard"
  | "gentle"
  | "passionate"
  | "cool"
  | "relaxed"
  | "innocent"
  | "timid"
  | "british";
