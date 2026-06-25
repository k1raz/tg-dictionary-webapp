import { Heart, Info, Search } from "lucide-react";
import { useState } from "react";
import type { SearchMode, SearchResult, Tab, WordEntry } from "../types";

interface SearchScreenProps {
  searchQuery: string;
  setSearchQuery: (value: string) => void;
  searchMode: SearchMode;
  setSearchMode: (mode: SearchMode) => void;
  searched: boolean;
  searchResults: SearchResult[];
  handleSearch: () => void;
  handleLikeGlobalResult: (item: SearchResult) => void;
  setSelectedWord: (word: WordEntry) => void;
  setCurrentTab: (tab: Tab) => void;
  setPrefilledWord: (word: string) => void;
}

export function SearchScreen({
  searchQuery,
  setSearchQuery,
  searchMode,
  setSearchMode,
  searched,
  searchResults,
  handleSearch,
  handleLikeGlobalResult,
  setSelectedWord,
  setCurrentTab,
  setPrefilledWord,
}: SearchScreenProps) {
  const [expandedGlobalId, setExpandedGlobalId] = useState<string | null>(null);

  return (
    <div className="space-y-4 animate-fade-in">
      <div>
        <h2 className="text-xl font-bold">Умный поиск (Mixed Mode)</h2>
        <p className="text-xs text-slate-500">Векторный pgvector-поиск по личному словарю и глобальному каталогу</p>
      </div>

      <form
        onSubmit={(event) => {
          event.preventDefault();
          handleSearch();
        }}
        className="space-y-3"
      >
        <div className="relative">
          <input
            type="text"
            placeholder="Поиск по тексту или семантике..."
            value={searchQuery}
            onChange={(event) => setSearchQuery(event.target.value)}
            className="w-full bg-white pl-10 pr-10 py-3 rounded-xl border border-slate-200 focus:outline-none focus:border-sky-400 text-xs shadow-xs transition-all placeholder-slate-400"
          />
          <Search className="absolute left-3.5 top-3.5 text-slate-400" size={16} />
        </div>

        <div className="flex bg-slate-100 p-1 rounded-xl">
          <button type="button" onClick={() => setSearchMode("mixed")} className={`flex-1 text-[11px] py-1 rounded-md font-semibold transition-all ${searchMode === "mixed" ? "bg-white shadow-xs text-slate-800" : "text-slate-500"}`}>
            Все результаты
          </button>
          <button type="button" onClick={() => setSearchMode("user_only")} className={`flex-1 text-[11px] py-1 rounded-md font-semibold transition-all ${searchMode === "user_only" ? "bg-white shadow-xs text-slate-800" : "text-slate-500"}`}>
            Мой словарь
          </button>
          <button type="button" onClick={() => setSearchMode("global_only")} className={`flex-1 text-[11px] py-1 rounded-md font-semibold transition-all ${searchMode === "global_only" ? "bg-white shadow-xs text-slate-800" : "text-slate-500"}`}>
            Общая база (Lexical)
          </button>
        </div>

        <button type="submit" className="w-full bg-sky-500 hover:bg-sky-600 text-white font-semibold text-xs py-2.5 rounded-xl transition-colors">
          Поиск
        </button>
      </form>

      {searched && (
        <div className="space-y-3">
          <h3 className="text-[10px] uppercase font-bold text-slate-400 tracking-wider">Результаты поиска ({searchResults.length})</h3>

          {searchResults.length === 0 ? (
            <div className="bg-white p-6 rounded-2xl border border-slate-100 text-center space-y-3 shadow-xs">
              <p className="text-xs text-slate-500">Ничего не найдено.</p>
              {/*<button*/}
              {/*  onClick={() => {*/}
              {/*    setPrefilledWord(searchQuery);*/}
              {/*    setCurrentTab("add");*/}
              {/*  }}*/}
              {/*  className="bg-sky-500 text-white text-xs px-4 py-2 rounded-xl"*/}
              {/*>*/}
              {/*  Добавить "{searchQuery}" как новое слово*/}
              {/*</button>*/}
            </div>
          ) : (
            searchResults.map((item) => {
              const isGlobal = item.source === "global";
              const isExpanded = expandedGlobalId === item.id;

              return (
              <div key={`${item.source}-${item.id}`} className="bg-white p-4 rounded-xl border border-slate-100 shadow-xs space-y-3">
                <div className="flex items-start justify-between">
                  <div className="min-w-0">
                    <div className="flex items-center space-x-2">
                      <span className="font-semibold text-slate-800 text-sm">{item.word}</span>
                      <span className={`text-[9px] font-bold px-1.5 py-0.5 rounded-full ${item.source === "personal" ? "bg-sky-50 text-sky-700" : "bg-slate-100 text-slate-600"}`}>
                        {item.source === "personal" ? "Мой словарь" : "Общая база"}
                      </span>
                    </div>
                    <span className="text-xs font-semibold text-slate-600 block mt-1">
                      {item.translation || <span className="italic text-slate-300">Ожидает перевод...</span>}
                    </span>
                  </div>
                  <div className="flex items-center gap-1 shrink-0">
                    {isGlobal && (
                      <>
                        <button
                          type="button"
                          onClick={() => handleLikeGlobalResult(item)}
                          className="w-8 h-8 rounded-lg bg-rose-50 hover:bg-rose-100 text-rose-500 flex items-center justify-center transition-colors"
                          aria-label={`Понравилось: ${item.word}`}
                          title="Понравилось"
                        >
                          <Heart size={15} />
                        </button>
                        <button
                          type="button"
                          onClick={() => setExpandedGlobalId((current) => (current === item.id ? null : item.id))}
                          className={`w-8 h-8 rounded-lg flex items-center justify-center transition-colors ${
                            isExpanded ? "bg-sky-100 text-sky-600" : "bg-slate-50 hover:bg-slate-100 text-slate-500"
                          }`}
                          aria-label={`Информация: ${item.word}`}
                          title="Информация"
                        >
                          <Info size={15} />
                        </button>
                      </>
                    )}
                    <span className="text-[10px] text-slate-400 font-medium whitespace-nowrap">{(item.score * 100).toFixed(0)}%</span>
                  </div>
                </div>

                {!isGlobal && item.explanation && <p className="text-xs text-slate-500 italic leading-relaxed">{item.explanation}</p>}
                {!isGlobal && item.example && <div className="bg-slate-50 p-2 rounded-lg border border-slate-100 text-[11px] text-slate-600">{item.example}</div>}

                {isGlobal && isExpanded && (
                  <div className="space-y-2 bg-slate-50 p-3 rounded-xl border border-slate-100 animate-fade-in">
                    {item.explanation && (
                      <div>
                        <span className="text-[9px] uppercase font-bold text-slate-400 block">Толкование</span>
                        <p className="text-xs text-slate-600 italic leading-relaxed">{item.explanation}</p>
                      </div>
                    )}
                    {item.example && (
                      <div>
                        <span className="text-[9px] uppercase font-bold text-slate-400 block">Пример</span>
                        <p className="text-xs text-slate-700">{item.example}</p>
                      </div>
                    )}
                    <div className="flex flex-wrap gap-1.5 text-[10px]">
                      {item.level && <span className="bg-white border border-slate-100 text-slate-500 px-2 py-1 rounded-md font-semibold">{item.level}</span>}
                      {item.topic && <span className="bg-white border border-slate-100 text-slate-500 px-2 py-1 rounded-md font-semibold">{item.topic}</span>}
                    </div>
                  </div>
                )}

                {item.source === "personal" && (
                  <div className="flex justify-end space-x-2 pt-2 border-t border-slate-50">
                    <button
                      onClick={() => {
                        setSelectedWord(item as WordEntry);
                        setCurrentTab("dictionary");
                      }}
                      className="bg-slate-100 hover:bg-slate-200 text-slate-700 text-[11px] font-semibold px-3 py-1.5 rounded-lg transition-colors"
                    >
                      Открыть карточку
                    </button>
                  </div>
                )}
              </div>
              );
            })
          )}
        </div>
      )}
    </div>
  );
}
