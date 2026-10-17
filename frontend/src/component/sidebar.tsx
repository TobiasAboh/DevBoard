import { useState } from "react"

interface SidebarProps {
  isOpen?: boolean;
  onToggle?: () => void;
}

export default function Sidebar({ isOpen: propIsOpen, onToggle }: SidebarProps) {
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
    <div className="flex flex-col absolute top-3 bottom-3 left-0 w-76 pl-2 gap-3 pointer-events-none">
      <div className="w-full flex justify-between items-center px-2 py-1 h-[5%] min-h-[38px] bg-red-400 rounded-2xl pointer-events-auto shadow-md">
        <h1 className="font-bold text-black text-white">DEVBOARD</h1>
        <button className="bg-black text-white px-2 py-1 text-sm rounded-lg hover:bg-gray-800 transition-colors" onClick={handleOpen}>
          nav
        </button>
      </div>
      <div className={`relative flex flex-col bg-opacity-50 bg-slate-800 w-full h-[50%] rounded-2xl shadow-md ${isOpen ? 'animate-sidebar-in pointer-events-auto' : 'animate-sidebar-out pointer-events-none'
        }`}>

      </div>
      <div className={`flex items-center gap-2 p-1 w-full h-[8%] min-h-[48px] bg-slate-1200 bg-opacity-50 border shadow-md rounded-2xl shadow-md ${isOpen ? 'animate-profile-in pointer-events-auto' : 'animate-profile-out pointer-events-none'
        }`}>
        <div className="w-10 h-10 rounded-full bg-gray-300"></div>
        <span className="font-medium text-white">Tobias Aboh</span>
      </div>
    </div>
  )
}
