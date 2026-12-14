import { useState } from "react";
import { Task, TaskListProps, TaskVerificationResult, sortTasksByPriority } from "../types";
import FormattedTaskDescription from "../component/taskDescription";
import {
  AlertTriangleIcon,
  CheckIcon,
  CircleDotIcon,
  CircleIcon,
  ClipboardListIcon,
  LightbulbIcon,
  LoaderIcon,
  PlayIcon,
  SparklesIcon,
  XIcon,
  ZapIcon,
} from "../component/icons";

interface TaskItemProps {
  task: Task;
  onVerify?: (taskId: string) => Promise<void>;
  onExplainFailure?: (taskId: string) => Promise<void>;
  isVerifying?: boolean;
  isDiagnosing?: boolean;
  explanation?: any;
  verificationResult?: TaskVerificationResult;
}

function TaskListItem({
  task,
  onVerify,
  onExplainFailure,
  isVerifying,
  isDiagnosing,
  explanation,
  verificationResult,
}: TaskItemProps) {
  const [showDetails, setShowDetails] = useState(false);
  const [isExpanded, setIsExpanded] = useState(false);

  // Status badge styling
  const getStatusBadge = (status: string) => {
    switch (status) {
      case "completed":
        return {
          label: "Completed",
          classes: "bg-emerald-950/80 text-emerald-400 border border-emerald-800/80",
          icon: <CheckIcon className="w-3 h-3" />,
        };
      case "verifying":
        return {
          label: "Verifying...",
          classes: "bg-amber-950/80 text-amber-300 border border-amber-800/80 animate-pulse",
          icon: <LoaderIcon className="w-3 h-3 animate-spin" />,
        };
      case "failed":
        return {
          label: "Failed",
          classes: "bg-rose-950/80 text-rose-300 border border-rose-800/80",
          icon: <XIcon className="w-3 h-3" />,
        };
      case "in_progress":
        return {
          label: "In Progress",
          classes: "bg-blue-950/80 text-blue-300 border border-blue-800/80",
          icon: <CircleDotIcon className="w-3 h-3" />,
        };
      case "todo":
      default:
        return {
          label: "Todo",
          classes: "bg-slate-700/80 text-slate-300 border border-slate-600/80",
          icon: <CircleIcon className="w-3 h-3" />,
        };
    }
  };

  const isEvaluating = isVerifying || task.status === "verifying";
  const badge = getStatusBadge(task.status);
  const failureInfo = explanation || (task as any).failureExplanation;
  const rawError = verificationResult?.error || (task as any).error;

  return (
    <li
      className={`relative flex flex-col w-full p-4 rounded-2xl shadow-md transition-all overflow-hidden ${
        isEvaluating
          ? "bg-gradient-to-r from-slate-800 via-amber-950/20 to-slate-800 border border-amber-500/80 shadow-lg shadow-amber-500/15 animate-pulse-glow"
          : "bg-slate-800/90 border border-slate-700 hover:border-slate-500/80"
      }`}
    >
      {/* Animated Top Scanning Beam when Verifying / Evaluating */}
      {isEvaluating && (
        <div className="absolute inset-x-0 top-0 h-[2.5px] bg-gradient-to-r from-transparent via-amber-400 to-transparent animate-scanline z-10" />
      )}

      {/* Top Header Row: Icon + Title on left, Badge & Actions on right */}
      <div className="flex items-center justify-between gap-3 w-full">
        {/* Left: Status Indicator & Title */}
        <div className="flex items-center gap-2.5 flex-1 min-w-0">
          {isEvaluating ? (
            <div className="relative w-5 h-5 flex items-center justify-center shrink-0">
              <span className="absolute w-full h-full rounded-full border-2 border-amber-400 border-t-transparent animate-spin" />
              <span className="w-1.5 h-1.5 rounded-full bg-amber-400 animate-ping" />
            </div>
          ) : (
            <div
              className={`w-5 h-5 rounded-full flex items-center justify-center text-xs font-bold shrink-0 ${
                task.status === "completed"
                  ? "bg-emerald-500/20 text-emerald-400 border border-emerald-500/60"
                  : task.status === "failed"
                  ? "bg-rose-500/20 text-rose-400 border border-rose-500/60"
                  : "bg-slate-700 text-slate-400 border border-slate-600"
              }`}
            >
              {badge.icon}
            </div>
          )}

          <div className="flex items-center gap-2 min-w-0 flex-1">
            <h3
              onClick={() => setIsExpanded(!isExpanded)}
              className={`font-bold text-sm text-white cursor-pointer select-text transition-all hover:text-blue-300 ${
                isExpanded ? "break-words leading-snug" : "truncate"
              }`}
              title={isExpanded ? "Click to collapse" : "Click to expand full title & description"}
            >
              {task.title || "Untitled Task"}
            </h3>
            {isEvaluating && (
              <span className="text-[10px] font-mono text-amber-300 bg-amber-950/80 px-1.5 py-0.2 rounded border border-amber-700/60 animate-pulse shrink-0">
                RUNNING TESTS
              </span>
            )}
          </div>
        </div>

        {/* Right: Badge & Actions */}
        <div className="flex items-center gap-2 shrink-0">
          <span className={`px-2.5 py-1 text-[11px] font-bold rounded-xl ${badge.classes}`}>
            {isEvaluating ? (
              <span className="flex items-center gap-1.5">
                <span className="w-1.5 h-1.5 rounded-full bg-amber-400 animate-ping" />
                <span>Verifying...</span>
              </span>
            ) : (
              badge.label
            )}
          </span>

          {onVerify && task.status !== "completed" && (
            <button
              type="button"
              disabled={isEvaluating}
              onClick={() => onVerify(task.id)}
              className="px-3 py-1 bg-slate-700 hover:bg-slate-600 disabled:bg-slate-800 disabled:text-slate-500 text-slate-200 text-xs font-semibold rounded-xl border border-slate-600 transition-colors flex items-center gap-1.5"
              title="Run Verification Tests"
            >
              {isEvaluating ? (
                <>
                  <span className="w-2.5 h-2.5 border-2 border-amber-400 border-t-transparent rounded-full animate-spin" />
                  <span className="text-amber-300">Checking</span>
                </>
              ) : (
                <>
                  <PlayIcon className="w-3 h-3" />
                  <span>Verify</span>
                </>
              )}
            </button>
          )}

          {failureInfo && (
            <button
              type="button"
              onClick={() => setShowDetails(!showDetails)}
              className="text-xs text-rose-400 hover:text-rose-300 font-semibold px-2 py-1 rounded-xl bg-rose-950/40 border border-rose-900/60"
            >
              {showDetails ? "Hide AI Diagnosis" : "View AI Diagnosis"}
            </button>
          )}

          {verificationResult?.llmFeedback && !failureInfo && (
            <button
              type="button"
              onClick={() => setShowDetails(!showDetails)}
              className="text-xs text-emerald-400 hover:text-emerald-300 font-semibold px-2 py-1 rounded-xl bg-emerald-950/40 border border-emerald-900/60"
            >
              {showDetails ? "Hide AI Review" : "View AI Review"}
            </button>
          )}
        </div>
      </div>

      {/* Formatted Description Container (Full card width beneath header) */}
      {task.description && (
        <div className="w-full mt-2 min-w-0">
          <FormattedTaskDescription
            description={task.description}
            isExpanded={isExpanded}
            onToggleExpand={() => setIsExpanded(!isExpanded)}
            compact={false}
          />
        </div>
      )}

      {/* Raw Error Display (Syntax Error / Compiler Error / Test Failure) */}
      {rawError && (
        <div className="mt-3 p-3.5 bg-slate-900/90 border border-rose-900/60 rounded-xl text-xs flex flex-col gap-2">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-1.5 font-bold text-rose-400">
              <AlertTriangleIcon className="w-3.5 h-3.5" />
              <span>Build / Syntax Error</span>
            </div>
            {onExplainFailure && !failureInfo && (
              <button
                type="button"
                disabled={isDiagnosing}
                onClick={() => onExplainFailure(task.id)}
                className="px-2.5 py-1 bg-amber-500/20 hover:bg-amber-500/30 disabled:opacity-50 text-amber-300 border border-amber-600/50 rounded-lg font-semibold flex items-center gap-1.5 transition-colors text-[11px]"
                title="Only use AI if you need detailed explanation of this error"
              >
                {isDiagnosing ? (
                  <>
                    <span className="w-2.5 h-2.5 border-2 border-amber-400 border-t-transparent rounded-full animate-spin" />
                    <span>Diagnosing...</span>
                  </>
                ) : (
                  <>
                    <SparklesIcon className="w-3.5 h-3.5" />
                    <span>Ask AI to Explain Error</span>
                  </>
                )}
              </button>
            )}
          </div>
          <pre className="p-2.5 bg-black/60 border border-rose-950 rounded-lg text-rose-300 font-mono text-[11px] overflow-x-auto whitespace-pre-wrap max-h-40 no-scrollbar">
            {rawError}
          </pre>
        </div>
      )}

      {/* Expandable LLM Review Feedback Box */}
      {showDetails && verificationResult?.llmFeedback && !failureInfo && (
        <div className="mt-3 p-3.5 bg-slate-900/90 border border-emerald-900/50 rounded-xl text-xs flex flex-col gap-2">
          <div className="flex items-center gap-1.5 font-bold text-emerald-400">
            <SparklesIcon className="w-3.5 h-3.5" />
            <span>AI Code Review Verdict</span>
          </div>
          <p className="text-slate-300 leading-relaxed whitespace-pre-wrap">{verificationResult.llmFeedback}</p>
        </div>
      )}

      {/* Expandable Failure Explanation / AI Diagnostic Box */}
      {showDetails && failureInfo && (
        <div className="mt-3 p-3.5 bg-slate-900/90 border border-rose-900/50 rounded-xl text-xs flex flex-col gap-2">
          <div className="flex items-center gap-1.5 font-bold text-rose-400">
            <AlertTriangleIcon className="w-3.5 h-3.5" />
            <span>AI Failure Explanation: {failureInfo.failedTest || "Command failed"}</span>
          </div>
          {failureInfo.explanation && (
            <p className="text-slate-300 leading-relaxed">{failureInfo.explanation}</p>
          )}

          {failureInfo.suspectedFiles && failureInfo.suspectedFiles.length > 0 && (
            <div className="flex items-center gap-1.5 flex-wrap mt-1">
              <span className="font-semibold text-slate-400">Suspected files:</span>
              {failureInfo.suspectedFiles.map((file: string, idx: number) => (
                <span
                  key={idx}
                  className="px-2 py-0.5 bg-slate-800 text-amber-300 border border-slate-700 rounded-lg font-mono text-[11px]"
                >
                  {file}
                </span>
              ))}
            </div>
          )}

          {failureInfo.nextSteps && failureInfo.nextSteps.length > 0 && (
            <div className="mt-1">
              <span className="font-semibold text-slate-400">Suggested next steps:</span>
              <ul className="list-disc list-inside mt-1 space-y-0.5 text-slate-300">
                {failureInfo.nextSteps.map((step: string, idx: number) => (
                  <li key={idx}>{step}</li>
                ))}
              </ul>
            </div>
          )}
        </div>
      )}
    </li>
  );
}

