import { useState, useMemo } from "react";
import { Task, Project, TaskVerificationResult, sortTasksByPriority } from "../types";
import FormattedTaskDescription from "../component/taskDescription";
import {
  AlertTriangleIcon,
  CheckIcon,
  ClipboardListIcon,
  FolderOpenIcon,
  PlayIcon,
  PlusIcon,
  SearchIcon,
  SparklesIcon,
  XIcon,
} from "../component/icons";

interface TasksKanbanProps {
  projects: Project[];
  allTasks: Task[];
  activeProject?: Project | null;
  onSelectProject?: (proj: Project) => void;
  onVerifyTask?: (taskId: string) => Promise<void>;
  onExplainFailure?: (taskId: string) => Promise<void>;
  verifyingTaskIds?: string[];
  diagnosingTaskIds?: string[];
  verificationResults?: Record<string, TaskVerificationResult>;
  onOpenNewTaskModal?: () => void;
  onOpenProjectModal?: () => void;
}

interface KanbanCardProps {
  task: Task;
  onVerify?: (taskId: string) => Promise<void>;
  onExplainFailure?: (taskId: string) => Promise<void>;
  isVerifying?: boolean;
  isDiagnosing?: boolean;
  verificationResult?: TaskVerificationResult;
}

function formatTaskDate(dateVal: any): string {
  if (!dateVal) return "";
  try {
    const d = new Date(dateVal);
    if (isNaN(d.getTime())) return "";
    return d.toLocaleDateString("en-US", {
      month: "short",
      day: "numeric",
    });
  } catch {
    return "";
  }
}

