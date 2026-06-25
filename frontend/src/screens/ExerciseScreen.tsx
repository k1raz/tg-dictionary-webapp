import { ArrowRight, Check, CheckCircle, RefreshCw, Sparkles, Volume2, XCircle } from "lucide-react";
import type { ExamConfig, Exercise, ExerciseResult } from "../types";

interface ExerciseScreenProps {
  currentExercise: Exercise | null;
  userAnswer: string;
  setUserAnswer: (value: string) => void;
  exerciseResult: ExerciseResult | null;
  checkingAnswer: boolean;
  examConfig: ExamConfig | null;
  examQuestionIndex: number;
  checkExerciseAnswer: () => void;
  generateExercise: () => void;
  speakWord: (word: string) => void;
}

export function ExerciseScreen({
  currentExercise,
  userAnswer,
  setUserAnswer,
  exerciseResult,
  checkingAnswer,
  examConfig,
  examQuestionIndex,
  checkExerciseAnswer,
  generateExercise,
  speakWord,
}: ExerciseScreenProps) {
  if (!currentExercise) return null;

  return (
    <div className="space-y-4 animate-fade-in">
      <div>
        <h2 className="text-xl font-bold">{examConfig?.title ?? "Арена упражнений"}</h2>
        <p className="text-xs text-slate-500">
          {examConfig ? `Вопрос ${examQuestionIndex} / ${examConfig.questionsCount} · ${examConfig.difficulty}` : "Симуляция сложного разбора предложений на бэкенде"}
        </p>
      </div>

      <div className="bg-white rounded-2xl border border-slate-100 p-5 shadow-xs space-y-4">
        <div className="bg-sky-50/50 p-3.5 rounded-xl border border-sky-100/50 space-y-1">
          <span className="text-[9px] uppercase tracking-wider bg-sky-100 text-sky-800 px-1.5 py-0.5 rounded font-bold">
            {currentExercise.type === "make_sentence" ? "Make Sentence" : currentExercise.type === "translation" ? "Translation" : "Listening / Audition"}
          </span>
          <p className="text-xs text-slate-700 font-medium pt-1">{currentExercise.question}</p>
          {currentExercise.type === "audition" && (
            <button onClick={() => speakWord(currentExercise.required_word)} className="mt-2 bg-white border border-slate-200 text-sky-600 px-3 py-1.5 rounded-xl text-xs font-bold flex items-center space-x-1.5 active:scale-95 transition-all shadow-2xs">
              <Volume2 size={14} />
              <span>Прослушать повторно</span>
            </button>
          )}
        </div>

        <div className="space-y-1">
          <label className="text-[10px] uppercase font-bold text-slate-400 block">Ваш английский ответ</label>
          <textarea
            rows={4}
            value={userAnswer}
            onChange={(event) => setUserAnswer(event.target.value)}
            placeholder={currentExercise.type === "audition" ? "Напишите услышанное слово..." : "Напишите полноценное предложение или перевод..."}
            className="w-full text-xs p-3 border border-slate-200 rounded-xl focus:outline-none focus:border-sky-500 placeholder-slate-400 bg-slate-50/20"
            disabled={exerciseResult !== null}
          />
        </div>

        <div className="flex flex-wrap gap-2 text-[10px] text-slate-400">
          <span className="flex items-center space-x-1">
            <Check size={12} className="text-sky-500" />
            <span>Правильность орфографии</span>
          </span>
          {currentExercise.type === "make_sentence" && (
            <span className="flex items-center space-x-1">
              <Check size={12} className="text-sky-500" />
              <span>Использовать слово: "{currentExercise.required_word}"</span>
            </span>
          )}
        </div>

        {!exerciseResult && (
          <button onClick={checkExerciseAnswer} disabled={checkingAnswer} className="w-full bg-sky-500 hover:bg-sky-600 text-white font-semibold text-xs py-3 rounded-xl shadow-sm transition-colors flex items-center justify-center space-x-2 disabled:opacity-70">
            {checkingAnswer ? (
              <>
                <RefreshCw size={14} className="animate-spin" />
                <span>ИИ анализирует грамматику...</span>
              </>
            ) : (
              <span>Отправить на проверку</span>
            )}
          </button>
        )}
      </div>

      {exerciseResult && (
        <div className="space-y-4 animate-fade-in">
          <div className={`p-5 rounded-2xl border ${exerciseResult.is_correct ? "bg-emerald-50/50 border-emerald-100" : "bg-rose-50/50 border-rose-100"} space-y-3`}>
            <div className="flex items-center space-x-2">
              {exerciseResult.is_correct ? <CheckCircle className="text-emerald-500" size={20} /> : <XCircle className="text-rose-500" size={20} />}
              <span className="font-bold text-sm">{exerciseResult.is_correct ? "Задание выполнено!" : "Попробуйте еще раз"}</span>
            </div>

            <p className="text-xs text-slate-700 leading-relaxed">{exerciseResult.feedback}</p>

            {exerciseResult.accepted_alternative && (
              <div className="text-xs bg-emerald-100/50 text-emerald-800 p-2 rounded-lg">
                <strong>Принято как альтернатива:</strong> синоним <em>"{exerciseResult.accepted_alternative}"</em> семантически близок к цели.
              </div>
            )}

            {exerciseResult.correction && (
              <div className="bg-white p-3 rounded-xl border border-slate-100 space-y-1.5">
                <span className="text-[9px] uppercase font-bold text-slate-400 block">Разбор ошибки</span>
                <p className="text-xs text-slate-600 italic">{exerciseResult.correction}</p>
              </div>
            )}

            {exerciseResult.is_correct && exerciseResult.advanced_variant && (
              <div className="bg-white p-3.5 rounded-xl border border-slate-100 space-y-1.5 shadow-2xs">
                <div className="flex items-center space-x-1 text-sky-600">
                  <Sparkles size={13} />
                  <span className="text-[10px] uppercase font-bold">AI Улучшение (Уровень C1):</span>
                </div>
                <p className="text-xs text-slate-600 italic leading-relaxed">{exerciseResult.advanced_variant}</p>
              </div>
            )}
          </div>

          <button onClick={generateExercise} className="w-full bg-slate-900 hover:bg-slate-800 text-white font-semibold text-xs py-3 rounded-xl shadow-sm transition-colors flex items-center justify-center space-x-1.5">
            <span>{examConfig && examQuestionIndex >= examConfig.questionsCount ? "Завершить экзамен" : "Следующий вопрос"}</span>
            <ArrowRight size={14} />
          </button>
        </div>
      )}
    </div>
  );
}
