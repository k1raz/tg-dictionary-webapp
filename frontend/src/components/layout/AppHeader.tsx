import { Flame, User } from "lucide-react";
import type { Tab } from "../../types";

interface AppHeaderProps {
  setCurrentTab: (tab: Tab) => void;
  openProfile: () => void;
  userPhotoUrl?: string;
  activeDays: number;
  onStreakClick: () => void;
}

export function AppHeader({ setCurrentTab, openProfile, userPhotoUrl, activeDays, onStreakClick }: AppHeaderProps) {
  return (
    <header className="sticky top-0 z-40 bg-white border-b border-slate-100 px-4 py-3 flex items-center justify-between">
      <button className="flex items-center space-x-2 cursor-pointer text-left" onClick={() => setCurrentTab("home")}>
        <div className="w-8 h-8 rounded-lg bg-sky-500 flex items-center justify-center text-white font-bold text-lg">
          E
        </div>
        <span className="font-semibold text-lg tracking-tight">
          dictionary<span className="text-sky-500 font-bold">.tg</span>
        </span>
      </button>

      <div className="flex items-center space-x-2.5">
        <button
          type="button"
          onClick={onStreakClick}
          className="flex items-center gap-1.5 rounded-full border border-sky-100 bg-sky-50 px-2.5 py-1 text-sky-600 shadow-2xs transition-transform active:scale-95"
          title="Активные дни"
        >
          <Flame size={14} className="fill-sky-400 text-sky-500" />
          <span className="text-xs font-black leading-none">{activeDays}</span>
        </button>

        <button
          onClick={openProfile}
          className="w-8 h-8 rounded-full bg-sky-50 hover:bg-sky-100 text-sky-600 border border-sky-100/50 flex items-center justify-center transition-all duration-300 active:scale-90 overflow-hidden"
          title="Личный профиль"
        >
          {userPhotoUrl ? (
            <img src={userPhotoUrl} alt="Telegram profile" className="h-full w-full object-cover" referrerPolicy="no-referrer" />
          ) : (
            <User size={16} />
          )}
        </button>
      </div>
    </header>
  );
}
