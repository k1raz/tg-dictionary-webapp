import { FileText, Upload } from "lucide-react";
import { FormEvent, useEffect, useRef, useState } from "react";
import type { AddWordDraft } from "../types";

const emptyDraft: AddWordDraft = {
  word: "",
  translation: "",
  explanation: "",
  example: "",
  note: "",
  level: "",
  topic: "",
};

const languageLevels = [
  { value: "", title: "AI", description: "Автовыбор" },
  { value: "A1", title: "A1", description: "Beginner" },
  { value: "A2", title: "A2", description: "Elementary" },
  { value: "B1", title: "B1", description: "Intermediate" },
  { value: "B2", title: "B2", description: "Upper-Intermediate" },
  { value: "C1", title: "C1", description: "Advanced" },
];

interface AddWordScreenProps {
  initialWord?: string;
  onSubmit: (draft: AddWordDraft) => boolean | Promise<boolean>;
  onBulkImport: (file: File | null, topic: string) => boolean | Promise<boolean>;
}

export function AddWordScreen({ initialWord, onSubmit, onBulkImport }: AddWordScreenProps) {
  const [draft, setDraft] = useState<AddWordDraft>(emptyDraft);
  const [isPipeMode, setIsPipeMode] = useState(false);
  const [bulkFile, setBulkFile] = useState<File | null>(null);
  const [bulkTopic, setBulkTopic] = useState("");
  const fileInputRef = useRef<HTMLInputElement | null>(null);

  const updateDraft = (patch: Partial<AddWordDraft>) => setDraft((current) => ({ ...current, ...patch }));

  useEffect(() => {
    if (initialWord) {
      updateDraft({ word: initialWord });
    }
  }, [initialWord]);

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const created = await onSubmit(draft);
    if (!created) return;

    setDraft(emptyDraft);
    setIsPipeMode(false);
  };

  const handleBulkSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const imported = await onBulkImport(bulkFile, bulkTopic);
    if (!imported) return;

    setBulkFile(null);
    setBulkTopic("");
    if (fileInputRef.current) {
      fileInputRef.current.value = "";
    }
    setIsPipeMode(false);
  };

  return (
    <div className="space-y-4 animate-fade-in">
      <div>
        <h2 className="text-xl font-bold">Добавить новое слово</h2>
        <p className="text-xs text-slate-500">Автоматическое заполнение AI-обогащением на бэкенде</p>
      </div>

      <div className="flex bg-slate-100 p-1 rounded-xl">
        <button onClick={() => setIsPipeMode(false)} className={`flex-1 text-xs py-1.5 rounded-lg font-semibold transition-all ${!isPipeMode ? "bg-white shadow-xs text-slate-800" : "text-slate-500"}`}>
          Обычная форма
        </button>
        <button onClick={() => setIsPipeMode(true)} className={`flex-1 text-xs py-1.5 rounded-lg font-semibold transition-all ${isPipeMode ? "bg-white shadow-xs text-slate-800" : "text-slate-500"}`}>
          Массовый импорт (json)
        </button>
      </div>

      {isPipeMode ? (
        <form onSubmit={handleBulkSubmit} className="bg-white rounded-2xl border border-slate-100 p-5 shadow-xs space-y-4">
          <div className="space-y-1">
            <label className="text-[10px] uppercase font-bold text-slate-400 block">Файл со словами</label>
            <input
              ref={fileInputRef}
              type="file"
              accept=".txt,.csv,.json"
              onChange={(event) => setBulkFile(event.target.files?.[0] ?? null)}
              className="hidden"
              id="bulk-import-file"
            />
            <label
              htmlFor="bulk-import-file"
              className="flex items-center justify-between gap-3 bg-slate-50 border border-dashed border-slate-200 hover:border-sky-300 rounded-2xl p-4 cursor-pointer transition-colors"
            >
              <div className="flex items-center gap-3 min-w-0">
                <div className="w-10 h-10 rounded-xl bg-sky-50 text-sky-600 flex items-center justify-center shrink-0">
                  {bulkFile ? <FileText size={20} /> : <Upload size={20} />}
                </div>
                <div className="min-w-0">
                  <span className="text-sm font-semibold text-slate-800 block truncate">{bulkFile?.name || "Прикрепить файл"}</span>
                  <span className="text-xs text-slate-400 block">TXT, CSV или JSON</span>
                </div>
              </div>
              <span className="text-[10px] uppercase font-bold text-sky-600 bg-sky-50 px-2 py-1 rounded-lg">Выбрать</span>
            </label>
          </div>

          <div className="space-y-1">
            <label className="text-[10px] uppercase font-bold text-slate-400 block">Тематика</label>
            <input
              type="text"
              value={bulkTopic}
              onChange={(event) => setBulkTopic(event.target.value)}
              placeholder="например: business, travel, tech"
              className="w-full text-xs p-3 border border-slate-200 rounded-xl focus:outline-none focus:border-sky-500 placeholder-slate-400"
            />
          </div>

          <div className="bg-sky-50 p-3 rounded-xl text-[10px] text-sky-700 leading-relaxed">
            После отправки файл будет передан в очередь перевода и обогащения словаря по указанной тематике.
          </div>

          <button type="submit" className="w-full bg-sky-500 hover:bg-sky-600 text-white font-semibold text-xs py-3 rounded-xl shadow-sm transition-colors">
            Отправить базу на перевод
          </button>
        </form>
      ) : (
      <form onSubmit={handleSubmit} className="bg-white rounded-2xl border border-slate-100 p-5 shadow-xs space-y-4">
        <div className="space-y-1">
          <label className="text-[10px] uppercase font-bold text-slate-400 block">Английское слово или фраза *</label>
          <input
            type="text"
            value={draft.word}
            onChange={(event) => updateDraft({ word: event.target.value })}
            placeholder="например: negotiate"
            className="w-full text-xs p-3 border border-slate-200 rounded-xl focus:outline-none focus:border-sky-500 placeholder-slate-400"
            required
          />
        </div>

        <div className="grid grid-cols-2 gap-3">
          <div className="space-y-1">
            <label className="text-[10px] uppercase font-bold text-slate-400 block">Перевод (Необязательно)</label>
            <input
              type="text"
              value={draft.translation}
              onChange={(event) => updateDraft({ translation: event.target.value })}
              placeholder="вести переговоры"
              className="w-full text-xs p-2.5 border border-slate-200 rounded-xl focus:outline-none focus:border-sky-500 placeholder-slate-400"
            />
          </div>
          <div className="space-y-1">
            <label className="text-[10px] uppercase font-bold text-slate-400 block">Тема (Необязательно)</label>
            <input
              type="text"
              value={draft.topic}
              onChange={(event) => updateDraft({ topic: event.target.value })}
              placeholder="например: business"
              className="w-full text-xs p-2.5 border border-slate-200 rounded-xl focus:outline-none focus:border-sky-500 placeholder-slate-400"
            />
          </div>
        </div>

        <div className="space-y-2">
          <div className="flex items-center justify-between">
            <label className="text-[10px] uppercase font-bold text-slate-400 block">Уровень</label>
            <span className="text-xs font-black text-slate-700">{draft.level || "AI"}</span>
          </div>
          <div className="flex overflow-x-auto scrollbar-none snap-x snap-mandatory gap-2 pb-1" style={{ scrollbarWidth: "none" }}>
            {languageLevels.map((level) => (
              <button
                key={level.value || "auto"}
                type="button"
                onClick={() => updateDraft({ level: level.value })}
                className={`flex-shrink-0 w-[46%] snap-center bg-white p-3 rounded-xl border transition-all shadow-xs text-left ${
                  draft.level === level.value ? "border-sky-300 text-sky-700" : "border-slate-100 text-slate-700"
                }`}
              >
                <span className="font-bold text-sm">{level.title}</span>
                <span className="text-[11px] text-slate-400 block mt-0.5">{level.description}</span>
              </button>
            ))}
          </div>
        </div>

        <div className="grid grid-cols-1 gap-3">
          <div className="space-y-1">
            <label className="text-[10px] uppercase font-bold text-slate-400 block">Заметка</label>
            <input
              type="text"
              value={draft.note}
              onChange={(event) => updateDraft({ note: event.target.value })}
              placeholder="Для чего нужно слово"
              className="w-full text-xs p-2.5 border border-slate-200 rounded-xl focus:outline-none focus:border-sky-500 placeholder-slate-400"
            />
          </div>
        </div>

        <div className="space-y-1">
          <label className="text-[10px] uppercase font-bold text-slate-400 block">Контекстный пример (Необязательно)</label>
          <textarea
            rows={2}
            value={draft.example}
            onChange={(event) => updateDraft({ example: event.target.value })}
            placeholder="We need to negotiate immediately..."
            className="w-full text-xs p-3 border border-slate-200 rounded-xl focus:outline-none focus:border-sky-500 placeholder-slate-400"
          />
        </div>

        <div className="bg-sky-50 p-3 rounded-xl text-[10px] text-sky-700 leading-relaxed">
          <span className="font-bold">Как работает обогащение:</span> Если вы оставите поля перевода, объяснения или примера пустыми, бэкенд-воркер автоматически отправит задачу в очередь на ИИ-обогащение и сохранит готовую карточку.
        </div>

        <button type="submit" className="w-full bg-sky-500 hover:bg-sky-600 text-white font-semibold text-xs py-3 rounded-xl shadow-sm transition-colors">
          Сохранить слово в базу
        </button>
      </form>
      )}
    </div>
  );
}
