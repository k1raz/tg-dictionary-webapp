import { BookMarked, CheckCircle2, Edit3, Flame, GraduationCap, RefreshCw, Trophy, User, XCircle, XCircleIcon } from "lucide-react";
import type { Metrics } from "../../types";

interface ProfileSheetProps {
  isOpen: boolean;
  metrics: Metrics;
  wordsCount: number;
  onClose: () => void;
  userPhotoUrl?: string;
}

export function ProfileSheet({ isOpen, metrics, wordsCount, onClose, userPhotoUrl }: ProfileSheetProps) {
  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-end justify-center bg-slate-900/40 backdrop-blur-md animate-fade-in">
      <button className="absolute inset-0" onClick={onClose} aria-label="Закрыть профиль" />

      <div className="relative w-full max-w-md bg-white border-t border-slate-200 rounded-t-[32px] shadow-lg p-6 space-y-6 animate-slide-up z-10">
        <button className="block w-12 h-1 bg-slate-200 rounded-full mx-auto -mt-2 mb-2 cursor-pointer" onClick={onClose} aria-label="Закрыть профиль" />

        <div className="flex items-center justify-between border-b border-slate-100 pb-4">
          <div className="flex items-center space-x-3">
            <div className="w-12 h-12 rounded-2xl bg-gradient-to-tr from-sky-400 to-sky-500 flex items-center justify-center text-white overflow-hidden">
              {userPhotoUrl ? (
                <img src={userPhotoUrl} alt="Telegram profile" className="h-full w-full object-cover" referrerPolicy="no-referrer" />
              ) : (
                <User size={24} />
              )}
            </div>
            <div>
              <h3 className="font-bold text-base text-slate-800">Личный Профиль</h3>
              <p className="text-xs text-slate-400 font-medium">Ваш прогресс обучения</p>
            </div>
          </div>

          <button onClick={onClose} className="w-8 h-8 rounded-full bg-slate-100/80 flex items-center justify-center text-slate-500 hover:bg-slate-200 transition-colors">
            <XCircle size={18} />
          </button>
        </div>

        <div className="grid grid-cols-2 gap-3">
          <div className="bg-white border border-slate-100 p-4 rounded-2xl flex flex-col justify-between space-y-2">
            <div className="flex items-center justify-between">
              <span className="text-[10px] text-slate-400 font-bold uppercase tracking-wider">Дней активно</span>
              <div className="w-6 h-6 rounded-lg bg-orange-50 flex items-center justify-center text-orange-500">
                <Flame size={14} />
              </div>
            </div>
            <div>
              <div className="text-2xl font-black text-slate-800">{metrics.activeDays} дн.</div>
              <span className="text-[10px] text-slate-400 leading-none">Регулярные занятия</span>
            </div>
          </div>

          <div className="bg-white border border-slate-100 p-4 rounded-2xl flex flex-col justify-between space-y-2">
            <div className="flex items-center justify-between">
              <span className="text-[10px] text-slate-400 font-bold uppercase tracking-wider">Добавлено</span>
              <div className="w-6 h-6 rounded-lg bg-sky-50 flex items-center justify-center text-sky-500">
                <BookMarked size={14} />
              </div>
            </div>
            <div>
              <div className="text-2xl font-black text-slate-800">{wordsCount} слов</div>
              <span className="text-[10px] text-slate-400 leading-none">В вашем словаре</span>
            </div>
          </div>

          <div className="bg-white border border-slate-100 p-4 rounded-2xl flex flex-col justify-between space-y-2">
            <div className="flex items-center justify-between">
              <span className="text-[10px] text-slate-400 font-bold uppercase tracking-wider">Повторено</span>
              <div className="w-6 h-6 rounded-lg bg-emerald-50 flex items-center justify-center text-emerald-500">
                <RefreshCw size={14} />
              </div>
            </div>
            <div>
              <div className="text-2xl font-black text-slate-800">{metrics.reviewedCount} раз</div>
              <span className="text-[10px] text-slate-400 leading-none">Интервальный метод</span>
            </div>
          </div>

          <div className="bg-white border border-slate-100 p-4 rounded-2xl flex flex-col justify-between space-y-2">
            <div className="flex items-center justify-between">
              <span className="text-[10px] text-slate-400 font-bold uppercase tracking-wider">Изучено</span>
              <div className="w-6 h-6 rounded-lg bg-indigo-50 flex items-center justify-center text-indigo-500">
                <GraduationCap size={14} />
              </div>
            </div>
            <div>
              <div className="text-2xl font-black text-slate-800">{metrics.learnedCount} слов</div>
              <span className="text-[10px] text-slate-400 leading-none">Усвоено на отлично</span>
            </div>
          </div>
        </div>

        <div className="bg-sky-50/50 border border-sky-100/50 p-4 rounded-2xl flex items-center justify-between">
          <div className="space-y-1">
            <span className="text-[10px] text-sky-600 font-bold uppercase tracking-wider">Составлено предложений</span>
            <div className="text-2xl font-black text-slate-800">{metrics.sentencesComposedCount}</div>
            <p className="text-[10px] text-slate-400 leading-none">Практика письма в контексте</p>
          </div>
          <div className="w-12 h-12 rounded-xl bg-sky-100/50 flex items-center justify-center text-sky-600">
            <Edit3 size={20} />
          </div>
        </div>

        <div className="grid grid-cols-3 gap-2">
          <div className="bg-slate-50 border border-slate-100 p-3 rounded-2xl">
            <div className="flex items-center justify-between mb-2">
              <span className="text-[9px] text-slate-400 font-bold uppercase">Экзамены</span>
              <Trophy size={14} className="text-amber-500" />
            </div>
            <div className="text-xl font-black text-slate-800">{metrics.examsCompletedCount}</div>
            <span className="text-[9px] text-slate-400">пройдено</span>
          </div>

          <div className="bg-emerald-50/60 border border-emerald-100 p-3 rounded-2xl">
            <div className="flex items-center justify-between mb-2">
              <span className="text-[9px] text-emerald-700 font-bold uppercase">Верно</span>
              <CheckCircle2 size={14} className="text-emerald-500" />
            </div>
            <div className="text-xl font-black text-slate-800">{metrics.correctAnswersCount}</div>
            <span className="text-[9px] text-slate-400">ответов</span>
          </div>

          <div className="bg-rose-50/60 border border-rose-100 p-3 rounded-2xl">
            <div className="flex items-center justify-between mb-2">
              <span className="text-[9px] text-rose-700 font-bold uppercase">Ошибки</span>
              <XCircleIcon size={14} className="text-rose-500" />
            </div>
            <div className="text-xl font-black text-slate-800">{metrics.incorrectAnswersCount}</div>
            <span className="text-[9px] text-slate-400">ответов</span>
          </div>
        </div>

        {/*<div className="bg-slate-50 p-3.5 rounded-2xl border border-slate-100 flex items-center space-x-3">*/}
        {/*  <Award className="text-amber-500 shrink-0" size={24} />*/}
        {/*  <div className="text-[11px] text-slate-500 leading-tight">*/}
        {/*    <span className="font-semibold block text-slate-700">Ваша текущая лига: Серебряный Спикер</span>*/}
        {/*    Продолжайте выполнять упражнения и заносить новые лексемы, чтобы перейти в Золотую Лигу!*/}
        {/*  </div>*/}
        {/*</div>*/}

        {/*<button onClick={onClose} className="w-full bg-slate-900 hover:bg-slate-800 text-white font-semibold text-xs py-3 rounded-xl transition-colors">*/}
        {/*  Закрыть вкладку профиля*/}
        {/*</button>*/}
      </div>
    </div>
  );
}
