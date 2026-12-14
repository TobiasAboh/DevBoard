import { useState } from "react";
import { SidebarProps } from "../types";
import {
  ClipboardListIcon,
  FolderOpenIcon,
  LayoutDashboardIcon,
  PlusIcon,
  SettingsIcon,
} from "./icons";

export default function Sidebar({
  isOpen: propIsOpen,
  onToggle,
  projects = [],
  activeProject,
  currentPage = "overview",
  onNavigate,
  onSelectProject,
  onOpenProjectModal,
  onOpenSettings,
}: SidebarProps) {
  const [internalIsOpen, setInternalIsOpen] = useState(true);
  const isOpen = propIsOpen !== undefined ? propIsOpen : internalIsOpen;

  function handleOpen() {
    if (onToggle) {
      onToggle();
    } else {
      setInternalIsOpen(!internalIsOpen);
    }
  }

  return (
    <div className="flex flex-col absolute top-3 bottom-3 left-0 w-76 pl-2 gap-3 pointer-events-none z-20">
      {/* Top Header / Brand Bar */}
      <div className="w-full flex justify-between items-center px-3 py-1.5 min-h-[42px] bg-slate-800 border border-slate-700 rounded-2xl pointer-events-auto shadow-xl">
        <div className="flex items-center gap-2">
          <div className="w-2.5 h-2.5 rounded-full bg-emerald-500 animate-pulse" />
          <h1 className="font-extrabold text-sm tracking-wider text-white">DEVBOARD</h1>
        </div>
        <button
          className="bg-slate-700 hover:bg-slate-600 text-slate-200 px-2.5 py-1 text-xs font-semibold rounded-xl transition-colors border border-slate-600"
          onClick={handleOpen}
        >
          {isOpen ? "close" : "menu"}
        </button>
      </div>

      {/* Main Sidebar Panel */}
      <div
        className={`relative flex flex-col justify-between bg-slate-800 border border-slate-700 w-full flex-1 rounded-2xl shadow-2xl overflow-hidden ${
          isOpen ? "animate-sidebar-in pointer-events-auto" : "animate-sidebar-out pointer-events-none"
        }`}
      >
        <div className="flex flex-col p-3 gap-4 h-full overflow-y-auto no-scrollbar">
          {/* Navigation Section */}
          <div>
            <div className="text-[10px] font-bold uppercase tracking-wider text-slate-300 px-2 mb-1.5">
              Navigation
            </div>
            <nav className="flex flex-col gap-1.5">
              <button
                type="button"
                onClick={() => onNavigate?.("overview")}
                className={`flex items-center gap-2.5 w-full px-3 py-2 text-xs font-semibold rounded-xl border transition-all ${
                  currentPage === "overview"
                    ? "bg-slate-700 text-white border-slate-600 shadow-sm"
                    : "text-slate-300 hover:bg-slate-700/50 hover:text-white border-transparent"
                }`}
              >
                <LayoutDashboardIcon className="w-4 h-4 text-slate-300" />
                <span>Overview</span>
              </button>
              <button
                type="button"
                onClick={() => onNavigate?.("tasks")}
                className={`flex items-center gap-2.5 w-full px-3 py-2 text-xs font-semibold rounded-xl border transition-all ${
                  currentPage === "tasks"
                    ? "bg-slate-700 text-white border-slate-600 shadow-sm"
                    : "text-slate-300 hover:bg-slate-700/50 hover:text-white border-transparent"
                }`}
              >
                <ClipboardListIcon className="w-4 h-4 text-slate-300" />
                <span>Tasks & Verification</span>
              </button>
            </nav>
          </div>

          {/* Projects Section */}
          <div className="flex flex-col flex-1 min-h-[160px]">
            <div className="flex justify-between items-center px-2 mb-1.5">
              <span className="text-[10px] font-bold uppercase tracking-wider text-slate-300">
                Projects ({projects.length})
              </span>
              {onOpenProjectModal && (
                <button
                  type="button"
                  onClick={onOpenProjectModal}
                  className="w-5 h-5 flex items-center justify-center rounded-lg bg-slate-700 hover:bg-slate-600 text-slate-200 transition-colors"
                  title="Open Project Folder"
                >
                  <PlusIcon className="w-3.5 h-3.5" />
                </button>
              )}
            </div>

            <div className="flex flex-col gap-1.5 overflow-y-auto no-scrollbar flex-1 max-h-56 pr-0.5">
              {projects.length === 0 ? (
                <div className="flex flex-col items-center justify-center py-6 px-2 text-center bg-slate-900/60 border border-dashed border-slate-700 rounded-xl">
                  <FolderOpenIcon className="w-6 h-6 text-slate-400 mb-1.5" />
                  <p className="text-xs text-slate-400 mb-2">No projects opened</p>
                  {onOpenProjectModal && (
                    <button
                      type="button"
                      onClick={onOpenProjectModal}
                      className="text-[11px] font-semibold text-emerald-400 hover:text-emerald-300 hover:underline"
                    >
                      + Open Folder
                    </button>
                  )}
                </div>
              ) : (
                projects.map((proj) => {
                  const isActive = activeProject?.ID === proj.ID;
                  return (
                    <button
                      key={proj.ID}
                      type="button"
                      onClick={() => onSelectProject?.(proj)}
                      className={`flex flex-col text-left px-3 py-2.5 rounded-xl border transition-all ${
                        isActive
                          ? "bg-slate-900 border-emerald-500 shadow-md ring-1 ring-emerald-500/20 text-white"
                          : "bg-slate-900/60 hover:bg-slate-700/50 border-slate-700/80 hover:border-slate-500 text-slate-200"
                      }`}
                    >
                      <div className="flex items-center justify-between gap-1 w-full">
                        <span className="text-xs font-bold truncate text-white">
                          {proj.Name || "Untitled Project"}
                        </span>
                        {isActive && (
                          <span className="w-2 h-2 rounded-full bg-emerald-400 shadow-sm shadow-emerald-400/50" />
                        )}
                      </div>
                      <span className="text-[10px] text-slate-400 truncate mt-0.5" title={proj.RootPath}>
                        {proj.RootPath}
                      </span>
                    </button>
                  );
                })
              )}
            </div>
          </div>
        </div>
      </div>

      {/* User Profile Footer */}
      <div
        className={`flex items-center justify-between p-2 w-full min-h-[52px] bg-slate-800 border border-slate-700 rounded-2xl shadow-2xl ${
          isOpen ? "animate-profile-in pointer-events-auto" : "animate-profile-out pointer-events-none"
        }`}
      >
        <div className="flex items-center gap-2.5 overflow-hidden">
          <div className="w-8 h-8 rounded-full bg-gradient-to-tr from-slate-600 to-slate-400 flex items-center justify-center font-bold text-xs text-slate-900 shadow-inner shrink-0">
            DB
          </div>
          <div className="flex flex-col overflow-hidden">
            <span className="font-semibold text-xs text-white truncate">Local Workspace</span>
            <span className="text-[10px] text-emerald-400 font-medium truncate">Devboard Core Active</span>
          </div>
        </div>

        {onOpenSettings && (
          <button
            type="button"
            onClick={onOpenSettings}
            className="w-8 h-8 rounded-xl bg-slate-700/60 hover:bg-slate-700 text-slate-300 hover:text-white flex items-center justify-center transition-colors shrink-0 border border-slate-600/60"
            title="Open Settings"
          >
            <SettingsIcon className="w-4 h-4" />
          </button>
        )}
      </div>
    </div>
  );
}
