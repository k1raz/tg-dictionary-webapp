import { BookOpen, Calendar, Layers, PlusCircle, Search } from "lucide-react";
import type { Tab } from "../../types";

interface BottomNavigationProps {
  currentTab: Tab;
  dueReviewsCount: number;
  setCurrentTab: (tab: Tab) => void;
  clearSelectedWord: () => void;
  startReviewSession: () => void;
}

const navButtonClass = (isActive: boolean) =>
  `relative flex flex-col items-center py-2 px-3.5 rounded-full transition-all duration-300 ease-out active:scale-90 ${
    isActive ? "text-sky-600 bg-sky-500/10" : "text-slate-500 hover:text-slate-800"
  }`;

export function BottomNavigation({ currentTab, dueReviewsCount, setCurrentTab, clearSelectedWord, startReviewSession }: BottomNavigationProps) {
  return (
    <footer className="fixed tg-bottom-nav left-4 right-4 z-40 max-w-md mx-auto">
      <div className="bg-white/95 border border-slate-200/60 backdrop-blur-2xl px-3 py-2 rounded-[28px] shadow-sm flex items-center justify-between">
        <button onClick={() => setCurrentTab("home")} className={navButtonClass(currentTab === "home")}>
          <Layers size={19} className={`transition-transform duration-300 ${currentTab === "home" ? "scale-105" : ""}`} />
          <span className="text-[9px] font-bold mt-1 tracking-wide">Главная</span>
        </button>

        <button onClick={() => setCurrentTab("dictionary")} className={navButtonClass(currentTab === "dictionary")}>
          <BookOpen size={19} className={`transition-transform duration-300 ${currentTab === "dictionary" ? "scale-105" : ""}`} />
          <span className="text-[9px] font-bold mt-1 tracking-wide">Словарь</span>
        </button>

        <button
          onClick={() => {
            clearSelectedWord();
            setCurrentTab("add");
          }}
          className={navButtonClass(currentTab === "add")}
        >
          <PlusCircle size={19} className={`transition-transform duration-300 ${currentTab === "add" ? "scale-105" : ""}`} />
          <span className="text-[9px] font-bold mt-1 tracking-wide">Добавить</span>
        </button>

        <button onClick={() => setCurrentTab("search")} className={navButtonClass(currentTab === "search")}>
          <Search size={19} className={`transition-transform duration-300 ${currentTab === "search" ? "scale-105" : ""}`} />
          <span className="text-[9px] font-bold mt-1 tracking-wide">Поиск</span>
        </button>

        <button onClick={startReviewSession} className={navButtonClass(currentTab === "review")}>
          <div className="relative">
            <Calendar size={19} className={`transition-transform duration-300 ${currentTab === "review" ? "scale-105" : ""}`} />
            {dueReviewsCount > 0 && <span className="absolute -top-0.5 -right-1 w-2 h-2 bg-amber-500 rounded-full" />}
          </div>
          <span className="text-[9px] font-bold mt-1 tracking-wide">Повторить</span>
        </button>
      </div>
    </footer>
  );
}
