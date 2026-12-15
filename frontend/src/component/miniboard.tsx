import { useState, useEffect, useRef, useCallback } from "react";
import { Task, Project, TaskVerificationResult, UpdateInfo, sortTasksByPriority } from "../types";
import { WindowMinimise, Quit } from "../../wailsjs/runtime/runtime";
import FormattedTaskDescription from "./taskDescription";
import {
  AlertTriangleIcon,
  ArrowUpCircleIcon,
  CheckCircleIcon,
  CheckIcon,
  ClipboardCheckIcon,
  FolderOpenIcon,
  HourglassIcon,
  LightbulbIcon,
  LoaderIcon,
  MaximizeIcon,
  MinusIcon,
  PartyPopperIcon,
  PlayIcon,
  PlusIcon,
  SettingsIcon,
  SparklesIcon,
  TargetIcon,
  XIcon,
} from "./icons";

interface MiniboardProps {
  activeProject: Project | null;
  tasks: Task[];
  onVerifyTask?: (taskId: string) => Promise<void>;
  onExplainFailure?: (taskId: string) => Promise<void>;
  verifyingTaskIds?: string[];
  diagnosingTaskIds?: string[];
  verificationResults?: Record<string, TaskVerificationResult>;
  onCreateTask?: (title: string, description: string, verificationCommand: string) => Promise<void>;
  onExpand: () => void;
  autoOpenOnVerify: boolean;
  onToggleAutoOpen: (val: boolean) => void;
  onOpenProjectModal?: () => void;
  onOpenGenerateModal?: () => void;
  updateInfo?: UpdateInfo | null;
  onOpenUpdateModal?: () => void;
}

type TaskAnimPhase = "waiting_focus" | "celebrating" | "sliding_out";

