import Overview from "../pages/overview";
import { Task } from "../types";



interface ViewportProps {
  isSidebarOpen?: boolean;
  tasks: Task[];
}

export default function Viewport({ isSidebarOpen = true, tasks }: ViewportProps) {
  return (
    <div
      className={`flex flex-col z-0 absolute border border-slate-600 top-16 bottom-3 right-3 bg-slate-900 rounded-2xl transition-all duration-500 ease-[cubic-bezier(0.16,1,0.3,1)] overflow-y-auto overflow-x-hidden no-scrollbar ${isSidebarOpen ? 'left-80' : 'left-3'
        }`}
    >
      <Overview tasks={tasks} />
    </div>
  )
}