export default function Overview({
  tasks = [],
  activeProject,
  onVerifyTask,
  onExplainFailure,
  verifyingTaskIds = [],
  diagnosingTaskIds = [],
  verificationResults = {},
  onOpenNewTaskModal,
}: TaskListProps) {
  const [filter, setFilter] = useState<"all" | "in_progress" | "completed" | "failed">("all");

  // Dynamic statistics
  const openCount = tasks.filter((t) => t.status !== "completed").length;
  const inProgressCount = tasks.filter(
    (t) => t.status === "in_progress" || t.status === "verifying"
  ).length;
  const completedCount = tasks.filter((t) => t.status === "completed").length;
  const failedCount = tasks.filter((t) => t.status === "failed").length;

  // Filtered and priority-sorted tasks
  const rawFiltered = tasks.filter((t) => {
    if (filter === "in_progress") {
      return t.status === "in_progress" || t.status === "verifying";
    }
    if (filter === "completed") {
      return t.status === "completed";
    }
    if (filter === "failed") {
      return t.status === "failed";
    }
    return true;
  });

  const filteredTasks = sortTasksByPriority(rawFiltered);

  return (
    <div className="flex flex-col items-center w-full min-h-full p-4 sm:p-6 text-left">
      <div className="w-full max-w-6xl">
        {/* Top Metric Cards */}
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-4 w-full">
          {/* Card 1: Open tasks */}
          <div className="flex flex-col justify-between p-5 border border-slate-700/80 bg-slate-800/90 rounded-2xl shadow-lg backdrop-blur-sm">
            <p className="font-semibold text-slate-400 text-xs sm:text-sm uppercase tracking-wide">
              Open tasks
            </p>
            <h1 className="font-extrabold text-3xl sm:text-4xl text-white my-1">
              {String(openCount).padStart(2, "0")}
            </h1>
            <p className="text-xs text-slate-400">
              {activeProject ? `in ${activeProject.Name}` : "Across active project"}
            </p>
          </div>

          {/* Card 2: In Progress */}
          <div className="flex flex-col justify-between p-5 border border-slate-700/80 bg-slate-800/90 rounded-2xl shadow-lg backdrop-blur-sm">
            <p className="font-semibold text-slate-400 text-xs sm:text-sm uppercase tracking-wide">
              In progress / verifying
            </p>
            <h1 className="font-extrabold text-3xl sm:text-4xl text-blue-400 my-1">
              {String(inProgressCount).padStart(2, "0")}
            </h1>
            <p className="text-xs text-slate-400">
              <span className="text-amber-400 font-medium">Auto-verifying</span> on file save
            </p>
          </div>

          {/* Card 3: Completed */}
          <div className="flex flex-col justify-between p-5 border border-slate-700/80 bg-slate-800/90 rounded-2xl shadow-lg backdrop-blur-sm">
            <p className="font-semibold text-slate-400 text-xs sm:text-sm uppercase tracking-wide">
              Completed tasks
            </p>
            <h1 className="font-extrabold text-3xl sm:text-4xl text-emerald-400 my-1">
              {String(completedCount).padStart(2, "0")}
            </h1>
            <p className="text-xs text-slate-400">
              Verified by test runner criteria
            </p>
          </div>
        </div>

        {/* Bento Grid: Task Feed & Project Info */}
        <div className="grid grid-cols-1 lg:grid-cols-3 mt-6 gap-4 sm:gap-6 w-full">
          {/* Main Tasks List (2 Columns) */}
          <div className="flex flex-col rounded-2xl bg-slate-800/90 border border-slate-700/80 shadow-xl col-span-2 overflow-hidden min-h-[460px]">
            {/* Header & Filter Tabs */}
            <div className="flex flex-wrap justify-between items-center px-6 pt-5 pb-3 gap-3 border-b border-slate-700/60">
              <div>
                <h2 className="font-bold text-xl text-white">Project Tasks</h2>
                <p className="text-xs text-slate-400">
                  {filteredTasks.length} task{filteredTasks.length === 1 ? "" : "s"} shown
                </p>
              </div>

              {/* Filter Tabs */}
              <div className="flex items-center p-1 gap-1 bg-slate-900/90 border border-slate-700/80 rounded-xl text-xs font-semibold">
                <button
                  type="button"
                  onClick={() => setFilter("all")}
                  className={`px-3 py-1 rounded-lg transition-colors ${
                    filter === "all" ? "bg-slate-700 text-white" : "text-slate-400 hover:text-white"
                  }`}
                >
                  All ({tasks.length})
                </button>
                <button
                  type="button"
                  onClick={() => setFilter("in_progress")}
                  className={`px-3 py-1 rounded-lg transition-colors ${
                    filter === "in_progress"
                      ? "bg-slate-700 text-blue-300"
                      : "text-slate-400 hover:text-white"
                  }`}
                >
                  In Progress ({inProgressCount})
                </button>
                <button
                  type="button"
                  onClick={() => setFilter("completed")}
                  className={`px-3 py-1 rounded-lg transition-colors ${
                    filter === "completed"
                      ? "bg-slate-700 text-emerald-300"
                      : "text-slate-400 hover:text-white"
                  }`}
                >
                  Done ({completedCount})
                </button>
                {failedCount > 0 && (
                  <button
                    type="button"
                    onClick={() => setFilter("failed")}
                    className={`px-3 py-1 rounded-lg transition-colors ${
                      filter === "failed"
                        ? "bg-rose-950 text-rose-300"
                        : "text-rose-400/80 hover:text-rose-300"
                    }`}
                  >
                    Failed ({failedCount})
                  </button>
                )}
              </div>
            </div>

            {/* Tasks Scrollable List */}
            <ul className="flex flex-col w-full flex-1 overflow-y-auto no-scrollbar gap-2.5 p-5">
              {filteredTasks.length === 0 ? (
                <div className="flex flex-col items-center justify-center flex-1 py-16 text-center text-slate-400">
                  <ClipboardListIcon className="w-8 h-8 text-slate-500 mb-2.5" />
                  <p className="font-semibold text-sm text-slate-300">
                    {tasks.length === 0 ? "No tasks created yet" : "No tasks match this filter"}
                  </p>
                  <p className="text-xs text-slate-500 mt-1 mb-4">
                    {tasks.length === 0
                      ? "Add your first development task to verify it against codebase changes."
                      : "Try selecting a different filter above."}
                  </p>
                  {tasks.length === 0 && onOpenNewTaskModal && (
                    <button
                      type="button"
                      onClick={onOpenNewTaskModal}
                      className="px-4 py-2 bg-white text-black hover:bg-slate-200 text-xs font-bold rounded-xl transition-colors shadow-sm"
                    >
                      + Create First Task
                    </button>
                  )}
                </div>
              ) : (
                filteredTasks.map((t) => (
                  <TaskListItem
                    key={t.id}
                    task={t}
                    onVerify={onVerifyTask}
                    onExplainFailure={onExplainFailure}
                    isVerifying={verifyingTaskIds.includes(t.id)}
                    isDiagnosing={diagnosingTaskIds?.includes(t.id)}
                    explanation={verificationResults[t.id]?.failureExplanation}
                    verificationResult={verificationResults[t.id]}
                  />
                ))
              )}
            </ul>
          </div>

          {/* Right Column: Project & Watcher Monitor Card */}
          <div className="flex flex-col gap-4 col-span-1">
            {/* Project Status Card */}
            <div className="flex flex-col p-5 bg-slate-800/90 border border-slate-700/80 rounded-2xl shadow-xl">
              <div className="flex items-center gap-2 mb-3">
                <ZapIcon className="w-4 h-4 text-amber-400" />
                <h3 className="font-bold text-sm text-white">Active Project</h3>
              </div>

              {activeProject ? (
                <div className="flex flex-col gap-2.5 text-xs">
                  <div>
                    <span className="text-slate-400 block text-[11px]">Name:</span>
                    <span className="font-bold text-white text-sm">{activeProject.Name}</span>
                  </div>
                  <div>
                    <span className="text-slate-400 block text-[11px]">Root Directory:</span>
                    <span
                      className="font-mono text-slate-300 truncate block mt-0.5 bg-slate-900/60 p-1.5 rounded-lg border border-slate-700/60"
                      title={activeProject.RootPath}
                    >
                      {activeProject.RootPath}
                    </span>
                  </div>
                  <div className="pt-2 border-t border-slate-700/60 flex items-center justify-between">
                    <span className="text-slate-400">FS Watcher:</span>
                    <span className="flex items-center gap-1.5 text-emerald-400 font-semibold">
                      <span className="w-2 h-2 rounded-full bg-emerald-400 animate-pulse" />
                      Monitoring
                    </span>
                  </div>
                </div>
              ) : (
                <div className="py-4 text-center text-xs text-slate-400">
                  <p>No project currently active.</p>
                  <p className="text-[11px] text-slate-500 mt-1">
                    Open a project from the sidebar to start monitoring tasks.
                  </p>
                </div>
              )}
            </div>

            {/* Quick Actions Card */}
            <div className="flex flex-col p-5 bg-slate-800/90 border border-slate-700/80 rounded-2xl shadow-xl text-xs gap-3">
              <h3 className="font-bold text-sm text-white flex items-center gap-2">
                <LightbulbIcon className="w-4 h-4 text-amber-400" />
                <span>Verification Workflow</span>
              </h3>
              <p className="text-slate-300 text-[11px] leading-relaxed">
                1. Edit relevant code files in your editor.
                <br />
                2. Devboard's watcher detects changes and updates the index.
                <br />
                3. Tests run automatically to verify your tasks!
              </p>
              {onOpenNewTaskModal && (
                <button
                  type="button"
                  onClick={onOpenNewTaskModal}
                  className="w-full mt-1 py-2 bg-slate-700 hover:bg-slate-600 text-white font-semibold rounded-xl border border-slate-600 transition-colors text-center"
                >
                  + Add New Task
                </button>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