export default function Miniboard({
  activeProject,
  tasks,
  onVerifyTask,
  onExplainFailure,
  verifyingTaskIds = [],
  diagnosingTaskIds = [],
  verificationResults = {},
  onCreateTask,
  onExpand,
  autoOpenOnVerify,
  onToggleAutoOpen,
  onOpenProjectModal,
  onOpenGenerateModal,
  updateInfo,
  onOpenUpdateModal,
}: MiniboardProps) {
  const [activeTab, setActiveTab] = useState<"active" | "completed">("active");
  const [showSettings, setShowSettings] = useState(false);
  const [showNewTaskInput, setShowNewTaskInput] = useState(false);
  const [newTaskTitle, setNewTaskTitle] = useState("");
  const [isCreatingTask, setIsCreatingTask] = useState(false);
  const [expandedReviews, setExpandedReviews] = useState<Record<string, boolean>>({});
  const [expandedCardIds, setExpandedCardIds] = useState<Record<string, boolean>>({});

  const toggleCardExpanded = (taskId: string) => {
    setExpandedCardIds((prev) => ({ ...prev, [taskId]: !prev[taskId] }));
  };

  // Window Focus Detection
  const [isFocused, setIsFocused] = useState<boolean>(() =>
    typeof document !== "undefined" ? document.hasFocus() : true
  );

  // Set of task IDs that have completely finished their slide-out animation and are committed to Completed tab
  const [dismissedTaskIds, setDismissedTaskIds] = useState<Set<string>>(() => {
    const initial = new Set<string>();
    for (const t of tasks) {
      if (t.status === "completed") {
        initial.add(t.id);
      }
    }
    return initial;
  });

  // Track animation phase for each completing task: "waiting_focus" | "celebrating" | "sliding_out"
  const [animatingPhase, setAnimatingPhase] = useState<Record<string, TaskAnimPhase>>({});

  // Reset or seed dismissed tasks when active project changes
  const currentProjectId = activeProject?.ID;
  const prevProjectIdRef = useRef<string | undefined>(currentProjectId);

  useEffect(() => {
    if (currentProjectId !== prevProjectIdRef.current) {
      prevProjectIdRef.current = currentProjectId;
      const initial = new Set<string>();
      for (const t of tasks) {
        if (t.status === "completed") {
          initial.add(t.id);
        }
      }
      setDismissedTaskIds(initial);
      setAnimatingPhase({});
    }
  }, [currentProjectId, tasks]);

  // Listen to window focus and blur
  useEffect(() => {
    const handleFocus = () => {
      setIsFocused(true);
    };
    const handleBlur = () => {
      setIsFocused(false);
    };

    window.addEventListener("focus", handleFocus);
    window.addEventListener("blur", handleBlur);
    return () => {
      window.removeEventListener("focus", handleFocus);
      window.removeEventListener("blur", handleBlur);
    };
  }, []);

  // Filter tasks for active project and sort by priority (foundational first, tests last)
  const projectTasks = sortTasksByPriority(
    tasks.filter(
      (t) => !activeProject || t.projectId === activeProject.ID || (t as any).project_id === activeProject.ID
    )
  );

  // Active tasks: any uncompleted task OR completed task that has NOT completed its dismissal slide-out
  const activeTasks = projectTasks.filter((t) => {
    if (t.status !== "completed") return true;
    return !dismissedTaskIds.has(t.id);
  });

  // Completed tasks: only completed tasks that have been dismissed (meaning exit animation is complete)
  const completedTasks = projectTasks.filter(
    (t) => t.status === "completed" && dismissedTaskIds.has(t.id)
  );

  // 3-Task Funnel: at most 3 active tasks shown at any time
  const funneledActiveTasks = activeTasks.slice(0, 3);
  const queuedCount = Math.max(0, activeTasks.length - 3);

  // Exit sequence: celebrating (650ms) -> sliding out (450ms) -> commit to dismissed (funnel next task)
  const startExitSequence = useCallback((taskId: string, delayMs = 0) => {
    setTimeout(() => {
      // Phase 1: Celebratory glow & bounce
      setAnimatingPhase((prev) => ({ ...prev, [taskId]: "celebrating" }));

      setTimeout(() => {
        // Phase 2: Smooth slide out to the right
        setAnimatingPhase((prev) => ({ ...prev, [taskId]: "sliding_out" }));

        setTimeout(() => {
          // Phase 3: Commit dismissal, remove from active feed, funnel next backlog task
          setDismissedTaskIds((prev) => new Set([...prev, taskId]));
          setAnimatingPhase((prev) => {
            const next = { ...prev };
            delete next[taskId];
            return next;
          });
        }, 450);
      }, 650);
    }, delayMs);
  }, []);

  // Handle task completions & focus gating
  useEffect(() => {
    const completedPendingDismissal = projectTasks.filter(
      (t) => t.status === "completed" && !dismissedTaskIds.has(t.id)
    );

    if (completedPendingDismissal.length === 0) return;

    if (isFocused) {
      // Window IS focused: trigger exit sequence for any completed task not yet celebrating/sliding
      let delay = 0;
      completedPendingDismissal.forEach((task) => {
        const phase = animatingPhase[task.id];
        if (phase !== "celebrating" && phase !== "sliding_out") {
          startExitSequence(task.id, delay);
          delay += 200; // Stagger if multiple tasks completed while unfocused
        }
      });
    } else {
      // Window is NOT focused: stage as "waiting_focus"
      setAnimatingPhase((prev) => {
        let changed = false;
        const next = { ...prev };
        for (const task of completedPendingDismissal) {
          if (!next[task.id] || next[task.id] === "waiting_focus") {
            if (next[task.id] !== "waiting_focus") {
              next[task.id] = "waiting_focus";
              changed = true;
            }
          }
        }
        return changed ? next : prev;
      });
    }
  }, [tasks, isFocused, dismissedTaskIds, activeProject?.ID, startExitSequence, animatingPhase, projectTasks]);

  const toggleReview = (taskId: string) => {
    setExpandedReviews((prev) => ({ ...prev, [taskId]: !prev[taskId] }));
  };

  const handleCreateNewTask = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newTaskTitle.trim() || !onCreateTask) return;
    setIsCreatingTask(true);
    try {
      await onCreateTask(newTaskTitle.trim(), "", "");
      setNewTaskTitle("");
      setShowNewTaskInput(false);
    } catch (err) {
      console.error("Failed to create task in miniboard:", err);
    } finally {
      setIsCreatingTask(false);
    }
  };

  return (
    <div className="flex flex-col w-full h-full bg-slate-900 text-white select-none overflow-hidden text-left">
      {/* Top Header / Seamless App Title Bar Blend */}
      <header className="flex items-center justify-between px-3 py-2 bg-slate-900 border-b border-slate-800 shrink-0 wails-drag">
        <div className="flex items-center gap-2 min-w-0 pointer-events-none">
          <div className="w-2.5 h-2.5 rounded-full bg-emerald-400 animate-pulse shrink-0" />
          <div className="flex flex-col min-w-0">
            <div className="flex items-center gap-1.5 font-bold text-xs">
              <span className="text-white font-extrabold tracking-wide">MINIBOARD</span>
              {activeProject && (
                <>
                  <span className="text-slate-500">/</span>
                  <span className="text-emerald-400 truncate max-w-[105px]" title={activeProject.Name}>
                    {activeProject.Name}
                  </span>
                </>
              )}
            </div>
          </div>
        </div>

        <div className="flex items-center gap-1 shrink-0 wails-no-drag">
          {/* Update Available Button */}
          {updateInfo?.available && onOpenUpdateModal && (
            <button
              type="button"
              onClick={onOpenUpdateModal}
              className="w-6 h-6 flex items-center justify-center rounded-lg bg-emerald-500/20 hover:bg-emerald-500/30 text-emerald-300 border border-emerald-500/50 transition-colors"
              title={`Update v${updateInfo.latestVersion} available`}
            >
              <ArrowUpCircleIcon className="w-3.5 h-3.5" />
            </button>
          )}

          {/* Miniboard Inline Settings Toggle */}
          <button
            type="button"
            onClick={() => setShowSettings(!showSettings)}
            className={`w-6 h-6 flex items-center justify-center rounded-lg transition-colors border ${
              showSettings
                ? "bg-emerald-500/20 text-emerald-300 border-emerald-500/50"
                : "bg-slate-800 hover:bg-slate-700 text-slate-300 border-slate-700"
            }`}
            title="Miniboard Settings"
          >
            <SettingsIcon className="w-3.5 h-3.5" />
          </button>

          {/* Expand to Full Devboard Window */}
          <button
            type="button"
            onClick={onExpand}
            className="w-6 h-6 flex items-center justify-center rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 transition-colors"
            title="Expand to Full Devboard (Alt+M)"
          >
            <MaximizeIcon className="w-3.5 h-3.5" />
          </button>

          {/* Minimize Window */}
          <button
            type="button"
            onClick={() => WindowMinimise()}
            className="w-6 h-6 flex items-center justify-center rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-300 border border-slate-700 transition-colors"
            title="Minimize"
          >
            <MinusIcon className="w-3.5 h-3.5" />
          </button>

          {/* Close Window */}
          <button
            type="button"
            onClick={() => Quit()}
            className="w-6 h-6 flex items-center justify-center rounded-lg bg-slate-800 hover:bg-rose-600 text-slate-300 hover:text-white border border-slate-700 transition-colors"
            title="Close"
          >
            <XIcon className="w-3.5 h-3.5" />
          </button>
        </div>
      </header>

      {/* Miniboard Inline Settings Drawer */}
      {showSettings && (
        <div className="p-3 bg-slate-850 border-b border-slate-800 text-xs flex flex-col gap-2.5 animate-fadeIn shrink-0">
          <div className="flex items-center justify-between">
            <span className="font-bold text-white text-[11px] uppercase tracking-wider">
              Miniboard Settings
            </span>
            <button
              type="button"
              onClick={() => setShowSettings(false)}
              className="text-slate-400 hover:text-white p-0.5 rounded transition-colors"
              title="Close settings"
            >
              <XIcon className="w-3.5 h-3.5" />
            </button>
          </div>

          <div className="flex items-center justify-between gap-2 p-2 bg-slate-900 rounded-xl border border-slate-700/60">
            <div className="flex flex-col">
              <span className="text-[11px] font-semibold text-slate-200">Auto-open on verify</span>
              <span className="text-[9px] text-slate-400 leading-tight">
                Pop up Miniboard whenever task verification starts
              </span>
            </div>
            {/* Toggle Switch */}
            <button
              type="button"
              role="switch"
              aria-checked={autoOpenOnVerify}
              onClick={() => onToggleAutoOpen(!autoOpenOnVerify)}
              className={`relative inline-flex h-5 w-9 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-300 ease-in-out focus:outline-none ${
                autoOpenOnVerify ? "bg-emerald-500" : "bg-slate-700"
              }`}
            >
              <span
                className={`pointer-events-none inline-block h-4 w-4 transform rounded-full bg-white shadow-md ring-0 transition duration-300 ease-in-out ${
                  autoOpenOnVerify ? "translate-x-4" : "translate-x-0"
                }`}
              />
            </button>
          </div>
        </div>
      )}

      {/* Tab Navigation: Active (3-task funnel) vs Completed */}
      <div className="flex items-center px-3 pt-2 pb-1.5 gap-2 border-b border-slate-800 bg-slate-900/60 shrink-0">
        <button
          type="button"
          onClick={() => setActiveTab("active")}
          className={`flex-1 py-1.5 text-xs font-bold rounded-xl transition-all flex items-center justify-center gap-1.5 ${
            activeTab === "active"
              ? "bg-slate-800 text-white border border-slate-700 shadow-sm"
              : "text-slate-400 hover:text-slate-200"
          }`}
        >
          <span className="flex items-center gap-1.5">
            <TargetIcon className="w-3.5 h-3.5 text-emerald-400" />
            <span>Active</span>
          </span>
          <span className="px-1.5 py-0.2 rounded-md bg-slate-900 text-[10px] font-mono text-emerald-400">
            {funneledActiveTasks.length}
          </span>
        </button>

        <button
          type="button"
          onClick={() => setActiveTab("completed")}
          className={`flex-1 py-1.5 text-xs font-bold rounded-xl transition-all flex items-center justify-center gap-1.5 ${
            activeTab === "completed"
              ? "bg-slate-800 text-white border border-slate-700 shadow-sm"
              : "text-slate-400 hover:text-slate-200"
          }`}
        >
          <span className="flex items-center gap-1.5">
            <CheckCircleIcon className="w-3.5 h-3.5 text-emerald-400" />
            <span>Completed</span>
          </span>
          <span className="px-1.5 py-0.2 rounded-md bg-slate-900 text-[10px] font-mono text-slate-400">
            {completedTasks.length}
          </span>
        </button>
      </div>

      {/* Main Task Feed Container */}
      <div className="flex-1 overflow-y-auto overflow-x-hidden no-scrollbar p-3 flex flex-col gap-2.5 min-h-0">
        {!activeProject ? (
          <div className="flex flex-col items-center justify-center h-full text-center p-4 bg-slate-800/40 border border-dashed border-slate-700 rounded-xl my-auto">
            <FolderOpenIcon className="w-8 h-8 text-slate-400 mb-2" />
            <p className="text-xs font-bold text-white">No Active Project</p>
            <p className="text-[10px] text-slate-400 mt-1 mb-3">
              Open a project in the full Devboard window to view its miniboard.
            </p>
            {onOpenProjectModal && (
              <button
                type="button"
                onClick={onOpenProjectModal}
                className="px-3 py-1.5 bg-emerald-500 hover:bg-emerald-600 text-slate-950 font-bold text-xs rounded-xl transition-colors"
              >
                Open Project
              </button>
            )}
          </div>
        ) : activeTab === "active" ? (
          <>
            {/* 3-Task Focus Funnel Feed */}
            {funneledActiveTasks.length === 0 ? (
              <div className="flex flex-col items-center justify-center py-12 px-4 text-center bg-slate-800/30 border border-dashed border-slate-700/60 rounded-xl my-auto">
                <PartyPopperIcon className="w-8 h-8 text-emerald-400 mb-2" />
                <p className="text-xs font-bold text-white">All Active Tasks Completed!</p>
                <p className="text-[10px] text-slate-400 mt-1 mb-3">
                  Create a new task below or review your achievements in the Completed tab.
                </p>
                <div className="flex items-center gap-2">
                  <button
                    type="button"
                    onClick={() => setShowNewTaskInput(true)}
                    className="px-3 py-1.5 bg-white text-black hover:bg-slate-200 font-bold text-xs rounded-xl transition-colors shadow-sm"
                  >
                    + Add New Task
                  </button>
                  {onOpenGenerateModal && (
                    <button
                      type="button"
                      onClick={onOpenGenerateModal}
                      className="flex items-center gap-1.5 px-3 py-1.5 bg-gradient-to-r from-emerald-500/20 to-teal-500/20 hover:from-emerald-500/30 hover:to-teal-500/30 text-emerald-300 border border-emerald-500/40 font-bold text-xs rounded-xl transition-all shadow-sm active:scale-95"
                      title="Taskman - AI Task Planner"
                    >
                      <SparklesIcon className="w-3.5 h-3.5" />
                      <span>Taskman</span>
                    </button>
                  )}
                </div>
              </div>
            ) : (
              funneledActiveTasks.map((task) => {
                const phase = animatingPhase[task.id];
                const isWaitingFocus = phase === "waiting_focus";
                const isCelebrating = phase === "celebrating";
                const isSlidingOut = phase === "sliding_out";
                const isFinished = isWaitingFocus || isCelebrating || isSlidingOut || task.status === "completed";

                const isVerifying =
                  verifyingTaskIds.includes(task.id) || task.status === "verifying";
                const isDiagnosing = diagnosingTaskIds.includes(task.id);
                const verificationResult = verificationResults[task.id];
                const rawError = verificationResult?.error;
                const failureInfo = verificationResult?.failureExplanation;
                const llmFeedback = verificationResult?.llmFeedback;
                const missingItems = verificationResult?.missingItems;
                const isReviewHidden = !!expandedReviews[task.id];
                const isCardExpanded = !!expandedCardIds[task.id];

                return (
                  <div
                    key={task.id}
                    className={`relative flex flex-col p-3 rounded-xl border transition-all duration-500 shrink-0 ${
                      isSlidingOut
                        ? "translate-x-[120%] opacity-0 pointer-events-none bg-emerald-950/40 border-emerald-500/80"
                        : isCelebrating
                        ? "animate-celebrate bg-gradient-to-r from-emerald-950/90 via-emerald-900/70 to-slate-800/90 border-emerald-400 ring-2 ring-emerald-400/60 scale-[1.02] shadow-xl shadow-emerald-500/25"
                        : isWaitingFocus
                        ? "bg-emerald-950/30 border-emerald-600/70 shadow-md ring-1 ring-emerald-500/30"
                        : isVerifying
                        ? "bg-slate-800/95 border-amber-500/80 shadow-lg shadow-amber-500/10 ring-1 ring-amber-500/30"
                        : task.status === "failed"
                        ? "bg-slate-800/90 border-rose-600/70 shadow-md"
                        : "bg-slate-800/80 border-slate-700/80 hover:border-slate-600 animate-funnel-in"
                    }`}
                  >
                    {/* Scanline Verification Animation */}
                    {isVerifying && (
                      <div className="absolute top-0 left-0 right-0 h-0.5 bg-gradient-to-r from-transparent via-amber-400 to-transparent animate-scanline pointer-events-none rounded-t-xl" />
                    )}

                    {/* Card Title & Status Badge */}
                    <div className="flex items-start justify-between gap-2">
                      <h4
                        onClick={() => toggleCardExpanded(task.id)}
                        className={`font-bold text-xs leading-tight flex-1 transition-colors cursor-pointer select-text hover:text-emerald-300 ${
                          isCardExpanded ? "break-words" : "line-clamp-2"
                        } ${
                          isFinished ? "text-emerald-200 line-through decoration-emerald-400/60" : "text-white"
                        }`}
                        title={isCardExpanded ? "Click to collapse" : "Click to expand full title & description"}
                      >
                        {task.title}
                      </h4>
                      <span
                        className={`px-1.5 py-0.5 text-[9px] font-bold rounded shrink-0 flex items-center gap-1 transition-all ${
                          isCelebrating
                            ? "bg-emerald-500 text-slate-950 shadow-md shadow-emerald-500/40 font-extrabold"
                            : isWaitingFocus
                            ? "bg-emerald-950/90 text-emerald-300 border border-emerald-600/80"
                            : isVerifying
                            ? "bg-amber-950/80 text-amber-300 border border-amber-800/80 animate-pulse"
                            : task.status === "failed"
                            ? "bg-rose-950/80 text-rose-300 border border-rose-800/80"
                            : "bg-blue-950/80 text-blue-300 border border-blue-800/80"
                        }`}
                      >
                        {isCelebrating ? (
                          <>
                            <CheckIcon className="w-3 h-3" />
                            <span>Complete!</span>
                          </>
                        ) : isWaitingFocus ? (
                          <>
                            <CheckIcon className="w-3 h-3" />
                            <span>Ready (focus window)</span>
                          </>
                        ) : isVerifying ? (
                          "Verifying..."
                        ) : task.status === "failed" ? (
                          "Failed"
                        ) : (
                          "In Progress"
                        )}
                      </span>
                    </div>

                    {/* Formatted Description Container */}
                    {!isFinished && task.description && (
                      <FormattedTaskDescription
                        description={task.description}
                        isExpanded={isCardExpanded}
                        onToggleExpand={() => toggleCardExpanded(task.id)}
                        compact={true}
                      />
                    )}

                    {/* Build / Test Error Banner if verification failed */}
                    {rawError && !isFinished && (
                      <div className="mt-2 p-2 bg-black/60 border border-rose-900/60 rounded-lg text-[10px] flex flex-col gap-1">
                        <div className="flex items-center justify-between">
                          <span className="font-bold text-rose-400 flex items-center gap-1">
                            <AlertTriangleIcon className="w-3 h-3" />
                            <span>Check Error</span>
                          </span>
                          {onExplainFailure && !failureInfo && (
                            <button
                              type="button"
                              disabled={isDiagnosing}
                              onClick={() => onExplainFailure(task.id)}
                              className="inline-flex items-center gap-1 px-1.5 py-0.5 bg-amber-500/20 hover:bg-amber-500/30 text-amber-300 border border-amber-600/40 rounded text-[9px] font-semibold"
                            >
                              {isDiagnosing ? (
                                "..."
                              ) : (
                                <>
                                  <SparklesIcon className="w-2.5 h-2.5" />
                                  <span>Ask AI</span>
                                </>
                              )}
                            </button>
                          )}
                        </div>
                        <pre className="p-1 bg-black/80 rounded text-rose-300 font-mono text-[9px] overflow-x-auto whitespace-pre-wrap max-h-20 no-scrollbar">
                          {rawError}
                        </pre>
                      </div>
                    )}

                    {/* AI Diagnosis Drawer */}
                    {failureInfo && !isFinished && (
                      <div className="mt-2 p-2 bg-slate-900 border border-amber-900/60 rounded-lg text-[10px]">
                        <span className="font-bold text-amber-300 flex items-center gap-1">
                          <LightbulbIcon className="w-3 h-3" />
                          <span>AI Diagnosis:</span>
                        </span>
                        <p className="text-slate-300 mt-0.5 leading-normal">{failureInfo.explanation}</p>
                      </div>
                    )}

                    {/* AI Code Review Feedback when verification did not pass */}
                    {llmFeedback && !failureInfo && !isFinished && (
                      <div className="mt-2 p-2 bg-amber-950/30 border border-amber-800/50 rounded-lg text-[10px] flex flex-col gap-1">
                        <div className="flex items-center justify-between gap-2">
                          <span className="font-bold text-amber-300 flex items-center gap-1">
                            <SparklesIcon className="w-3 h-3" />
                            <span>AI Review</span>
                          </span>
                          <button
                            type="button"
                            onClick={() => toggleReview(task.id)}
                            className="text-[9px] font-semibold text-amber-300/80 hover:text-amber-200 transition-colors"
                          >
                            {isReviewHidden ? "Show" : "Hide"}
                          </button>
                        </div>
                        {!isReviewHidden && (
                          <div className="flex flex-col gap-1 max-h-28 overflow-y-auto custom-scrollbar pr-1">
                            <p className="text-slate-200 leading-relaxed whitespace-pre-wrap select-text">
                              {llmFeedback}
                            </p>
                            {missingItems && missingItems.length > 0 && (
                              <ul className="space-y-0.5 pt-1 border-t border-amber-900/40 text-amber-200/90">
                                {missingItems.map((item, idx) => (
                                  <li key={idx} className="flex items-start gap-1.5 leading-snug">
                                    <span className="w-1 h-1 rounded-full bg-amber-400 mt-1.5 shrink-0" />
                                    <span className="flex-1 min-w-0">{item}</span>
                                  </li>
                                ))}
                              </ul>
                            )}
                          </div>
                        )}
                      </div>
                    )}

                    {/* Card Footer: Verify Action or Focus Completion Hint */}
                    <div className="flex items-center justify-between mt-2.5 pt-2 border-t border-slate-700/60 text-[10px]">
                      {isFinished ? (
                        <div className="flex items-center gap-1.5 text-[10px] text-emerald-400 font-semibold">
                          <CheckIcon className="w-3 h-3" />
                          <span>
                            {isWaitingFocus
                              ? "Focus window to complete"
                              : isCelebrating
                              ? "Completed!"
                              : "Archiving..."}
                          </span>
                        </div>
                      ) : onVerifyTask ? (
                        <button
                          type="button"
                          disabled={isVerifying}
                          onClick={() => onVerifyTask(task.id)}
                          className="flex items-center gap-1 px-2.5 py-1 bg-slate-700 hover:bg-slate-600 disabled:opacity-50 text-white rounded-lg font-bold transition-all shadow-sm active:scale-95 text-[10px]"
                        >
                          {isVerifying ? (
                            <LoaderIcon className="w-3 h-3 animate-spin text-amber-400" />
                          ) : (
                            <PlayIcon className="w-2.5 h-2.5" />
                          )}
                          <span>{isVerifying ? "Verifying..." : "Verify"}</span>
                        </button>
                      ) : null}
                      <span className="text-[9px] text-slate-500 font-mono">
                        {isFinished ? "Auto-funnel" : "Alt+V"}
                      </span>
                    </div>
                  </div>
                );
              })
            )}

            {/* Funnel Queue Status Pill */}
            {queuedCount > 0 && (
              <div className="flex items-center justify-center gap-1.5 py-2 px-3 bg-slate-800/40 border border-dashed border-slate-700/80 rounded-xl text-[10px] text-slate-400">
                <HourglassIcon className="w-3.5 h-3.5 text-slate-400" />
                <span>
                  <strong>+{queuedCount}</strong> more in queue — auto-funnels in as tasks complete
                </span>
              </div>
            )}
          </>
        ) : (
          /* Completed Tasks Tab */
          <>
            {completedTasks.length === 0 ? (
              <div className="flex flex-col items-center justify-center py-12 px-4 text-center bg-slate-800/30 border border-dashed border-slate-700/60 rounded-xl my-auto">
                <ClipboardCheckIcon className="w-8 h-8 text-slate-500 mb-2" />
                <p className="text-xs font-bold text-white">No Completed Tasks Yet</p>
                <p className="text-[10px] text-slate-400 mt-1">
                  Verified tasks will appear here with review details.
                </p>
              </div>
            ) : (
              completedTasks.map((task) => {
                const verificationResult = verificationResults[task.id];
                const hasReview = verificationResult?.llmFeedback;
                const isExpanded = expandedReviews[task.id];

                const isCardExpanded = !!expandedCardIds[task.id];

                return (
                  <div
                    key={task.id}
                    className="flex flex-col p-3 rounded-xl border border-emerald-900/50 bg-slate-800/80 shrink-0"
                  >
                    <div className="flex items-start justify-between gap-2">
                      <h4
                        onClick={() => toggleCardExpanded(task.id)}
                        className={`font-bold text-xs text-white line-through text-slate-300 leading-tight flex-1 cursor-pointer select-text hover:text-emerald-300 ${
                          isCardExpanded ? "break-words" : "line-clamp-2"
                        }`}
                        title={isCardExpanded ? "Click to collapse" : "Click to expand full title & description"}
                      >
                        {task.title}
                      </h4>
                      <span className="inline-flex items-center gap-1 px-1.5 py-0.5 text-[9px] font-bold rounded bg-emerald-950/80 text-emerald-400 border border-emerald-800/80 shrink-0">
                        <CheckIcon className="w-2.5 h-2.5" />
                        <span>Verified</span>
                      </span>
                    </div>

                    {/* Formatted Description Container */}
                    {task.description && (
                      <FormattedTaskDescription
                        description={task.description}
                        isExpanded={isCardExpanded}
                        onToggleExpand={() => toggleCardExpanded(task.id)}
                        compact={true}
                      />
                    )}

                    {hasReview && (
                      <div className="mt-2 pt-2 border-t border-slate-700/60">
                        <button
                          type="button"
                          onClick={() => toggleReview(task.id)}
                          className="text-[10px] text-emerald-400 hover:text-emerald-300 font-semibold flex items-center gap-1"
                        >
                          <SparklesIcon className="w-3 h-3" />
                          <span>{isExpanded ? "Hide Review" : "View AI Review"}</span>
                        </button>
                        {isExpanded && (
                          <div className="mt-1 p-2 bg-emerald-950/40 border border-emerald-900/60 rounded-lg text-[10px] text-slate-300 leading-relaxed whitespace-pre-wrap">
                            {verificationResult.llmFeedback}
                          </div>
                        )}
                      </div>
                    )}
                  </div>
                );
              })
            )}
          </>
        )}
      </div>

      {/* Bottom Bar: Quick Task Creation Input */}
      <footer className="p-2.5 bg-slate-900 border-t border-slate-800 shrink-0">
        {showNewTaskInput ? (
          <form onSubmit={handleCreateNewTask} className="flex flex-col gap-1.5">
            <input
              type="text"
              autoFocus
              value={newTaskTitle}
              onChange={(e) => setNewTaskTitle(e.target.value)}
              placeholder="Task title..."
              disabled={isCreatingTask}
              className="w-full bg-slate-800 border border-slate-700 rounded-lg px-2.5 py-1.5 text-xs text-white placeholder-slate-500 outline-none focus:border-emerald-500 transition-colors"
            />
            <div className="flex justify-end gap-1.5">
              <button
                type="button"
                onClick={() => {
                  setShowNewTaskInput(false);
                  setNewTaskTitle("");
                }}
                className="px-2 py-1 text-[10px] font-semibold text-slate-400 hover:text-white"
              >
                Cancel
              </button>
              <button
                type="submit"
                disabled={!newTaskTitle.trim() || isCreatingTask}
                className="px-3 py-1 bg-emerald-500 hover:bg-emerald-600 disabled:opacity-50 text-slate-950 font-bold text-[10px] rounded-lg transition-colors"
              >
                {isCreatingTask ? "Adding..." : "Add"}
              </button>
            </div>
          </form>
        ) : (
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-1.5">
              <button
                type="button"
                onClick={() => setShowNewTaskInput(true)}
                className="flex items-center gap-1 text-xs font-bold text-slate-300 hover:text-white transition-colors"
              >
                <PlusIcon className="w-3.5 h-3.5" />
                <span>New Task</span>
              </button>
              {onOpenGenerateModal && (
                <button
                  type="button"
                  onClick={onOpenGenerateModal}
                  className="flex items-center gap-1 px-2 py-0.5 bg-gradient-to-r from-emerald-500/20 to-teal-500/20 hover:from-emerald-500/30 hover:to-teal-500/30 text-emerald-300 border border-emerald-500/40 text-[11px] font-bold rounded-lg transition-all shadow-sm active:scale-95"
                  title="Taskman - AI Task Planner"
                >
                  <SparklesIcon className="w-3 h-3" />
                  <span>Taskman</span>
                </button>
              )}
            </div>
            <div className="flex items-center gap-2 text-[9px] text-slate-500 font-mono">
              <span>Alt+V Verify</span>
              <span>•</span>
              <span>Alt+M Expand</span>
            </div>
          </div>
        )}
      </footer>
    </div>
  );
}
