import { useState, useEffect, useCallback } from "react";
import "./App.css";
import {
  Task,
  Project,
  TaskVerificationResult,
  GeneratedTaskItem,
  UpdateInfo,
  UpdateProgress,
} from "./types";
import {
  OpenProject,
  CreateTask,
  ListTasks,
  ListAllTasks,
  ListProjects,
  GetActiveProject,
  VerifyTask,
  TriggerVerification,
  ExplainTaskFailure,
  ToggleMiniboard,
  SetMiniboardMode,
  IsMiniboardMode,
  GetSettings,
  SaveSetting,
  GetAppVersion,
  GetPendingUpdate,
  CheckForUpdates,
  InstallUpdate,
} from "../wailsjs/go/main/App";
import { EventsOn, WindowMinimise, WindowToggleMaximise, Quit } from "../wailsjs/runtime/runtime";
import Viewport from "./component/viewport";
import Sidebar from "./component/sidebar";
import NewProjectModal from "./component/newProjectModal";
import NewTaskModal from "./component/newTaskModal";
import SettingsModal from "./component/settingsModal";
import GenerateTasksModal from "./component/generateTasksModal";
import Miniboard from "./component/miniboard";
import UpdateModal from "./component/updateModal";
import {
  AlertTriangleIcon,
  ArrowUpCircleIcon,
  CheckCircleIcon,
  DownloadIcon,
  MinusIcon,
  SquareIcon,
  XIcon,
  ZapIcon,
} from "./component/icons";

interface ToastNotification {
  title: string;
  message?: string;
  status: "completed" | "failed" | "info";
  taskId?: string;
}

function playNotificationChime(status: "completed" | "failed") {
  try {
    const AudioCtx = window.AudioContext || (window as any).webkitAudioContext;
    if (!AudioCtx) return;
    const ctx = new AudioCtx();
    const osc = ctx.createOscillator();
    const gain = ctx.createGain();
    osc.connect(gain);
    gain.connect(ctx.destination);

    const now = ctx.currentTime;
    if (status === "completed") {
      // Pleasant rising arpeggio (C5 -> E5 -> G5)
      osc.type = "sine";
      osc.frequency.setValueAtTime(523.25, now);
      osc.frequency.exponentialRampToValueAtTime(659.25, now + 0.1);
      osc.frequency.exponentialRampToValueAtTime(783.99, now + 0.2);
      gain.gain.setValueAtTime(0.12, now);
      gain.gain.exponentialRampToValueAtTime(0.001, now + 0.45);
      osc.start(now);
      osc.stop(now + 0.45);
    } else {
      // Gentle descending tone (F4 -> D4)
      osc.type = "triangle";
      osc.frequency.setValueAtTime(349.23, now);
      osc.frequency.exponentialRampToValueAtTime(293.66, now + 0.15);
      gain.gain.setValueAtTime(0.12, now);
      gain.gain.exponentialRampToValueAtTime(0.001, now + 0.4);
      osc.start(now);
      osc.stop(now + 0.4);
    }
  } catch (e) {
    // Ignore audio autoplay restrictions
  }
}