function KanbanTaskCard({
  task,
  onVerify,
  onExplainFailure,
  isVerifying,
  isDiagnosing,
  verificationResult,
}: KanbanCardProps) {
  const [showDetails, setShowDetails] = useState(false);
  const [isExpanded, setIsExpanded] = useState(false);

  const getStatusBadge = (status: string) => {
    switch (status) {
      case "completed":
        return {
          label: "Completed",
          classes: "bg-emerald-950/80 text-emerald-400 border border-emerald-800/80",
        };
      case "verifying":
        return {
          label: "Verifying...",
          classes: "bg-amber-950/80 text-amber-300 border border-amber-800/80 animate-pulse",
        };
      case "failed":
        return {
          label: "Failed",
          classes: "bg-rose-950/80 text-rose-300 border border-rose-800/80",
        };
      case "in_progress":
        return {
          label: "In Progress",
          classes: "bg-blue-950/80 text-blue-300 border border-blue-800/80",
        };
      case "todo":
      default:
        return {
          label: "Todo",
          classes: "bg-slate-700/80 text-slate-300 border border-slate-600/80",
        };
    }
  };

  const isEvaluating = isVerifying || task.status === "verifying";
  const badge = getStatusBadge(task.status);
  const failureInfo = verificationResult?.failureExplanation || (task as any).failureExplanation;
  const rawError = verificationResult?.error || (task as any).error;

  return (
    <div
      className={`relative flex flex-col shrink-0 w-full max-w-full min-w-0 min-h-fit p-3.5 rounded-xl shadow-md transition-all border box-border ${
        isEvaluating
          ? "bg-slate-900 border-amber-500/80 shadow-amber-500/10 shadow-lg animate-pulse-glow"
          : "bg-slate-900/90 border-slate-700 hover:border-slate-500"
      }`}
    >
      {/* Animated Top Scanning Beam when Verifying */}
      {isEvaluating && (
        <div className="absolute inset-x-0 top-0 h-[2.5px] bg-gradient-to-r from-transparent via-amber-400 to-transparent animate-scanline z-10" />
      )}

      {/* Header: Title and Status Badge */}
      <div className="flex items-start justify-between gap-2 min-w-0">
        <h4
          onClick={() => setIsExpanded(!isExpanded)}
          className={`font-bold text-xs text-white leading-snug flex-1 min-w-0 cursor-pointer select-text hover:text-blue-300 transition-all ${
            isExpanded ? "break-words" : "line-clamp-2"
          }`}
          title={isExpanded ? "Click to collapse" : "Click to expand full title & description"}
        >
          {task.title || "Untitled Task"}
        </h4>
        <span className={`px-2 py-0.5 text-[10px] font-bold rounded-lg shrink-0 ${badge.classes}`}>
          {isEvaluating ? "Verifying..." : badge.label}
        </span>
      </div>

      {/* Formatted Description Container */}
      {task.description && (
        <FormattedTaskDescription
          description={task.description}
          isExpanded={isExpanded}
          onToggleExpand={() => setIsExpanded(!isExpanded)}
          compact={true}
        />
      )}

      {/* Raw Error Display if Build/Syntax check failed */}
      {rawError && (
        <div className="mt-2.5 p-2.5 bg-black/50 border border-rose-900/60 rounded-lg text-[11px] flex flex-col gap-1.5">
          <div className="flex items-center justify-between">
            <span className="font-bold text-rose-400 flex items-center gap-1">
              <AlertTriangleIcon className="w-3.5 h-3.5" />
              <span>Build / Test Error</span>
            </span>
            {onExplainFailure && !failureInfo && (
              <button
                type="button"
                disabled={isDiagnosing}
                onClick={() => onExplainFailure(task.id)}
                className="px-2 py-0.5 bg-amber-500/20 hover:bg-amber-500/30 disabled:opacity-50 text-amber-300 border border-amber-600/50 rounded text-[10px] font-semibold flex items-center gap-1 transition-colors"
                title="Ask AI to diagnose this error"
              >
                {isDiagnosing ? (
                  "Diagnosing..."
                ) : (
                  <>
                    <SparklesIcon className="w-3 h-3" />
                    <span>Ask AI</span>
                  </>
                )}
              </button>
            )}
          </div>
          <pre className="p-1.5 bg-black/60 rounded text-rose-300 font-mono text-[10px] overflow-x-auto whitespace-pre-wrap max-h-28 no-scrollbar">
            {rawError}
          </pre>
        </div>
      )}

      {/* AI Code Review Verdict (if task completed with feedback) */}
      {verificationResult?.llmFeedback && !failureInfo && (
        <div className="mt-2.5">
          <button
            type="button"
            onClick={() => setShowDetails(!showDetails)}
            className="text-[11px] text-emerald-400 hover:text-emerald-300 font-semibold flex items-center gap-1"
          >
            <SparklesIcon className="w-3.5 h-3.5" />
            <span>{showDetails ? "Hide AI Review" : "View AI Review"}</span>
          </button>
          {showDetails && (
            <div className="mt-1.5 p-2 bg-emerald-950/40 border border-emerald-900/60 rounded-lg text-[11px] text-slate-300 leading-relaxed whitespace-pre-wrap">
              {verificationResult.llmFeedback}
            </div>
          )}
        </div>
      )}

      {/* AI Diagnosis Details (if requested) */}
      {failureInfo && (
        <div className="mt-2.5">
          <button
            type="button"
            onClick={() => setShowDetails(!showDetails)}
            className="text-[11px] text-rose-400 hover:text-rose-300 font-semibold flex items-center gap-1"
          >
            <SearchIcon className="w-3.5 h-3.5" />
            <span>{showDetails ? "Hide AI Diagnosis" : "View AI Diagnosis"}</span>
          </button>
          {showDetails && (
            <div className="mt-1.5 p-2.5 bg-slate-950 border border-rose-900/60 rounded-lg text-[11px] text-slate-300 flex flex-col gap-1.5">
              <span className="font-bold text-rose-400">Diagnosis:</span>
              <p className="leading-relaxed">{failureInfo.explanation}</p>
              {failureInfo.nextSteps && failureInfo.nextSteps.length > 0 && (
                <div className="mt-1">
                  <span className="font-semibold text-slate-400">Suggested steps:</span>
                  <ul className="list-disc list-inside mt-0.5 space-y-0.5 text-slate-300">
                    {failureInfo.nextSteps.map((step: string, idx: number) => (
                      <li key={idx}>{step}</li>
                    ))}
                  </ul>
                </div>
              )}
            </div>
          )}
        </div>
      )}

      {/* Footer: Actions & Metadata */}
      <div className="flex items-center justify-between flex-wrap gap-2 pt-2.5 mt-auto border-t border-slate-800 text-xs w-full min-w-0 shrink-0">
        <div className="flex items-center gap-1.5 min-w-0 shrink-0">
          {onVerify && task.status !== "completed" ? (
            <button
              type="button"
              disabled={isEvaluating}
              onClick={() => onVerify(task.id)}
              className="px-2.5 py-1 bg-slate-800 hover:bg-slate-700 disabled:opacity-50 text-slate-200 text-[11px] font-semibold rounded-lg border border-slate-700 transition-colors flex items-center gap-1 shrink-0"
            >
              {isEvaluating ? (
                <>
                  <span className="w-2.5 h-2.5 border-2 border-amber-400 border-t-transparent rounded-full animate-spin" />
                  <span className="text-amber-300">Checking</span>
                </>
              ) : (
                <>
                  <PlayIcon className="w-2.5 h-2.5" />
                  <span>Verify</span>
                </>
              )}
            </button>
          ) : (
            <span className="text-[10px] text-emerald-400 font-semibold flex items-center gap-1 shrink-0 bg-emerald-950/60 px-2 py-0.5 rounded border border-emerald-800/60">
              <CheckIcon className="w-3 h-3" />
              <span>Verified</span>
            </span>
          )}
        </div>

        {task.createdAt && (
          <span
            className="text-[10px] text-slate-400 font-mono truncate text-right shrink-0"
            title={new Date(task.createdAt).toLocaleString()}
          >
            {formatTaskDate(task.createdAt)}
          </span>
        )}
      </div>
    </div>
  );
}

