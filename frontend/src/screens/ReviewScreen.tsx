import type { ReviewQueueItem, ReviewScore } from "../types";

interface ReviewScreenProps {
  reviewQueue: ReviewQueueItem[];
  currentReviewIndex: number;
  showReviewAnswer: boolean;
  setShowReviewAnswer: (value: boolean) => void;
  handleReviewScore: (score: ReviewScore) => void;
}

export function ReviewScreen({ reviewQueue, currentReviewIndex, showReviewAnswer, setShowReviewAnswer, handleReviewScore }: ReviewScreenProps) {
  if (reviewQueue.length === 0) return null;

  const currentItem = reviewQueue[currentReviewIndex];

  return (
    <div className="space-y-4 animate-fade-in">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-xl font-bold">Интервальное повторение</h2>
          <p className="text-xs text-slate-500">Система повторений SM-2</p>
        </div>
        <span className="text-xs font-semibold bg-slate-100 text-slate-600 px-2 py-1 rounded-lg">
          {currentReviewIndex + 1} / {reviewQueue.length}
        </span>
      </div>

      <div className="bg-white rounded-2xl border border-slate-100 p-6 shadow-sm text-center space-y-6">
        <div className="space-y-1">
          <span className="text-[10px] text-slate-400 uppercase font-semibold block tracking-wider">Какое значение у слова?</span>
          <h1 className="text-3xl font-extrabold text-slate-800 tracking-tight">{currentItem.word.word}</h1>
          {currentItem.word.level && <span className="inline-block text-[10px] bg-slate-100 text-slate-500 font-bold px-1.5 rounded uppercase mt-1">{currentItem.word.level}</span>}
        </div>

        {showReviewAnswer ? (
          <div className="space-y-4 pt-4 border-t border-slate-100 text-left animate-fade-in">
            <div>
              <span className="text-[10px] text-slate-400 uppercase font-semibold block">Русский перевод</span>
              <p className="text-sm font-semibold text-slate-800">{currentItem.word.translation || "Перевод не указан"}</p>
            </div>

            {currentItem.word.explanation && (
              <div>
                <span className="text-[10px] text-slate-400 uppercase font-semibold block">Толкование</span>
                <p className="text-xs text-slate-600 italic">{currentItem.word.explanation}</p>
              </div>
            )}

            {currentItem.word.example && (
              <div>
                <span className="text-[10px] text-slate-400 uppercase font-semibold block">Пример использования</span>
                <div className="bg-slate-50 p-2.5 rounded-lg border border-slate-100 text-xs text-slate-700">{currentItem.word.example}</div>
              </div>
            )}
          </div>
        ) : (
          <button onClick={() => setShowReviewAnswer(true)} className="w-full bg-sky-500 hover:bg-sky-600 text-white font-semibold text-xs py-3 rounded-xl shadow-sm transition-colors">
            Показать ответ
          </button>
        )}
      </div>

      {showReviewAnswer && (
        <div className="space-y-2 animate-fade-in">
          <span className="text-[10px] uppercase font-bold text-slate-400 block text-center mb-1">Как хорошо вы помните это слово?</span>
          <div className="grid grid-cols-4 gap-2">
            <button onClick={() => handleReviewScore("again")} className="bg-rose-50 hover:bg-rose-100 text-rose-600 border border-rose-100 p-2.5 rounded-xl text-center flex flex-col items-center">
              <span className="text-xs font-bold">Опять</span>
              <span className="text-[9px] text-rose-400 block mt-0.5">&lt; 10 мин</span>
            </button>
            <button onClick={() => handleReviewScore("hard")} className="bg-amber-50 hover:bg-amber-100 text-amber-600 border border-amber-100 p-2.5 rounded-xl text-center flex flex-col items-center">
              <span className="text-xs font-bold">Трудно</span>
              <span className="text-[9px] text-amber-400 block mt-0.5">1 дн</span>
            </button>
            <button onClick={() => handleReviewScore("good")} className="bg-sky-50 hover:bg-sky-100 text-sky-600 border border-sky-100 p-2.5 rounded-xl text-center flex flex-col items-center">
              <span className="text-xs font-bold">Хорошо</span>
              <span className="text-[9px] text-sky-400 block mt-0.5">3 дн</span>
            </button>
            <button onClick={() => handleReviewScore("easy")} className="bg-emerald-50 hover:bg-emerald-100 text-emerald-600 border border-emerald-100 p-2.5 rounded-xl text-center flex flex-col items-center">
              <span className="text-xs font-bold">Легко</span>
              <span className="text-[9px] text-emerald-400 block mt-0.5">7 дн</span>
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
