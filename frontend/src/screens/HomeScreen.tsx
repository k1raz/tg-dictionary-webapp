import { ArrowRight, BookOpen, Calendar, ChevronRight, Info, Search } from "lucide-react";
import { EXERCISE_MODES } from "../data/mockData";
import { useExerciseSlider } from "../hooks/useExerciseSlider";
import type { ExerciseModeId, Tab, WordEntry } from "../types";

interface HomeScreenProps {
  words: WordEntry[];
  dueReviewsCount: number;
  searchQuery: string;
  setSearchQuery: (value: string) => void;
  setSelectedWord: (word: WordEntry) => void;
  setCurrentTab: (tab: Tab) => void;
  startReviewSession: () => void;
  handleSearch: () => void;
  openExamBuilder: (targetMode: ExerciseModeId) => void;
}

export function HomeScreen({
  words,
  dueReviewsCount,
  searchQuery,
  setSearchQuery,
  setSelectedWord,
  setCurrentTab,
  startReviewSession,
  handleSearch,
  openExamBuilder,
}: HomeScreenProps) {
  const slider = useExerciseSlider(EXERCISE_MODES.length);

  return (
    <div className="space-y-6 animate-fade-in">
      <div>
        <div className="grid grid-cols-2 gap-2">
          <button
            onClick={() => setCurrentTab("dictionary")}
            className="text-left bg-white p-3 rounded-xl border border-slate-100 hover:border-sky-200 transition-all cursor-pointer shadow-xs"
          >
            <span className="text-[10px] text-slate-400 uppercase font-semibold block">Мой Словарь</span>
            <div className="flex items-center justify-between mt-1">
              <span className="text-2xl font-bold text-slate-800">{words.length}</span>
              <BookOpen size={18} className="text-sky-500" />
            </div>
          </button>

          <button
            onClick={startReviewSession}
            className={`text-left p-3 rounded-xl border transition-all cursor-pointer shadow-xs ${
              dueReviewsCount > 0 ? "bg-amber-50/50 border-amber-100 hover:border-amber-300" : "bg-white border-slate-100 hover:border-sky-200"
            }`}
          >
            <span className="text-[10px] text-slate-400 uppercase font-semibold block">Повторение</span>
            <div className="flex items-center justify-between mt-1">
              <span className={`text-2xl font-bold ${dueReviewsCount > 0 ? "text-amber-600" : "text-slate-800"}`}>
                {dueReviewsCount}
              </span>
              <Calendar size={18} className={dueReviewsCount > 0 ? "text-amber-500" : "text-slate-400"} />
            </div>
          </button>
        </div>
      </div>

      <div className="space-y-3">
        <h3 className="text-xs uppercase font-bold text-slate-400 tracking-wider">Выбор упражнения</h3>

        <div
          ref={slider.sliderRef}
          onMouseDown={slider.handleMouseDown}
          onMouseMove={slider.handleMouseMove}
          onMouseUp={slider.handleMouseUpOrLeave}
          onMouseLeave={slider.handleMouseUpOrLeave}
          onTouchStart={slider.handleTouchStart}
          onTouchMove={slider.handleTouchMove}
          onTouchEnd={slider.handleTouchEnd}
          className="flex overflow-x-auto scrollbar-none snap-x snap-mandatory gap-4 py-2 px-1 cursor-grab active:cursor-grabbing"
          style={{ scrollSnapType: "x mandatory", scrollbarWidth: "none" }}
        >
          {EXERCISE_MODES.map((mode, index) => (
              <button
                key={mode.id}
                onClick={() => {
                  slider.selectSlide(index);
                  openExamBuilder(mode.id);
                }}
                className="text-left flex-shrink-0 w-[75%] snap-center rounded-2xl transition-all duration-300 ease-out border border-transparent overflow-hidden p-3 flex items-center gap-3 bg-white shadow-none opacity-100"
                style={{ height: "120px" }}
              >
                <div className="relative shrink-0 scale-75 -mx-3">
                  {mode.illustration}
                </div>

                <div className="min-w-0 text-left">
                  <h4 className="font-extrabold text-slate-800 text-sm">{mode.title}</h4>
                  <p className="text-[11px] text-slate-400 font-medium leading-tight mt-1 line-clamp-2">{mode.description}</p>
                </div>
              </button>
          ))}
        </div>
      </div>

      <form
        onSubmit={(event) => {
          event.preventDefault();
          handleSearch();
          setCurrentTab("search");
        }}
        className="relative"
      >
        <input
          type="text"
          placeholder="Умный поиск (например: 'перенести встречу')"
          value={searchQuery}
          onChange={(event) => setSearchQuery(event.target.value)}
          className="w-full bg-white pl-10 pr-10 py-3 rounded-xl border border-slate-200 focus:outline-none focus:border-sky-400 text-xs shadow-xs transition-all placeholder-slate-400"
        />
        <Search className="absolute left-3.5 top-3.5 text-slate-400" size={16} />
        <button type="submit" className="absolute right-2.5 top-2.5 bg-sky-500 text-white p-1 rounded-lg hover:bg-sky-600 transition-colors">
          <ArrowRight size={14} />
        </button>
      </form>

      <div>
        <div className="flex items-center justify-between mb-2">
          <h3 className="text-xs uppercase font-bold text-slate-400 tracking-wider">Последние карточки</h3>
          <button onClick={() => setCurrentTab("dictionary")} className="text-xs text-sky-500 hover:underline flex items-center">
            Все слова <ChevronRight size={12} />
          </button>
        </div>

        <div className="space-y-2">
          {words.slice(0, 3).map((word) => (
            <button
              key={word.id}
              onClick={() => {
                setSelectedWord(word);
                setCurrentTab("dictionary");
              }}
              className="w-full text-left bg-white p-3.5 rounded-xl border border-slate-100 hover:border-sky-100 transition-all cursor-pointer shadow-xs flex items-center justify-between"
            >
              <div>
                <div className="flex items-center space-x-2">
                  <span className="font-semibold text-slate-800 text-sm">{word.word}</span>
                  {word.level && <span className="text-[9px] bg-slate-100 text-slate-600 font-bold px-1 rounded">{word.level}</span>}
                  {word.status === "enriching" && (
                    <span className="text-[9px] bg-amber-50 text-amber-600 px-1.5 py-0.5 rounded-full flex items-center space-x-1 font-semibold">
                      <span className="w-1 h-1 bg-amber-500 rounded-full" />
                      <span>AI дозаполняет</span>
                    </span>
                  )}
                </div>
                <span className="text-xs text-slate-400 line-clamp-1 mt-0.5">{word.translation || "Ожидает автоматический перевод..."}</span>
              </div>
              <ChevronRight size={14} className="text-slate-300" />
            </button>
          ))}
        </div>
      </div>
    </div>
  );
}
