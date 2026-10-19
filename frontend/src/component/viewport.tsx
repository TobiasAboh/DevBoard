import Overview from "../pages/overview";



interface ViewportProps {
  isSidebarOpen?: boolean;
}

export default function Viewport({ isSidebarOpen = true }: ViewportProps) {
  return (
    <div
      className={`flex flex-col z-0 absolute border border-slate-600 top-16 bottom-3 right-3 bg-slate-900 rounded-2xl transition-all duration-500 ease-[cubic-bezier(0.16,1,0.3,1)] overflow-y-auto overflow-x-hidden ${
        isSidebarOpen ? 'left-80' : 'left-3'
      }`}
    >
      <Overview />
    </div>
  )
}
