import { CheckCircle2, Timer, XCircle } from "lucide-react";
import { useEffect, useMemo, useRef, useState } from "react";
import type { ExamConfig, LearnNewItem, LearnNewOption } from "../types";

interface LearnNewScreenProps {
  config: ExamConfig;
  items: LearnNewItem[];
  currentIndex: number;
  selectedOptionId: string | null;
  answerState: "idle" | "correct" | "wrong" | "timeout";
  onSelectOption: (option: LearnNewOption, timedOut?: boolean) => void;
}

const questionMs = 7000;

export function LearnNewScreen({ config, items, currentIndex, selectedOptionId, answerState, onSelectOption }: LearnNewScreenProps) {
  const [remainingMs, setRemainingMs] = useState(questionMs);
  const timeoutTriggeredRef = useRef(false);
  const onSelectOptionRef = useRef(onSelectOption);
  const currentItem = items[currentIndex];

  useEffect(() => {
    onSelectOptionRef.current = onSelectOption;
  }, [onSelectOption]);

  useEffect(() => {
    timeoutTriggeredRef.current = false;
    setRemainingMs(questionMs);
  }, [currentIndex, currentItem]);

  useEffect(() => {
    if (!currentItem || answerState !== "idle") return;

    const startedAt = Date.now();
    const interval = window.setInterval(() => {
      const next = Math.max(0, questionMs - (Date.now() - startedAt));
      setRemainingMs(next);
      if (next <= 0 && !timeoutTriggeredRef.current) {
        timeoutTriggeredRef.current = true;
        const correctOption = currentItem.options.find((option) => option.kind === "correct");
        if (correctOption) {
          onSelectOptionRef.current(correctOption, true);
        }
      }
    }, 80);

    return () => window.clearInterval(interval);
  }, [answerState, currentIndex, currentItem]);

  const progress = useMemo(() => Math.max(0, Math.min(100, (remainingMs / questionMs) * 100)), [remainingMs]);

  if (!currentItem) return null;

  return (
    <div className="space-y-5">
      <div className="space-y-3">
        <div className="flex items-center justify-between">
          <div>
            <h2 className="text-xl font-bold">{config.title}</h2>
            <p className="text-xs text-slate-500">
              Слово {currentIndex + 1} / {items.length} · {config.difficulty}
              {config.topic ? ` · ${config.topic}` : ""}
            </p>
          </div>
          <div className="flex items-center gap-1.5 text-xs font-bold text-slate-500 bg-white border border-slate-100 rounded-xl px-2.5 py-2">
            <Timer size={14} className="text-sky-500" />
            <span>{Math.ceil(remainingMs / 1000)}с</span>
          </div>
        </div>

        <div className="h-2 bg-slate-100 rounded-full overflow-hidden">
          <div
            className={`h-full rounded-full transition-[width,background-color] duration-75 ${progress < 25 ? "bg-rose-400" : "bg-sky-500"}`}
            style={{ width: `${progress}%` }}
          />
        </div>
      </div>

      <div key={currentItem.id} className="space-y-5 animate-learn-question-enter">
        <div
          className={`bg-white border p-6 rounded-2xl shadow-xs text-center space-y-3 transition-colors duration-200 ${
            answerState === "correct"
              ? "border-emerald-200 bg-emerald-50/70 animate-answer-correct"
              : answerState === "wrong" || answerState === "timeout"
                ? "border-rose-200 bg-rose-50/70 animate-answer-wrong"
                : "border-slate-100"
          }`}
        >
          <span className="text-[10px] uppercase font-bold text-slate-400 tracking-wider">Выберите русский перевод</span>
          <h1 className="text-4xl font-black text-slate-900 tracking-normal break-words">{currentItem.word}</h1>
          <div className="flex items-center justify-center gap-2 text-[10px] text-slate-400 font-semibold">
            {currentItem.level && <span className="bg-slate-100 px-2 py-1 rounded-md">{currentItem.level}</span>}
            {currentItem.topic && <span className="bg-slate-100 px-2 py-1 rounded-md">{currentItem.topic}</span>}
          </div>
        </div>

        <div className="space-y-2">
          {currentItem.options.map((option) => {
            const isSelected = selectedOptionId === option.id;
            const shouldShowCorrect = answerState !== "idle" && option.kind === "correct";
            const isWrongSelection = answerState !== "idle" && isSelected && option.kind !== "correct";
            const stateClass = shouldShowCorrect
              ? "border-emerald-300 bg-emerald-50 text-emerald-800 animate-option-pop"
              : isWrongSelection
                ? "border-rose-300 bg-rose-50 text-rose-700 animate-option-shake"
                : "border-slate-100 bg-white text-slate-700 hover:border-sky-200";

            return (
              <button
                key={option.id}
                type="button"
                disabled={answerState !== "idle"}
                onClick={() => onSelectOption(option)}
                className={`w-full p-4 rounded-xl border transition-colors duration-150 shadow-xs text-left flex items-center justify-between ${stateClass}`}
              >
                <span className="text-sm font-bold">{option.translation}</span>
                {shouldShowCorrect && <CheckCircle2 size={18} className="text-emerald-500" />}
                {isWrongSelection && <XCircle size={18} className="text-rose-500" />}
              </button>
            );
          })}
        </div>
      </div>
    </div>
  );
}