function App() {
  const [currentPage, setCurrentPage] = useState<"overview" | "tasks">("overview");
  const [projectModalOpen, setProjectModalOpen] = useState(false);
  const [taskModalOpen, setTaskModalOpen] = useState(false);
  const [generateModalOpen, setGenerateModalOpen] = useState(false);
  const [settingsModalOpen, setSettingsModalOpen] = useState(false);
  const [isSidebarOpen, setIsSidebarOpen] = useState(false);
  const [isMiniboardMode, setIsMiniboardMode] = useState(false);
  const [autoOpenOnVerify, setAutoOpenOnVerify] = useState(false);

  // Auto-update state
  const [appVersion, setAppVersion] = useState("0.1.7");
  const [updateInfo, setUpdateInfo] = useState<UpdateInfo | null>(null);
  const [updateProgress, setUpdateProgress] = useState<UpdateProgress | null>(null);
  const [isUpdating, setIsUpdating] = useState(false);
  const [updateError, setUpdateError] = useState("");
  const [updateModalOpen, setUpdateModalOpen] = useState(false);
  const [updateBannerDismissed, setUpdateBannerDismissed] = useState(false);

  const [projects, setProjects] = useState<Project[]>([]);
  const [activeProject, setActiveProject] = useState<Project | null>(null);
  const [tasks, setTasks] = useState<Task[]>([]);
  const [allTasks, setAllTasks] = useState<Task[]>([]);
  const [verifyingTaskIds, setVerifyingTaskIds] = useState<string[]>([]);
  const [diagnosingTaskIds, setDiagnosingTaskIds] = useState<string[]>([]);
  const [verificationResults, setVerificationResults] = useState<
    Record<string, TaskVerificationResult>
  >({});
  const [toast, setToast] = useState<ToastNotification | null>(null);

  // Fetch projects from SQLite
  const refreshProjects = useCallback(async () => {
    try {
      const list = await ListProjects();
      setProjects(list || []);
    } catch (err) {
      console.error("Failed to list projects:", err);
    }
  }, []);

  // Fetch tasks for the current active project
  const refreshTasks = useCallback(async () => {
    try {
      const list = await ListTasks();
      setTasks(list || []);
    } catch (err) {
      console.error("Failed to list tasks:", err);
    }
  }, []);

  // Fetch all tasks across all projects for Kanban board
  const refreshAllTasks = useCallback(async () => {
    try {
      const list = await ListAllTasks();
      setAllTasks(list || []);
    } catch (err) {
      console.error("Failed to list all tasks:", err);
    }
  }, []);

  // Initial load
  useEffect(() => {
    refreshProjects();
    refreshAllTasks();

    GetActiveProject()
      .then((proj) => {
        if (proj) {
          setActiveProject(proj);
          refreshTasks();
        }
      })
      .catch(() => {
        // No active project yet
      });

    // Check Miniboard mode and settings on startup
    IsMiniboardMode()
      .then((mode) => setIsMiniboardMode(mode))
      .catch((err) => console.error("Failed to check miniboard mode:", err));

    GetSettings()
      .then((s) => {
        if (s) {
          setAutoOpenOnVerify(s["miniboard_on_verify"] === "true");
        }
      })
      .catch((err) => console.error("Failed to load settings:", err));

    GetAppVersion()
      .then((ver) => {
        if (ver) setAppVersion(ver);
      })
      .catch(() => {});

    GetPendingUpdate()
      .then((pending) => {
        if (pending && pending.available) {
          setUpdateInfo(pending);
        }
      })
      .catch(() => {});

    // Listen to real-time status transitions emitted by verifier in Go backend
    const cancelStatusListener = EventsOn("task:status_changed", (data: any) => {
      console.log("Task status changed event received:", data);
      if (data && data.task) {
        const taskId = data.task.id || data.task.ID;
        if (data.newStatus === "verifying") {
          setVerifyingTaskIds((prev) => Array.from(new Set([...prev, taskId])));
        } else {
          setVerifyingTaskIds((prev) => prev.filter((id) => id !== taskId));
        }
      }
      refreshTasks();
      refreshAllTasks();
    });

    // Listen to filesystem changes emitted by watcher in Go backend
    const cancelWatcherListener = EventsOn("watcher:file_changed", (data: any) => {
      console.log("Watcher file changed:", data);
      const files = data?.files || [];
      const summary = files.length === 1 ? files[0] : `${files.length} file(s)`;
      setToast({
        title: `File saved (${summary}) — Auto-verifying...`,
        status: "info",
      });
      setTimeout(() => setToast(null), 3000);
    });

    // Listen to task notification events (Milestone 15)
    const cancelNotificationListener = EventsOn("task:notification", (data: any) => {
      if (data && data.title) {
        const notifStatus = data.status === "completed" ? "completed" : "failed";
        setToast({
          title: data.title,
          message: data.message,
          status: notifStatus,
          taskId: data.taskId,
        });
        playNotificationChime(notifStatus);
        setTimeout(() => setToast(null), 5000);
      }
    });

    // Listen to verification result payloads on auto-verify or manual verify
    const cancelVerifiedListener = EventsOn("task:verified", (result: any) => {
      console.log("Task verified event received:", result);
      if (result && (result.taskId || result.TaskID)) {
        const id = result.taskId || result.TaskID;
        setVerificationResults((prev) => ({ ...prev, [id]: result }));
      }
      refreshTasks();
      refreshAllTasks();
    });

    // Listen to global OS-level hotkey events (Alt+V, Alt+M)
    const cancelHotkeyListener = EventsOn("hotkey:triggered", (data: any) => {
      console.log("Global hotkey triggered:", data);
      if (data?.key === "Alt+M") {
        // Alt+M toggles miniboard mode
        return;
      }
      setToast({
        title: `Verification Triggered (${data?.key || "Alt+V"})`,
        status: "info",
      });
      setTimeout(() => setToast(null), 3500);
      refreshTasks();
      refreshAllTasks();
    });

    // Listen to auto-restored or backend-opened projects
    const cancelProjectOpenedListener = EventsOn("project:opened", (proj: Project) => {
      if (proj && proj.ID) {
        setActiveProject(proj);
        refreshProjects();
        refreshTasks();
        refreshAllTasks();
      }
    });

    // Listen to miniboard mode changes from backend
    const cancelMiniboardListener = EventsOn("miniboard:mode_changed", (enabled: boolean) => {
      setIsMiniboardMode(enabled);
      refreshTasks();
      refreshAllTasks();
    });

    // Listen for available updates & live download/install progress
    const cancelUpdateAvailableListener = EventsOn("update:available", (info: UpdateInfo) => {
      if (info && info.available) {
        setUpdateInfo(info);
        setUpdateBannerDismissed(false);
      }
    });

    const cancelUpdateProgressListener = EventsOn("update:progress", (prog: UpdateProgress) => {
      if (prog) {
        setUpdateProgress(prog);
        if (prog.stage === "error" && prog.error) {
          setUpdateError(prog.error);
          setIsUpdating(false);
        }
      }
    });

    return () => {
      if (cancelStatusListener) cancelStatusListener();
      if (cancelWatcherListener) cancelWatcherListener();
      if (cancelNotificationListener) cancelNotificationListener();
      if (cancelVerifiedListener) cancelVerifiedListener();
      if (cancelHotkeyListener) cancelHotkeyListener();
      if (cancelProjectOpenedListener) cancelProjectOpenedListener();
      if (cancelMiniboardListener) cancelMiniboardListener();
      if (cancelUpdateAvailableListener) cancelUpdateAvailableListener();
      if (cancelUpdateProgressListener) cancelUpdateProgressListener();
    };
  }, [refreshProjects, refreshTasks, refreshAllTasks]);

  // Keyboard Shortcut listener: Alt+V (verification) & Alt+M (miniboard toggle)
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      const isAltM = e.altKey && e.key.toLowerCase() === "m";
      if (isAltM) {
        e.preventDefault();
        ToggleMiniboard();
        return;
      }

      const isAltV = e.altKey && e.key.toLowerCase() === "v";
      const isCtrlShiftV = (e.ctrlKey || e.metaKey) && e.shiftKey && e.key.toLowerCase() === "v";
      if (isAltV || isCtrlShiftV) {
        e.preventDefault();
        setToast({
          title: "Manual Verification Triggered (Alt+V)",
          status: "info",
        });
        setTimeout(() => setToast(null), 3000);
        TriggerVerification()
          .then((results) => {
            console.log("TriggerVerification results:", results);
            refreshTasks();
            refreshAllTasks();
          })
          .catch((err) => {
            console.error("Manual verification error:", err);
            const msg = typeof err === "string" ? err : err?.message || String(err);
            setToast({
              title: "Verification failed",
              message: msg,
              status: "failed",
            });
            setTimeout(() => setToast(null), 4500);
          });
      }
    };

    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [refreshTasks, refreshAllTasks]);

  // Responsive sidebar handling
  useEffect(() => {
    let prevWidth = window.innerWidth;
    const handleResize = () => {
      const currentWidth = window.innerWidth;
      if (currentWidth < 700 && prevWidth >= 700) {
        setIsSidebarOpen(false);
      }
      prevWidth = currentWidth;
    };

    if (window.innerWidth >= 700) {
      setIsSidebarOpen(true);
    }

    window.addEventListener("resize", handleResize);
    return () => window.removeEventListener("resize", handleResize);
  }, []);

  // Open or switch project
  const handleOpenProject = async (name: string, rootPath: string) => {
    try {
      const proj = await OpenProject(name, rootPath);
      if (!proj) {
        throw new Error("Project failed to load");
      }
      setActiveProject(proj);
      await refreshProjects();
      await refreshTasks();
      await refreshAllTasks();
    } catch (err: any) {
      console.error("Failed to open project:", err);
      const msg = typeof err === "string" ? err : err?.message || String(err);
      setToast({
        title: "Could not open project",
        message: msg,
        status: "failed",
      });
      setTimeout(() => setToast(null), 5000);
      throw err;
    }
  };

  const handleSelectProject = async (proj: Project) => {
    if (activeProject?.ID === proj.ID) return;
    try {
      await handleOpenProject(proj.Name, proj.RootPath);
    } catch {
      // Error already surfaced via toast
    }
  };

  // Create a new task
  const handleCreateTask = async (
    title: string,
    description: string,
    verificationCommand: string = ""
  ) => {
    if (!activeProject) {
      setProjectModalOpen(true);
      return;
    }
    try {
      await CreateTask(title, description, verificationCommand);
      await refreshTasks();
      await refreshAllTasks();
    } catch (err) {
      console.error("Failed to create task:", err);
      alert(`Could not create task: ${err}`);
    }
  };

  // Import batch of AI-planned tasks (Milestone 16)
  const handleImportGeneratedTasks = async (importedTasks: GeneratedTaskItem[]) => {
    if (!activeProject || importedTasks.length === 0) return;
    try {
      for (const t of importedTasks) {
        await CreateTask(t.title, t.description, t.verificationCommand || "");
      }
      await refreshTasks();
      await refreshAllTasks();
      setToast({
        title: `Imported ${importedTasks.length} task${importedTasks.length > 1 ? "s" : ""}`,
        message: "AI-generated tasks added to project successfully.",
        status: "completed",
      });
    } catch (err: any) {
      console.error("Failed to import generated tasks:", err);
      setToast({
        title: "Import Failed",
        message: err?.message || "Failed to import tasks to project.",
        status: "failed",
      });
    }
  };

  // Toggle auto-opening miniboard setting from either full view or miniboard
  const handleToggleAutoOpenMiniboard = async (val: boolean) => {
    setAutoOpenOnVerify(val);
    try {
      await SaveSetting("miniboard_on_verify", String(val));
    } catch (err) {
      console.error("Failed to save miniboard_on_verify setting:", err);
    }
  };

  // Manually trigger task verification
  const handleVerifyTask = async (taskId: string) => {
    setVerifyingTaskIds((prev) => [...prev, taskId]);
    try {
      const result = await VerifyTask(taskId);
      if (result) {
        setVerificationResults((prev) => ({ ...prev, [taskId]: result }));
      }
      await refreshTasks();
      await refreshAllTasks();
    } catch (err) {
      console.error("Failed to verify task:", err);
    } finally {
      setVerifyingTaskIds((prev) => prev.filter((id) => id !== taskId));
    }
  };

  // Manually trigger on-demand AI explanation for a failed task
  const handleExplainFailure = async (taskId: string) => {
    setDiagnosingTaskIds((prev) => [...prev, taskId]);
    try {
      const explanation = await ExplainTaskFailure(taskId);
      if (explanation) {
        setVerificationResults((prev) => ({
          ...prev,
          [taskId]: {
            ...(prev[taskId] || { taskId, completed: false }),
            failureExplanation: explanation,
          },
        }));
      }
    } catch (err) {
      console.error("Failed to explain task failure:", err);
      alert(`AI Diagnosis error: ${err}`);
    } finally {
      setDiagnosingTaskIds((prev) => prev.filter((id) => id !== taskId));
    }
  };

  // Manual check for updates (used by Settings modal)
  const handleCheckForUpdates = useCallback(async (): Promise<UpdateInfo> => {
    const info = await CheckForUpdates();
    if (info && info.available) {
      setUpdateInfo(info);
      setUpdateBannerDismissed(false);
    }
    return info;
  }, []);

  // Trigger download & installation when the user clicks Update
  const handleInstallUpdate = useCallback(async () => {
    setUpdateError("");
    setUpdateProgress({
      stage: "downloading",
      percent: 0,
      downloaded: 0,
      total: updateInfo?.assetSize || 0,
      message: "Starting update download...",
    });
    setUpdateModalOpen(true);
    setIsUpdating(true);
    try {
      await InstallUpdate();
    } catch (err: any) {
      console.error("Update failed:", err);
      const msg = typeof err === "string" ? err : err?.message || "Failed to install update";
      setUpdateError(msg);
      setUpdateProgress({
        stage: "error",
        percent: 0,
        downloaded: 0,
        total: 0,
        message: "Update failed",
        error: msg,
      });
      setIsUpdating(false);
    }
  }, [updateInfo]);

  if (isMiniboardMode) {
    return (
      <div className="relative w-screen h-screen overflow-hidden bg-slate-900 flex flex-col">
        {toast && (
          <div
            onClick={() => setToast(null)}
            className={`fixed top-10 left-3 right-3 z-50 flex flex-col gap-1 px-3 py-2.5 rounded-xl shadow-2xl backdrop-blur-md border cursor-pointer transition-all duration-300 ${
              toast.status === "completed"
                ? "bg-emerald-950/95 border-emerald-500/80 text-emerald-200"
                : toast.status === "failed"
                ? "bg-rose-950/95 border-rose-500/80 text-rose-200"
                : "bg-slate-800/95 border-slate-600 text-slate-200"
            }`}
          >
            <div className="flex items-center gap-2">
              {toast.status === "completed" ? (
                <CheckCircleIcon className="w-3.5 h-3.5 text-emerald-400" />
              ) : toast.status === "failed" ? (
                <AlertTriangleIcon className="w-3.5 h-3.5 text-rose-400" />
              ) : (
                <ZapIcon className="w-3.5 h-3.5 text-amber-400" />
              )}
              <span className="font-bold text-[11px] leading-snug truncate">{toast.title}</span>
            </div>
            {toast.message && (
              <p className="text-[10px] opacity-80 pl-5 leading-normal line-clamp-2">{toast.message}</p>
            )}
          </div>
        )}
        <Miniboard
          activeProject={activeProject}
          tasks={tasks}
          onVerifyTask={handleVerifyTask}
          onExplainFailure={handleExplainFailure}
          verifyingTaskIds={verifyingTaskIds}
          diagnosingTaskIds={diagnosingTaskIds}
          verificationResults={verificationResults}
          onCreateTask={handleCreateTask}
          onExpand={() => SetMiniboardMode(false)}
          autoOpenOnVerify={autoOpenOnVerify}
          onToggleAutoOpen={handleToggleAutoOpenMiniboard}
          onOpenProjectModal={() => {
            SetMiniboardMode(false);
            setProjectModalOpen(true);
          }}
          onOpenGenerateModal={() => {
            if (!activeProject) {
              setProjectModalOpen(true);
            } else {
              setGenerateModalOpen(true);
            }
          }}
          updateInfo={updateInfo}
          onOpenUpdateModal={() => setUpdateModalOpen(true)}
        />

        {/* Taskman Daily Task Planner Modal (accessible directly in Miniboard mode) */}
        <GenerateTasksModal
          modalOpen={generateModalOpen}
          activeProject={activeProject}
          onClose={() => setGenerateModalOpen(false)}
          onImportTasks={handleImportGeneratedTasks}
          onOpenProjectModal={() => {
            SetMiniboardMode(false);
            setProjectModalOpen(true);
          }}
          onOpenSettings={() => {
            SetMiniboardMode(false);
            setSettingsModalOpen(true);
          }}
        />

        {/* Dedicated Project Modal */}
        <NewProjectModal
          modalOpen={projectModalOpen}
          onClose={() => setProjectModalOpen(false)}
          onOpenProject={handleOpenProject}
        />

        {/* Update Modal (accessible directly in Miniboard mode) */}
        <UpdateModal
          modalOpen={updateModalOpen}
          updateInfo={updateInfo}
          progress={updateProgress}
          isUpdating={isUpdating}
          errorMessage={updateError}
          onClose={() => setUpdateModalOpen(false)}
          onStartUpdate={handleInstallUpdate}
        />
      </div>
    );
  }

  return (
    <div id="App" className="relative h-screen w-screen bg-slate-900 text-white overflow-hidden flex flex-col">
      {/* Custom Window Title Bar (blends seamlessly with slate-900 app background) */}
      <header
        className="w-full h-8 flex items-center justify-between px-3 select-none text-xs bg-slate-900 border-b border-slate-800/80 shrink-0 z-30 wails-drag"
        onDoubleClick={() => WindowToggleMaximise()}
      >
        <div className="flex items-center gap-2 text-slate-400 font-semibold text-[11px] pointer-events-none">
          <div className="w-2.5 h-2.5 rounded-full bg-emerald-500 animate-pulse" />
          <span className="text-white font-extrabold tracking-wider">TOODLE</span>
          {activeProject && (
            <>
              <span className="text-slate-600">/</span>
              <span className="text-emerald-400 font-bold truncate max-w-[200px]">{activeProject.Name}</span>
            </>
          )}
        </div>

        {/* Window Controls & Update Pill */}
        <div className="flex items-center h-full -mr-3 wails-no-drag">
          {updateInfo?.available && (
            <button
              type="button"
              onClick={() => setUpdateModalOpen(true)}
              className="mr-2 inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-emerald-500/15 hover:bg-emerald-500/25 border border-emerald-500/50 text-emerald-300 text-[10px] font-bold transition-all cursor-pointer"
              title={`Devboard v${updateInfo.latestVersion} is available — click to update`}
            >
              <ArrowUpCircleIcon className="w-3 h-3 text-emerald-400" />
              <span>Update v{updateInfo.latestVersion}</span>
            </button>
          )}
          <button
            type="button"
            onClick={() => WindowMinimise()}
            className="h-full px-3.5 flex items-center justify-center text-slate-400 hover:text-white hover:bg-slate-800 transition-colors cursor-pointer"
            title="Minimize"
          >
            <MinusIcon className="w-3.5 h-3.5" />
          </button>
          <button
            type="button"
            onClick={() => WindowToggleMaximise()}
            className="h-full px-3.5 flex items-center justify-center text-slate-400 hover:text-white hover:bg-slate-800 transition-colors cursor-pointer"
            title="Maximize / Restore"
          >
            <SquareIcon className="w-3 h-3" />
          </button>
          <button
            type="button"
            onClick={() => Quit()}
            className="h-full px-3.5 flex items-center justify-center text-slate-400 hover:text-white hover:bg-rose-600 transition-colors cursor-pointer"
            title="Close"
          >
            <XIcon className="w-3.5 h-3.5" />
          </button>
        </div>
      </header>

      {/* Main App Body */}
      <div className="relative flex-1 w-full overflow-hidden">
        {/* Toast Notification Banner (Milestone 15) */}
        {toast && (
          <div
            onClick={() => setToast(null)}
            className={`fixed top-4 right-6 z-50 flex flex-col gap-1 max-w-sm px-4 py-3 rounded-2xl shadow-2xl backdrop-blur-md border cursor-pointer transition-all duration-300 animate-slide-in ${
              toast.status === "completed"
                ? "bg-emerald-950/95 border-emerald-500/80 text-emerald-200 shadow-emerald-950/50"
                : toast.status === "failed"
                ? "bg-rose-950/95 border-rose-500/80 text-rose-200 shadow-rose-950/50"
                : "bg-slate-800/95 border-slate-600 text-slate-200 shadow-slate-950/50"
            }`}
          >
            <div className="flex items-center gap-2">
              {toast.status === "completed" ? (
                <CheckCircleIcon className="w-4 h-4 text-emerald-400" />
              ) : toast.status === "failed" ? (
                <AlertTriangleIcon className="w-4 h-4 text-rose-400" />
              ) : (
                <ZapIcon className="w-4 h-4 text-amber-400" />
              )}
              <span className="font-bold text-xs leading-snug">{toast.title}</span>
            </div>
            {toast.message && (
              <p className="text-[11px] opacity-80 pl-5 leading-normal">{toast.message}</p>
            )}
          </div>
        )}

        {/* Animated Sidebar */}
        <Sidebar
          isOpen={isSidebarOpen}
          onToggle={() => setIsSidebarOpen((prev) => !prev)}
          projects={projects}
          activeProject={activeProject}
          currentPage={currentPage}
          onNavigate={setCurrentPage}
          onSelectProject={handleSelectProject}
          onOpenProjectModal={() => setProjectModalOpen(true)}
          onOpenSettings={() => setSettingsModalOpen(true)}
        />

        {/* Main Viewport */}
        <Viewport
          isSidebarOpen={isSidebarOpen}
          currentPage={currentPage}
          tasks={tasks}
          allTasks={allTasks}
          projects={projects}
          activeProject={activeProject}
          onSelectProject={handleSelectProject}
          onVerifyTask={handleVerifyTask}
          onExplainFailure={handleExplainFailure}
          verifyingTaskIds={verifyingTaskIds}
          diagnosingTaskIds={diagnosingTaskIds}
          verificationResults={verificationResults}
          onOpenNewTaskModal={() => {
            if (!activeProject) {
              setProjectModalOpen(true);
            } else {
              setTaskModalOpen(true);
            }
          }}
          onOpenGenerateModal={() => {
            if (!activeProject) {
              setProjectModalOpen(true);
            } else {
              setGenerateModalOpen(true);
            }
          }}
          onToggleMiniboard={() => ToggleMiniboard()}
          onOpenProjectModal={() => setProjectModalOpen(true)}
        />

        {/* Dedicated Project Modal */}
        <NewProjectModal
          modalOpen={projectModalOpen}
          onClose={() => setProjectModalOpen(false)}
          onOpenProject={handleOpenProject}
        />

        {/* Dedicated Task Modal */}
        <NewTaskModal
          modalOpen={taskModalOpen}
          activeProject={activeProject}
          onClose={() => setTaskModalOpen(false)}
          onCreateTask={handleCreateTask}
        />

        {/* AI Daily Task Planner Modal (Milestone 16) */}
        <GenerateTasksModal
          modalOpen={generateModalOpen}
          activeProject={activeProject}
          onClose={() => setGenerateModalOpen(false)}
          onImportTasks={handleImportGeneratedTasks}
          onOpenProjectModal={() => setProjectModalOpen(true)}
          onOpenSettings={() => setSettingsModalOpen(true)}
        />

        {/* Settings Modal (Milestone 13) */}
        <SettingsModal
          modalOpen={settingsModalOpen}
          appVersion={appVersion}
          updateInfo={updateInfo}
          onCheckForUpdates={handleCheckForUpdates}
          onOpenUpdateModal={() => {
            setSettingsModalOpen(false);
            setUpdateModalOpen(true);
          }}
          onClose={() => setSettingsModalOpen(false)}
          onSettingsSaved={() => {
            console.log("Settings updated successfully");
          }}
        />

        {/* Floating Update Available Notification Banner */}
        {updateInfo?.available && !updateBannerDismissed && !updateModalOpen && (
          <div className="fixed bottom-5 right-5 z-40 flex items-center gap-3 px-4 py-3 rounded-2xl bg-slate-800/95 border border-emerald-500/60 shadow-2xl shadow-emerald-950/50 backdrop-blur-md max-w-sm">
            <div className="w-8 h-8 rounded-xl bg-emerald-500/15 border border-emerald-500/40 flex items-center justify-center text-emerald-400 shrink-0">
              <ArrowUpCircleIcon className="w-4 h-4" />
            </div>
            <div className="flex flex-col min-w-0 flex-1">
              <span className="text-xs font-bold text-white leading-tight">
                Devboard v{updateInfo.latestVersion} available
              </span>
              <span className="text-[11px] text-slate-400 truncate mt-0.5">
                Current version: v{updateInfo.currentVersion}
              </span>
            </div>
            <div className="flex items-center gap-1.5 shrink-0">
              <button
                type="button"
                onClick={handleInstallUpdate}
                className="inline-flex items-center gap-1 px-2.5 py-1.5 bg-emerald-500 hover:bg-emerald-400 text-slate-950 text-[11px] font-bold rounded-xl transition-colors cursor-pointer shadow-sm"
              >
                <DownloadIcon className="w-3 h-3" />
                <span>Update</span>
              </button>
              <button
                type="button"
                onClick={() => setUpdateModalOpen(true)}
                className="px-2 py-1.5 bg-slate-700/80 hover:bg-slate-700 text-slate-200 text-[11px] font-semibold rounded-xl transition-colors cursor-pointer"
                title="View release notes"
              >
                Notes
              </button>
              <button
                type="button"
                onClick={() => setUpdateBannerDismissed(true)}
                className="p-1 text-slate-400 hover:text-white rounded-lg hover:bg-slate-700/70 transition-colors cursor-pointer"
                title="Dismiss"
              >
                <XIcon className="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        )}

        {/* Update Modal */}
        <UpdateModal
          modalOpen={updateModalOpen}
          updateInfo={updateInfo}
          progress={updateProgress}
          isUpdating={isUpdating}
          errorMessage={updateError}
          onClose={() => setUpdateModalOpen(false)}
          onStartUpdate={handleInstallUpdate}
        />
      </div>
    </div>
  );
}

export default App;
