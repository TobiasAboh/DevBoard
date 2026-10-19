



export default function Overview() {
  return (
    <div className="flex flex-col items-center w-full min-h-full p-4 sm:p-8">
      <div className="w-full w-full mt-4 sm:mt-10">
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-6 w-[80%]">
          {/* Card 1: Open tasks */}
          <div className="flex flex-col justify-between p-5 border border-slate-700 bg-slate-800 rounded-xl shadow-md min-w-0 min-h-[140px]">
            <p className="font-semibold text-gray-300 text-sm sm:text-base">Open tasks</p>
            <h1 className="font-bold text-3xl sm:text-4xl text-white my-2">07</h1>
            <p className="text-xs sm:text-sm text-gray-400">Across 2 projects</p>
          </div>

          {/* Card 2: Completed today */}
          <div className="flex flex-col justify-between p-5 border border-slate-700 bg-slate-800 rounded-xl shadow-md min-w-0 min-h-[140px]">
            <p className="font-semibold text-gray-300 text-sm sm:text-base">Completed today</p>
            <h1 className="font-bold text-3xl sm:text-4xl text-white my-2">05</h1>
            <p className="text-xs sm:text-sm text-gray-400">
              <span className="text-green-500 font-medium">2 more</span> than yesterday
            </p>
          </div>

          {/* Card 3: Placeholder */}
          <div className="flex flex-col justify-between p-5 border border-slate-700 bg-slate-800 rounded-xl shadow-md min-w-0 min-h-[140px]">
            <p className="font-semibold text-gray-300 text-sm sm:text-base">Current streak</p>
            <h1 className="font-bold text-3xl sm:text-4xl text-white my-2">5 days</h1>
            <p className="text-xs sm:text-sm text-gray-400">
              You're building momentum
            </p>
          </div>
        </div>

        {/*bento grid*/}
        <div className="grid sm:grid-cols-1 md:grid-cols-3 mt-5 gap-4 sm:gap-6 w-full">
          <div className="flex flex-col justify-start items-center rounded-xl bg-slate-800 h-120 min-h-[150px] col-span-2">
            <div className="flex justify-between items-center px-5 mt-5 w-full">
              <h1 className="font-bold text-2xl">Your tasks</h1>
              <p className="text-gray-400">View all</p>
            </div>
            <div className="flex justify-evenly items-center p-1 gap-2 w-[50%] bg-slate-700 h-10 rounded-xl self-start ml-3 mt-3">
              <div className="bg-slate-900 w-full rounded-md">All</div>
              <div className="bg-slate-900 w-full rounded-md">In progress</div>
            </div>
            <div className="flex w-full h-full justify-center items-center">
              <h1>No Tasks Yet</h1>
            </div>
          </div>
          <div className="flex flex-col bg-slate-700 col-span-1">

          </div>
        </div>

      </div>
    </div>
  );
}
