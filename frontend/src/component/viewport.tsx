


interface ViewportProps {
  isSidebarOpen?: boolean;
}

export default function Viewport({ isSidebarOpen = true }: ViewportProps) {
  return (
    <div
      className={`flex flex-col z-0 justify-center items-center absolute border border-slate-600 top-16 bottom-3 right-3 bg-slate-900 rounded-2xl transition-all duration-500 ease-[cubic-bezier(0.16,1,0.3,1)] ${isSidebarOpen ? 'left-80' : 'left-3'
        }`}
    >
      <h1 className="relative text-3xl font-bold mb-4">Your projects will appear here</h1>
      {/* <p className="relative text-slate-200">Start editing <code className="text-sky-300">App.tsx</code> to build your application.</p> */}
    </div>
  )
}