export default function TasksKanban({
  projects = [],
  allTasks = [],
  activeProject,
  onSelectProject,
  onVerifyTask,
  onExplainFailure,
  verifyingTaskIds = [],
  diagnosingTaskIds = [],
  verificationResults = {},
  onOpenNewTaskModal,
  onOpenProjectModal,
}: TasksKanbanProps) {
  const [searchQuery, setSearchQuery] = useState("");
  const [filterStatus, setFilterStatus] = useState<"all" | "in_progress" | "completed" | "failed">("all");

  // Filter tasks based on search and status
  const filteredTasks = useMemo(() => {
    return allTasks.filter((t) => {
      const matchesSearch =
        searchQuery === "" ||
        t.title.toLowerCase().includes(searchQuery.toLowerCase()) ||
        t.description.toLowerCase().includes(searchQuery.toLowerCase());

      const matchesStatus =
        filterStatus === "all" ||
        (filterStatus === "in_progress" && (t.status === "in_progress" || t.status === "verifying")) ||
        t.status === filterStatus;

      return matchesSearch && matchesStatus;
    });
  }, [allTasks, searchQuery, filterStatus]);

  // Group tasks by project ID
  const tasksByProject = useMemo(() => {
    const map: Record<string, Task[]> = {};
    for (const p of projects) {
      map[p.ID] = [];
    }
    for (const t of filteredTasks) {
      if (map[t.projectId]) {
        map[t.projectId].push(t);
      } else {
        // In case project was not in projects list yet
        map[t.projectId] = [t];
      }
    }
    // Sort tasks in each project column by priority (foundational first, tests last, completed at bottom)
    for (const pid in map) {
      map[pid] = sortTasksByPriority(map[pid]);
    }
    return map;
  }, [projects, filteredTasks]);

  return (
    <div className="flex flex-col w-full h-full p-4 sm:p-6 overflow-hidden text-left">
      {/* Top Header & Toolbar */}
      <div className="flex flex-wrap justify-between items-center gap-3 pb-4 border-b border-slate-800 shrink-0">
        <div>
          <div className="flex items-center gap-2">
            <ClipboardListIcon className="w-5 h-5 text-emerald-400" />
            <h2 className="font-extrabold text-xl text-white">Tasks Kanban Board</h2>
          </div>
          <p className="text-xs text-slate-400 mt-0.5">
            Tasks for each project organized in vertical columns
          </p>
        </div>

        {/* Toolbar Controls */}
        <div className="flex items-center gap-3 flex-wrap">
          {/* Search Box */}
          <div className="flex items-center bg-slate-800 border border-slate-700 rounded-xl px-2.5 py-1.5 focus-within:border-slate-500 transition-colors">
            <SearchIcon className="w-3.5 h-3.5 text-slate-400 mr-2" />
            <input
              type="text"
              placeholder="Filter tasks..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="bg-transparent text-xs text-white placeholder-slate-500 outline-none w-36 sm:w-48"
            />
            {searchQuery && (
              <button
                type="button"
                onClick={() => setSearchQuery("")}
                className="text-slate-400 hover:text-white ml-1"
                title="Clear search"
              >
                <XIcon className="w-3.5 h-3.5" />
              </button>
            )}
          </div>

          {/* Status Filter Chips */}
          <div className="flex items-center p-1 gap-1 bg-slate-800 border border-slate-700 rounded-xl text-xs font-semibold">
            <button
              type="button"
              onClick={() => setFilterStatus("all")}
              className={`px-2.5 py-1 rounded-lg transition-colors ${
                filterStatus === "all" ? "bg-slate-700 text-white" : "text-slate-400 hover:text-white"
              }`}
            >
              All
            </button>
            <button
              type="button"
              onClick={() => setFilterStatus("in_progress")}
              className={`px-2.5 py-1 rounded-lg transition-colors ${
                filterStatus === "in_progress" ? "bg-blue-600 text-white" : "text-slate-400 hover:text-white"
              }`}
            >
              In Progress
            </button>
            <button
              type="button"
              onClick={() => setFilterStatus("completed")}
              className={`px-2.5 py-1 rounded-lg transition-colors ${
                filterStatus === "completed" ? "bg-emerald-600 text-white" : "text-slate-400 hover:text-white"
              }`}
            >
              Completed
            </button>
            <button
              type="button"
              onClick={() => setFilterStatus("failed")}
              className={`px-2.5 py-1 rounded-lg transition-colors ${
                filterStatus === "failed" ? "bg-rose-600 text-white" : "text-slate-400 hover:text-white"
              }`}
            >
              Failed
            </button>
          </div>
        </div>
      </div>

      {/* Main Kanban Columns Container */}
      <div className="flex-1 min-h-0 overflow-x-auto overflow-y-hidden pt-4 pb-2 no-scrollbar">
        {projects.length === 0 ? (
          <div className="flex flex-col items-center justify-center h-full text-center p-8 bg-slate-800/40 border border-dashed border-slate-700 rounded-2xl">
            <FolderOpenIcon className="w-10 h-10 text-slate-500 mb-3" />
            <h3 className="font-bold text-base text-white">No Projects Opened Yet</h3>
            <p className="text-xs text-slate-400 mt-1 max-w-sm mb-4">
              Open a project folder to start managing and auto-verifying tasks on the Kanban board.
            </p>
            {onOpenProjectModal && (
              <button
                type="button"
                onClick={onOpenProjectModal}
                className="px-4 py-2 bg-emerald-500 hover:bg-emerald-600 text-slate-950 font-bold text-xs rounded-xl transition-colors shadow-lg shadow-emerald-500/20"
              >
                + Open Project Folder
              </button>
            )}
          </div>
        ) : (
          <div className="flex flex-row gap-5 h-full min-h-0 items-stretch">
            {projects.map((proj) => {
              const projTasks = tasksByProject[proj.ID] || [];
              const isActive = activeProject?.ID === proj.ID;

              return (
                <div
                  key={proj.ID}
                  className={`flex flex-col w-80 min-w-[320px] max-w-[380px] h-full max-h-full rounded-2xl border transition-all shadow-xl overflow-hidden shrink-0 ${
                    isActive
                      ? "bg-slate-800/95 border-emerald-500/80 ring-1 ring-emerald-500/20"
                      : "bg-slate-800/80 border-slate-700/80"
                  }`}
                >
                  {/* Column Header */}
                  <div className="flex items-center justify-between p-3.5 border-b border-slate-700/80 bg-slate-850">
                    <div
                      className="flex flex-col overflow-hidden cursor-pointer flex-1 mr-2"
                      onClick={() => onSelectProject?.(proj)}
                      title={`Click to set ${proj.Name} as active project`}
                    >
                      <div className="flex items-center gap-2">
                        {isActive ? (
                          <span className="w-2.5 h-2.5 rounded-full bg-emerald-400 shadow-sm shadow-emerald-400/80 shrink-0" />
                        ) : (
                          <span className="w-2.5 h-2.5 rounded-full bg-slate-600 shrink-0" />
                        )}
                        <h3 className="font-extrabold text-sm text-white truncate">
                          {proj.Name || "Untitled Project"}
                        </h3>
                      </div>
                      <span className="text-[10px] text-slate-400 font-mono truncate mt-0.5" title={proj.RootPath}>
                        {proj.RootPath}
                      </span>
                    </div>

                    <div className="flex items-center gap-1.5 shrink-0">
                      <span className="px-2 py-0.5 rounded-lg bg-slate-900 border border-slate-700 text-slate-300 font-mono text-[11px] font-bold">
                        {projTasks.length}
                      </span>
                      {onOpenNewTaskModal && (
                        <button
                          type="button"
                          onClick={() => {
                            if (onSelectProject) onSelectProject(proj);
                            onOpenNewTaskModal();
                          }}
                          className="w-6 h-6 flex items-center justify-center rounded-lg bg-slate-700 hover:bg-slate-600 text-slate-200 transition-colors"
                          title={`Add task to ${proj.Name}`}
                        >
                          <PlusIcon className="w-3.5 h-3.5" />
                        </button>
                      )}
                    </div>
                  </div>

                  {/* Column Task Cards Feed (Scrollable vertically) */}
                  <div className="flex flex-col gap-3 p-3 pb-6 overflow-y-auto overflow-x-hidden flex-1 min-h-0 no-scrollbar">
                    {projTasks.length === 0 ? (
                      <div className="flex flex-col items-center justify-center py-10 px-3 text-center bg-slate-900/40 border border-dashed border-slate-700/60 rounded-xl my-auto">
                        <ClipboardListIcon className="w-7 h-7 text-slate-500 mb-2" />
                        <p className="text-xs text-slate-400 font-semibold">No tasks in this project</p>
                        <p className="text-[10px] text-slate-500 mt-0.5 mb-3">
                          Add a task to start tracking code verification.
                        </p>
                        {onOpenNewTaskModal && (
                          <button
                            type="button"
                            onClick={() => {
                              if (onSelectProject) onSelectProject(proj);
                              onOpenNewTaskModal();
                            }}
                            className="px-3 py-1 bg-white text-black hover:bg-slate-200 rounded-lg text-xs font-bold transition-colors"
                          >
                            + Add Task
                          </button>
                        )}
                      </div>
                    ) : (
                      projTasks.map((t) => (
                        <KanbanTaskCard
                          key={t.id}
                          task={t}
                          onVerify={onVerifyTask}
                          onExplainFailure={onExplainFailure}
                          isVerifying={verifyingTaskIds.includes(t.id)}
                          isDiagnosing={diagnosingTaskIds.includes(t.id)}
                          verificationResult={verificationResults[t.id]}
                        />
                      ))
                    )}
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
}
