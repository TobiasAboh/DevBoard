import Overview from "../pages/overview";
import TasksKanban from "../pages/tasksKanban";
import { Task, Project, TaskVerificationResult } from "../types";
import {
  ClipboardListIcon,
  FolderIcon,
  PictureInPictureIcon,
  PlusIcon,
  SparklesIcon,
} from "./icons";

interface ViewportProps {
  isSidebarOpen?: boolean;
  currentPage?: "overview" | "tasks";
  tasks: Task[];
  allTasks?: Task[];
  projects?: Project[];
  activeProject?: Project | null;
  onSelectProject?: (proj: Project) => void;
  onVerifyTask?: (taskId: string) => Promise<void>;
  onExplainFailure?: (taskId: string) => Promise<void>;
  verifyingTaskIds?: string[];
  diagnosingTaskIds?: string[];
  verificationResults?: Record<string, TaskVerificationResult>;
  onOpenNewTaskModal?: () => void;
  onOpenGenerateModal?: () => void;
  onOpenProjectModal?: () => void;
  onToggleMiniboard?: () => void;
}

export default function Viewport({
  isSidebarOpen = true,
  currentPage = "overview",
  tasks,
  allTasks = [],
  projects = [],
  activeProject,
  onSelectProject,
  onVerifyTask,
  onExplainFailure,
  verifyingTaskIds,
  diagnosingTaskIds,
  verificationResults,
  onOpenNewTaskModal,
  onOpenGenerateModal,
  onOpenProjectModal,
  onToggleMiniboard,
}: ViewportProps) {
  return (
    <>
      {/* Top Header Row (fixed left-80 right-3, does not expand when sidebar closes) */}
      <header className="absolute top-3 left-80 right-3 min-h-[42px] h-[44px] flex justify-between items-center px-4 bg-slate-800 border border-slate-700 rounded-2xl shadow-xl z-10 backdrop-blur-md">
        <div className="flex items-center gap-2 text-xs">
          {currentPage === "overview" ? (
            <FolderIcon className="w-4 h-4 text-slate-400" />
          ) : (
            <ClipboardListIcon className="w-4 h-4 text-slate-400" />
          )}
          {activeProject ? (
            <div className="flex items-center gap-1.5 font-bold text-white">
              <span className="text-emerald-400">{activeProject.Name}</span>
              <span className="text-slate-500">/</span>
              <span className="text-slate-300">
                {currentPage === "overview" ? "Overview" : "Tasks Kanban"}
              </span>
            </div>
          ) : (
            <div className="flex items-center gap-2">
              <span className="text-slate-400">
                {currentPage === "tasks" ? "All Projects" : "No project opened"}
              </span>
              {currentPage === "overview" && onOpenProjectModal && (
                <button
                  type="button"
                  onClick={onOpenProjectModal}
                  className="text-emerald-400 hover:text-emerald-300 font-semibold underline text-xs ml-1"
                >
                  Open a folder
                </button>
              )}
            </div>
          )}
        </div>

        <div className="flex items-center gap-2">
          {onToggleMiniboard && (
            <button
              type="button"
              onClick={onToggleMiniboard}
              className="flex items-center gap-1.5 px-3 py-1 bg-slate-700/80 hover:bg-slate-700 text-slate-300 hover:text-white border border-slate-600/80 text-xs font-bold rounded-xl transition-all shadow-sm active:scale-95"
              title="Toggle Miniboard Floating View (Alt+M)"
            >
              <PictureInPictureIcon className="w-3.5 h-3.5" />
              <span>Miniboard</span>
            </button>
          )}
          {onOpenGenerateModal && (
            <button
              type="button"
              onClick={onOpenGenerateModal}
              className="flex items-center gap-1.5 px-3 py-1 bg-gradient-to-r from-emerald-500/20 to-teal-500/20 hover:from-emerald-500/30 hover:to-teal-500/30 text-emerald-300 border border-emerald-500/40 text-xs font-bold rounded-xl transition-all shadow-sm active:scale-95"
              title="Taskman - AI Task Planner"
            >
              <SparklesIcon className="w-3.5 h-3.5" />
              <span>Taskman</span>
            </button>
          )}
          {onOpenNewTaskModal && (
            <button
              type="button"
              onClick={onOpenNewTaskModal}
              className="flex items-center gap-1.5 px-3 py-1 bg-white text-black hover:bg-slate-200 text-xs font-bold rounded-xl transition-all shadow-sm active:scale-95"
            >
              <PlusIcon className="w-3.5 h-3.5" />
              <span>New Task</span>
            </button>
          )}
        </div>
      </header>

      {/* Main Viewport Box (below header, expands from left-80 to left-3 when sidebar closes) */}
      <div
        className={`flex flex-col z-0 absolute border border-slate-700/80 top-[68px] bottom-3 right-3 bg-slate-900/95 rounded-2xl transition-all duration-500 ease-[cubic-bezier(0.16,1,0.3,1)] overflow-hidden shadow-2xl backdrop-blur-md ${
          isSidebarOpen ? "left-80" : "left-3"
        }`}
      >
        {/* Main Content Area */}
        <div className="flex-1 overflow-y-auto no-scrollbar">
          {currentPage === "overview" ? (
            <Overview
              tasks={tasks}
              activeProject={activeProject}
              onVerifyTask={onVerifyTask}
              onExplainFailure={onExplainFailure}
              verifyingTaskIds={verifyingTaskIds}
              diagnosingTaskIds={diagnosingTaskIds}
              verificationResults={verificationResults}
              onOpenNewTaskModal={onOpenNewTaskModal}
            />
          ) : (
            <TasksKanban
              projects={projects}
              allTasks={allTasks.length > 0 ? allTasks : tasks}
              activeProject={activeProject}
              onSelectProject={onSelectProject}
              onVerifyTask={onVerifyTask}
              onExplainFailure={onExplainFailure}
              verifyingTaskIds={verifyingTaskIds}
              diagnosingTaskIds={diagnosingTaskIds}
              verificationResults={verificationResults}
              onOpenNewTaskModal={onOpenNewTaskModal}
              onOpenProjectModal={onOpenProjectModal}
            />
          )}
        </div>
      </div>
    </>
  );
}
