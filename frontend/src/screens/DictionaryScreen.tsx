import { AlertTriangle, ChevronLeft, ChevronRight, Edit3, PlusCircle, RefreshCw, Trash2 } from "lucide-react";
import { useState } from "react";
import type { ExerciseModeId, Tab, WordEntry } from "../types";

interface DictionaryScreenProps {
  words: WordEntry[];
  selectedWord: WordEntry | null;
  setSelectedWord: (word: WordEntry | null) => void;
  setCurrentTab: (tab: Tab) => void;
  handleUpdateTranslation: (wordId: string, newTranslation: string) => void;
  handleDeleteWord: (wordId: string) => void;
  generateExercise: (targetMode?: ExerciseModeId) => void;
  scheduleTomorrow: (word: WordEntry) => void;
}

export function DictionaryScreen({
  words,
  selectedWord,
  setSelectedWord,
  setCurrentTab,
  handleUpdateTranslation,
  handleDeleteWord,
  generateExercise,
  scheduleTomorrow,
}: DictionaryScreenProps) {
  const [isEditing, setIsEditing] = useState(false);
  const [translationDraft, setTranslationDraft] = useState("");

  const startEditing = () => {
    setTranslationDraft(selectedWord?.translation ?? "");
    setIsEditing((value) => !value);
  };

  return (
    <div className="space-y-4 animate-fade-in">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-xl font-bold">Личный словарь</h2>
          <p className="text-xs text-slate-500">Список ваших сохраненных слов</p>
        </div>
        <button
          onClick={() => {
            setSelectedWord(null);
            setCurrentTab("add");
          }}
          className="bg-sky-500 hover:bg-sky-600 text-white text-xs px-3 py-2 rounded-xl flex items-center space-x-1.5 transition-colors font-medium shadow-xs"
        >
          <PlusCircle size={14} />
          <span>Добавить</span>
        </button>
      </div>

      {selectedWord ? (
        <div className="bg-white rounded-2xl border border-slate-100 p-5 shadow-xs space-y-4 animate-fade-in">
          <button onClick={() => setSelectedWord(null)} className="text-xs text-slate-400 hover:text-slate-600 flex items-center space-x-1">
            <ChevronLeft size={14} />
            <span>Вернуться к списку</span>
          </button>

          <div className="border-b border-slate-100 pb-4">
            <div className="flex items-start justify-between">
              <div>
                <div className="flex items-center space-x-2">
                  <h1 className="text-2xl font-bold text-slate-800">{selectedWord.word}</h1>
                  {selectedWord.level && <span className="text-xs bg-sky-100 text-sky-800 font-bold px-2 py-0.5 rounded-md">{selectedWord.level}</span>}
                </div>
                <div className="text-xs text-slate-400 mt-1">
                  Тема: <span className="font-semibold text-slate-600">{selectedWord.topic || "Общая"}</span>
                </div>
              </div>

              <button onClick={startEditing} className="p-1.5 rounded-lg bg-slate-50 hover:bg-sky-50 text-slate-500 hover:text-sky-500 transition-colors" title="Редактировать перевод">
                <Edit3 size={15} />
              </button>
            </div>

            {selectedWord.status === "enriching" && (
              <div className="mt-3 bg-amber-50/50 border border-amber-100 p-2.5 rounded-xl flex items-center space-x-2 text-[11px] text-amber-700">
                <RefreshCw size={12} className="animate-spin text-amber-500" />
                <span>ИИ сейчас ищет перевод, объяснение и контекстный пример для этого слова. Подождите пару секунд...</span>
              </div>
            )}

            <div className="mt-4">
              <span className="text-[10px] text-slate-400 uppercase font-semibold block">Русский перевод</span>
              {isEditing ? (
                <div className="flex space-x-2 mt-1">
                  <input
                    type="text"
                    value={translationDraft}
                    onChange={(event) => setTranslationDraft(event.target.value)}
                    placeholder="Введите свой перевод..."
                    className="flex-1 text-xs border border-slate-300 rounded-lg px-2 py-1.5 focus:outline-none focus:border-sky-500"
                  />
                  <button
                    onClick={() => {
                      handleUpdateTranslation(selectedWord.id, translationDraft);
                      setIsEditing(false);
                    }}
                    className="bg-sky-500 text-white text-xs px-3 rounded-lg hover:bg-sky-600"
                  >
                    Сохранить
                  </button>
                </div>
              ) : (
                <p className="text-sm font-semibold text-slate-700 mt-0.5">
                  {selectedWord.translation || <span className="text-slate-300 italic">Перевод отсутствует...</span>}
                </p>
              )}
            </div>
          </div>

          {selectedWord.explanation && (
            <div>
              <span className="text-[10px] text-slate-400 uppercase font-semibold block">Английское толкование</span>
              <p className="text-xs text-slate-600 mt-0.5 italic leading-relaxed">{selectedWord.explanation}</p>
            </div>
          )}

          {selectedWord.example && (
            <div>
              <span className="text-[10px] text-slate-400 uppercase font-semibold block">Пример использования</span>
              <div className="bg-slate-50 p-3 rounded-xl border border-slate-100 mt-1">
                <p className="text-xs text-slate-700 font-medium">{selectedWord.example}</p>
              </div>
            </div>
          )}

          <div>
            <span className="text-[10px] text-slate-400 uppercase font-semibold block">Личная заметка</span>
            <p className="text-xs text-slate-600 mt-0.5">
              {selectedWord.user_note || <span className="text-slate-300 italic">Нажмите редактировать, чтобы добавить заметку...</span>}
            </p>
          </div>

          {selectedWord.similar && selectedWord.similar.length > 0 && (
            <div className="pt-2 border-t border-slate-100">
              <span className="text-[10px] text-slate-400 uppercase font-semibold block mb-1.5">Похожие по теме слова</span>
              <div className="grid grid-cols-2 gap-2">
                {selectedWord.similar.map((word) => (
                  <button
                    key={word.id}
                    onClick={() => setSelectedWord(word)}
                    className="p-2 bg-slate-50/50 hover:bg-sky-50/50 rounded-lg border border-slate-100 text-xs cursor-pointer text-slate-600 flex items-center justify-between"
                  >
                    <span className="font-semibold text-slate-700">{word.word}</span>
                    <span className="text-[10px] text-slate-400">{word.translation}</span>
                  </button>
                ))}
              </div>
            </div>
          )}

          <div className="grid grid-cols-3 gap-2 pt-3 border-t border-slate-100">
            <button onClick={() => generateExercise("make_sentence")} className="bg-sky-500 hover:bg-sky-600 text-white font-semibold text-xs py-2 rounded-xl text-center transition-colors">
              Практиковать
            </button>
            <button onClick={() => scheduleTomorrow(selectedWord)} className="bg-slate-100 hover:bg-slate-200 text-slate-700 font-semibold text-xs py-2 rounded-xl text-center transition-colors">
              Повторить завтра
            </button>
            <button onClick={() => handleDeleteWord(selectedWord.id)} className="bg-rose-50 hover:bg-rose-100 text-rose-600 font-semibold text-xs py-2 rounded-xl text-center transition-colors flex items-center justify-center space-x-1">
              <Trash2 size={13} />
              <span>Удалить</span>
            </button>
          </div>
        </div>
      ) : (
        <div className="space-y-2">
          {words.length === 0 ? (
            <div className="bg-white p-8 rounded-2xl border border-slate-100 text-center space-y-3 shadow-xs">
              <AlertTriangle size={32} className="text-amber-500 mx-auto" />
              <p className="text-xs text-slate-500">Словарь пока пуст. Добавьте ваше первое слово!</p>
            </div>
          ) : (
            words.map((word) => (
              <button
                key={word.id}
                onClick={() => setSelectedWord(word)}
                className="w-full text-left bg-white p-3.5 rounded-xl border border-slate-100 hover:border-sky-100 transition-all cursor-pointer shadow-xs flex items-center justify-between"
              >
                <div className="space-y-0.5">
                  <div className="flex items-center space-x-2">
                    <span className="font-semibold text-slate-800 text-sm">{word.word}</span>
                    {word.level && <span className="text-[9px] bg-slate-100 text-slate-500 font-bold px-1 rounded uppercase">{word.level}</span>}
                    {word.status === "enriching" && <span className="text-[9px] bg-amber-50 text-amber-500 px-1 py-0.5 rounded">обогащение...</span>}
                  </div>
                  <p className="text-xs text-slate-400">{word.translation || <span className="italic text-slate-300">Автопоиск перевода...</span>}</p>
                </div>

                <div className="flex items-center space-x-2">
                  {word.topic && <span className="text-[10px] bg-slate-50 text-slate-500 border border-slate-100 px-1.5 py-0.5 rounded-md">{word.topic}</span>}
                  <ChevronRight size={14} className="text-slate-300" />
                </div>
              </button>
            ))
          )}
        </div>
      )}
    </div>
  );
}
