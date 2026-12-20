export type Skill = {
  id: number;
  name: string;
};

export type User = {
  id: number;
  name: string;
  email: string;
  role: "student" | "project_author" | "curator" | "admin";
  avatar_url: string;
  bio: string;
  university: string;
  course: number;
  city: string;
  github_url: string;
  portfolio_url: string;
  certificates: string[];
  hours_per_week: number;
  rating: number;
  reliability: number;
  skills: Skill[];
  skill_details: UserSkill[];
  created_at: string;
  updated_at: string;
};

export type UserSkill = { id: number; user_id: number; skill_id: number; skill: Skill; level: number; verified: boolean; source: string };

export type ProjectStatus = "open" | "in_progress" | "completed" | "archived";
export type ApplicationStatus = "pending" | "accepted" | "rejected";

export type ProjectMember = {
  id: number;
  project_id: number;
  user_id: number;
  role: "creator" | "member";
  user: User;
  created_at: string;
};

export type Project = {
  id: number;
  owner_id: number;
  owner: User;
  title: string;
  description: string;
  format: string;
  deadline: string;
  status: ProjectStatus;
  capacity: number;
  free_slots: number;
  is_suitable: boolean;
  stack: Skill[];
  members: ProjectMember[];
  roles?: ProjectRole[];
  created_at: string;
  updated_at: string;
};

export type Application = {
  id: number;
  project_id: number;
  user_id: number;
  status: ApplicationStatus;
  message: string;
  project: Project;
  user: User;
  created_at: string;
  updated_at: string;
};

export type Message = {
  id: number;
  project_id: number;
  user_id: number;
  content: string;
  user: User;
  created_at: string;
};

export type Notification = {
  id: number;
  user_id: number;
  type: string;
  title: string;
  body: string;
  link: string;
  read: boolean;
  created_at: string;
};

export type ActivityItem = {
  type: string;
  title: string;
  created_at: string;
};

export type Dashboard = {
  stats: {
    projects: number;
    pending_applications: number;
    accepted_applications: number;
    rejected_applications: number;
    notifications: number;
  };
  my_projects: Project[];
  joined_projects: Project[];
  my_applications: Application[];
  recommended_projects: Project[];
  notifications: Notification[];
  recent_activity: ActivityItem[];
};

export type Paginated<T> = {
  items: T[];
  total: number;
};

export type AuthResponse = {
  access_token: string;
  refresh_token: string;
  user: User;
};

export type ProjectPayload = {
  title: string;
  description: string;
  format: string;
  deadline: string;
  status: ProjectStatus;
  capacity: number;
  stack: string[];
};

export type RequiredSkill = { id?: number; skill_id?: number; skill: Skill; min_level: number; weight: number };
export type ProjectRole = { id: number; project_id: number; name: string; hours_per_week: number; required_skills: RequiredSkill[] };
export type RoleInput = { name: string; hours_per_week: number; required_skills: Array<{ name: string; min_level: number; weight: number }> };
export type CandidateScore = {
  candidate: { id: number; name: string; hours_per_week: number; active_projects: number };
  score: number;
  skills_score: number;
  time_score: number;
  reliability_score: number;
  matched_skills: string[];
  missing_skills: string[];
  reasons: string[];
  eligible: boolean;
};
export type BuilderRole = { id: number; name: string; hours_per_week: number; requirements: Array<{ name: string; min_level: number; weight: number }>; candidates: CandidateScore[] };
export type TeamOption = { number: number; members: Record<string, CandidateScore>; score: number; open_roles: string[]; reasons: string[] };
export type TeamBuilderResult = { project_id: number; roles: BuilderRole[]; variants: TeamOption[] };
export type InvitationStatus = "pending" | "accepted" | "rejected" | "cancelled";
export type Invitation = { id: number; project_id: number; invitee_id: number; inviter_id: number; project_role_id: number; status: InvitationStatus; project: Project; invitee: User; project_role: ProjectRole; created_at: string };
export type NotificationLog = { id: number; type: string; text: string; channel: string; status: "pending" | "sent" | "failed"; attempts: number; error?: string; created_at: string; delivered_at?: string };
