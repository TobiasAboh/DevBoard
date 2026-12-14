import { storage, project, verifier, llm, updater } from "../wailsjs/go/models";

export type Task = storage.Task;
export type Project = project.Project;
export type FailureExplanation = llm.FailureExplanationResponse;
export type UpdateInfo = updater.UpdateInfo;

export interface UpdateProgress {
  stage: string;
  percent: number;
  downloaded: number;
  total: number;
  message: string;
  error?: string;
}

export interface GeneratedTaskItem {
  title: string;
  description: string;
  targetFiles?: string[];
  verificationCommand?: string;
  selected?: boolean;
}

export interface DailyTasksResponse {
  summary: string;
  tasks: GeneratedTaskItem[];
}

export interface TaskVerificationResult {
  taskId: string;
  completed: boolean;
  ruleResults?: any[];
  llmFeedback?: string;
  missingItems?: string[];
  error?: string;
  failureExplanation?: FailureExplanation;
}

export interface TaskListProps {
  tasks: Task[];
  activeProject?: Project | null;
  onVerifyTask?: (taskId: string) => Promise<void>;
  onExplainFailure?: (taskId: string) => Promise<void>;
  verifyingTaskIds?: string[];
  diagnosingTaskIds?: string[];
  verificationResults?: Record<string, TaskVerificationResult>;
  onOpenNewTaskModal?: () => void;
}

export interface SidebarProps {
  isOpen?: boolean;
  onToggle?: () => void;
  projects?: Project[];
  activeProject?: Project | null;
  currentPage?: "overview" | "tasks";
  onNavigate?: (page: "overview" | "tasks") => void;
  onSelectProject?: (proj: Project) => void;
  onOpenProjectModal?: () => void;
  onOpenSettings?: () => void;
}

export function getTaskPriorityTier(title: string, description: string): number {
  const text = (title + " " + (description || "")).toLowerCase();
  const isTest =
    text.includes("test") ||
    text.includes("tests") ||
    text.includes("e2e") ||
    text.includes("benchmark") ||
    text.includes("clean") ||
    text.includes("cleanup") ||
    text.includes("lint");
  if (isTest) return 2;

  const isFoundation =
    text.includes("setup") ||
    text.includes("init") ||
    text.includes("scaffold") ||
    text.includes("define") ||
    text.includes("struct") ||
    text.includes("constructor") ||
    text.includes("model") ||
    text.includes("models") ||
    text.includes("schema") ||
    text.includes("migration") ||
    text.includes("type") ||
    text.includes("types") ||
    text.includes("interface") ||
    text.includes("config") ||
    text.includes("prerequisite");
  if (isFoundation) return 0;

  return 1;
}

export function sortTasksByPriority(taskList: Task[]): Task[] {
  return [...taskList].sort((a, b) => {
    const aCompleted = a.status === "completed";
    const bCompleted = b.status === "completed";
    if (aCompleted !== bCompleted) return aCompleted ? 1 : -1;

    const tierA = getTaskPriorityTier(a.title || "", a.description || "");
    const tierB = getTaskPriorityTier(b.title || "", b.description || "");
    if (tierA !== tierB) return tierA - tierB;

    const timeA = a.createdAt ? new Date(a.createdAt).getTime() : 0;
    const timeB = b.createdAt ? new Date(b.createdAt).getTime() : 0;
    return timeA - timeB;
  });
}
