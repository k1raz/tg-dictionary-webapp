import { XCircle } from "lucide-react";
import { FormEvent, useEffect, useState } from "react";
import { EXERCISE_MODES } from "../../data/mockData";
import type { ExamConfig, ExamDifficulty, ExamSource, ExerciseModeId } from "../../types";

interface ExamBuilderDialogProps {
  mode: ExerciseModeId | null;
  isOpen: boolean;
  onClose: () => void;
  onStart: (config: ExamConfig) => void;
}

const difficulties: ExamDifficulty[] = ["A1", "B1", "C1"];

const sources: Array<{ id: ExamSource; title: string; description: string }> = [
  { id: "personal", title: "Собственная", description: "Слова из личного словаря" },
  { id: "global", title: "Глобальная база", description: "Лексика из общей базы" },
];

export function ExamBuilderDialog({ mode, isOpen, onClose, onStart }: ExamBuilderDialogProps) {
  const selectedMode = EXERCISE_MODES.find((item) => item.id === mode);
  const [questionsCount, setQuestionsCount] = useState(3);
  const [difficulty, setDifficulty] = useState<ExamDifficulty>("B1");
  const [source, setSource] = useState<ExamSource>("personal");
  const [topic, setTopic] = useState("");
  const isLearnNew = mode === "learn_new";
  const questionsProgress = ((questionsCount - 3) / 22) * 100;

  useEffect(() => {
    if (selectedMode && isOpen) {
      setQuestionsCount(3);
      setDifficulty("B1");
      setSource(mode === "learn_new" ? "global" : "personal");
      setTopic("");
    }
  }, [isOpen, selectedMode, mode]);

  if (!isOpen || !selectedMode || !mode) return null;

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    onStart({
      title: `${selectedMode.title} экзамен`,
      mode,
      questionsCount: Math.min(25, Math.max(3, questionsCount)),
      difficulty,
      source: isLearnNew ? "global" : source,
      topic: topic.trim(),
    });
  };

  return (
    <div className="fixed inset-0 z-50 flex items-end justify-center bg-slate-900/40 backdrop-blur-md animate-fade-in">
      <button className="absolute inset-0" onClick={onClose} aria-label="Закрыть настройки экзамена" />

      <form onSubmit={submit} className="relative w-full max-w-md bg-slate-50 border-t border-slate-200 rounded-t-[28px] shadow-lg p-5 space-y-4 animate-slide-up z-10">
        <div className="flex items-center justify-between">
          <div>
            <h3 className="font-bold text-base text-slate-800">Настройка экзамена</h3>
            <p className="text-xs text-slate-400 font-medium">{selectedMode.title}</p>
          </div>
          <button type="button" onClick={onClose} className="w-8 h-8 rounded-full bg-white border border-slate-100 flex items-center justify-center text-slate-500">
            <XCircle size={18} />
          </button>
        </div>

        <div className="space-y-2 bg-white p-3.5 rounded-xl border border-slate-100 shadow-xs">
          <div className="flex items-center justify-between">
            <label className="text-[10px] uppercase font-bold text-slate-400 block">{isLearnNew ? "Сколько слов изучить" : "Количество вопросов"}</label>
            <span className="text-sm font-black text-slate-800">{questionsCount}</span>
          </div>
          <input
            type="range"
            min={3}
            max={25}
            step={1}
            value={questionsCount}
            onChange={(event) => setQuestionsCount(Number(event.target.value))}
            className="exam-range"
            style={{ "--range-progress": `${questionsProgress}%` } as React.CSSProperties}
          />
          <div className="flex items-center justify-between text-[10px] text-slate-400 font-semibold">
            <span>3</span>
            <span>25</span>
          </div>
        </div>

        <div className="space-y-2">
          <div className="flex items-center justify-between">
            <span className="text-[10px] uppercase font-bold text-slate-400 block">Уровень сложности</span>
            <span className="text-sm font-black text-slate-800">{difficulty}</span>
          </div>
          <div className="flex overflow-x-auto scrollbar-none snap-x snap-mandatory gap-2 pb-1" style={{ scrollbarWidth: "none" }}>
            {difficulties.map((item) => (
              <button
                key={item}
                type="button"
                onClick={() => setDifficulty(item)}
                className={`flex-shrink-0 w-[62%] snap-center bg-white p-3.5 rounded-xl border transition-all shadow-xs text-left ${
                  difficulty === item ? "border-sky-300 text-sky-700" : "border-slate-100 text-slate-700"
                }`}
              >
                <span className="font-bold text-sm">{item}</span>
                <span className="text-xs text-slate-400 block mt-0.5">
                  {item === "A1" ? "Базовый уровень" : item === "B1" ? "Средняя сложность" : "Продвинутый уровень"}
                </span>
              </button>
            ))}
          </div>
        </div>

        {isLearnNew && (
          <div className="space-y-1">
            <label className="text-[10px] uppercase font-bold text-slate-400 block">Тема</label>
            <input
              type="text"
              value={topic}
              onChange={(event) => setTopic(event.target.value)}
              placeholder="например: business, travel, dialogue"
              className="w-full text-xs p-3 border border-slate-200 rounded-xl focus:outline-none focus:border-sky-500 placeholder-slate-400 bg-white"
            />
          </div>
        )}

        {!isLearnNew && (
          <div className="space-y-2">
            <span className="text-[10px] uppercase font-bold text-slate-400 block">Тип базы</span>
            <div className="space-y-2">
              {sources.map((item) => (
                <button
                  key={item.id}
                  type="button"
                  onClick={() => setSource(item.id)}
                  className={`w-full text-left bg-white p-3.5 rounded-xl border transition-all cursor-pointer shadow-xs flex items-center justify-between ${
                    source === item.id ? "border-sky-300" : "border-slate-100"
                  }`}
                >
                  <div>
                    <span className="font-semibold text-slate-800 text-sm">{item.title}</span>
                    <span className="text-xs text-slate-400 block mt-0.5">{item.description}</span>
                  </div>
                  <span className={`w-3 h-3 rounded-full border ${source === item.id ? "bg-sky-500 border-sky-500" : "border-slate-300"}`} />
                </button>
              ))}
            </div>
          </div>
        )}

        <button type="submit" className="w-full bg-sky-500 hover:bg-sky-600 text-white font-semibold text-xs py-3 rounded-xl shadow-sm transition-colors">
          Открыть экзамен
        </button>
      </form>
    </div>
  );
}
