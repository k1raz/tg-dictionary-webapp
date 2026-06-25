import type { ExerciseMode, LexicalItem, ReviewItem, WordEntry } from "../types";

export const INITIAL_WORD_ENTRIES: WordEntry[] = [
  {
    id: "w1",
    word: "negotiate",
    translation: "вести переговоры",
    explanation: "to discuss terms to reach an agreement",
    example: "We need to negotiate the contract terms.",
    user_note: "Важно для бизнес-встречи в пятницу",
    level: "B2",
    topic: "business",
    status: "complete",
    created_at: new Date(Date.now() - 3600000 * 24).toISOString(),
    updated_at: new Date(Date.now() - 3600000 * 24).toISOString(),
  },
  {
    id: "w2",
    word: "reschedule",
    translation: "перенести",
    explanation: "to change the time of a planned event",
    example: "Can we reschedule our meeting to Thursday?",
    user_note: "",
    level: "B1",
    topic: "office",
    status: "complete",
    created_at: new Date(Date.now() - 3600000 * 12).toISOString(),
    updated_at: new Date(Date.now() - 3600000 * 12).toISOString(),
  },
  {
    id: "w3",
    word: "deadline",
    translation: "крайний срок",
    explanation: "the latest time or date by which something should be completed",
    example: "The deadline for the project submission is tomorrow.",
    user_note: "Часто используется с глаголом meet/miss",
    level: "A2",
    topic: "work",
    status: "complete",
    created_at: new Date(Date.now() - 3600000 * 48).toISOString(),
    updated_at: new Date(Date.now() - 3600000 * 48).toISOString(),
  },
  {
    id: "w4",
    word: "comply",
    translation: "",
    explanation: "",
    example: "",
    user_note: "",
    level: "",
    topic: "",
    status: "enriching",
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
  },
];

export const GLOBAL_LEXICAL_ITEMS: LexicalItem[] = [
  {
    id: "g1",
    text: "collaborate",
    translation: "сотрудничать",
    explanation: "work jointly on an activity or project",
    example: "Teams from both departments will collaborate on the new release.",
    level: "B2",
    topic: "teamwork",
  },
  {
    id: "g2",
    text: "mitigate",
    translation: "смягчать, минимизировать",
    explanation: "make something bad less severe, serious, or painful",
    example: "We took steps to mitigate the risks associated with the investment.",
    level: "C1",
    topic: "risk management",
  },
  {
    id: "g3",
    text: "incentive",
    translation: "стимул, мотивация",
    explanation: "a thing that motivates or encourages someone to do something",
    example: "The company offers a financial incentive for high-performing employees.",
    level: "B2",
    topic: "motivation",
  },
  {
    id: "g4",
    text: "vague",
    translation: "неясный, смутный",
    explanation: "of uncertain, indefinite, or unclear character or meaning",
    example: "His answer was too vague, so we asked for more details.",
    level: "B1",
    topic: "communication",
  },
];

export const INITIAL_REVIEW_ITEMS: ReviewItem[] = [
  {
    id: "r1",
    word_id: "w1",
    due_at: new Date().toISOString(),
    ease_factor: 2.5,
    interval: 1,
    repetitions: 1,
  },
  {
    id: "r2",
    word_id: "w3",
    due_at: new Date(Date.now() + 3600000 * 4).toISOString(),
    ease_factor: 2.5,
    interval: 3,
    repetitions: 2,
  },
];

export const AI_DICTIONARY_MOCK: Record<string, Pick<WordEntry, "translation" | "explanation" | "example" | "level" | "topic">> = {
  comply: {
    translation: "соответствовать, подчиняться",
    explanation: "to act in accordance with a wish, rule, or command",
    example: "All building structures must comply with safety regulations.",
    level: "C1",
    topic: "rules",
  },
  sophisticated: {
    translation: "изысканный, сложный",
    explanation: "having, revealing, or involving a great deal of worldly experience and knowledge",
    example: "She has a highly sophisticated taste in art.",
    level: "C1",
    topic: "personality",
  },
  acquire: {
    translation: "приобретать, овладевать",
    explanation: "buy or obtain an asset or object; learn or develop a skill",
    example: "I managed to acquire a rare copy of the book.",
    level: "B2",
    topic: "general",
  },
};

export const EXERCISE_MODES: ExerciseMode[] = [
  {
    id: "learn_new",
    title: "Узнаю новое",
    subtitle: "New Words Sprint",
    description: "Быстрый выбор перевода новых слов из общей базы с автосохранением в личный словарь.",
    gradient: "from-emerald-400 to-sky-500",
    illustration: (
      <svg className="w-24 h-24 mx-auto" viewBox="0 0 100 100" fill="none" xmlns="http://www.w3.org/2000/svg">
        <defs>
          <linearGradient id="grad-new-1" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stopColor="#10B981" stopOpacity="0.8" />
            <stop offset="100%" stopColor="#38BDF8" stopOpacity="0.2" />
          </linearGradient>
        </defs>
        <circle cx="50" cy="50" r="38" fill="url(#grad-new-1)" stroke="rgba(255,255,255,0.45)" strokeWidth="1.5" />
        <path d="M30 34H70M30 50H62M30 66H52" stroke="white" strokeWidth="5" strokeLinecap="round" />
        <circle cx="72" cy="64" r="10" fill="#0EA5E9" fillOpacity="0.9" stroke="white" strokeWidth="2" />
        <path d="M72 58V70M66 64H78" stroke="white" strokeWidth="3" strokeLinecap="round" />
      </svg>
    ),
  },
  {
    id: "translation",
    title: "Перевод",
    subtitle: "Translation Practice",
    description: "Интеллектуальный перевод целевых слов с учетом контекста предложений.",
    gradient: "from-sky-400 to-indigo-500",
    illustration: (
      <svg className="w-24 h-24 mx-auto" viewBox="0 0 100 100" fill="none" xmlns="http://www.w3.org/2000/svg">
        <defs>
          <linearGradient id="grad-trans-1" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stopColor="#38BDF8" stopOpacity="0.8" />
            <stop offset="100%" stopColor="#818CF8" stopOpacity="0.2" />
          </linearGradient>
          <linearGradient id="grad-trans-2" x1="100%" y1="0%" x2="0%" y2="100%">
            <stop offset="0%" stopColor="#60A5FA" stopOpacity="0.9" />
            <stop offset="100%" stopColor="#3B82F6" stopOpacity="0.4" />
          </linearGradient>
        </defs>
        <circle cx="50" cy="50" r="38" fill="url(#grad-trans-1)" stroke="rgba(255,255,255,0.4)" strokeWidth="1.5" />
        <rect x="25" y="32" width="36" height="24" rx="6" fill="url(#grad-trans-2)" stroke="white" strokeWidth="1" />
        <rect x="42" y="44" width="34" height="24" rx="6" fill="white" fillOpacity="0.3" stroke="white" strokeWidth="1" style={{ backdropFilter: "blur(4px)" }} />
        <text x="33" y="48" fill="white" fontSize="12" fontWeight="bold" fontFamily="sans-serif">A</text>
        <text x="54" y="60" fill="#0369A1" fontSize="11" fontWeight="bold" fontFamily="sans-serif">Б</text>
        <path d="M44 20 L56 20 M50 14 L50 26" stroke="#38BDF8" strokeWidth="2" strokeLinecap="round" />
        <circle cx="78" cy="30" r="3" fill="#818CF8" />
      </svg>
    ),
  },
  {
    id: "make_sentence",
    title: "Составление предложения",
    subtitle: "Sentence Constructor",
    description: "Конструируйте грамматические структуры. AI оценит соответствие уровню C1.",
    gradient: "from-sky-400 to-cyan-500",
    illustration: (
      <svg className="w-24 h-24 mx-auto" viewBox="0 0 100 100" fill="none" xmlns="http://www.w3.org/2000/svg">
        <defs>
          <linearGradient id="grad-sent-1" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stopColor="#0EA5E9" stopOpacity="0.7" />
            <stop offset="100%" stopColor="#22D3EE" stopOpacity="0.1" />
          </linearGradient>
        </defs>
        <rect x="14" y="14" width="72" height="72" rx="16" fill="url(#grad-sent-1)" stroke="rgba(255,255,255,0.5)" strokeWidth="1.5" />
        <rect x="24" y="28" width="52" height="12" rx="4" fill="white" fillOpacity="0.5" stroke="white" strokeWidth="1" />
        <rect x="24" y="44" width="32" height="12" rx="4" fill="#0EA5E9" fillOpacity="0.8" stroke="white" strokeWidth="1" />
        <rect x="60" y="44" width="16" height="12" rx="4" fill="white" fillOpacity="0.2" stroke="white" strokeWidth="1" />
        <rect x="24" y="60" width="20" height="12" rx="4" fill="white" fillOpacity="0.3" stroke="white" strokeWidth="1" />
        <rect x="48" y="60" width="28" height="12" rx="4" fill="#22D3EE" fillOpacity="0.6" stroke="white" strokeWidth="1" />
        <circle cx="78" cy="18" r="4" fill="#22D3EE" />
      </svg>
    ),
  },
  {
    id: "audition",
    title: "Аудирование",
    subtitle: "Audio Comprehension",
    description: "Слушайте правильное произношение ИИ и пишите слова под диктовку.",
    gradient: "from-sky-400 to-teal-400",
    illustration: (
      <svg className="w-24 h-24 mx-auto" viewBox="0 0 100 100" fill="none" xmlns="http://www.w3.org/2000/svg">
        <defs>
          <linearGradient id="grad-audio" x1="0%" y1="100%" x2="0%" y2="0%">
            <stop offset="0%" stopColor="#0D9488" stopOpacity="0.2" />
            <stop offset="100%" stopColor="#38BDF8" stopOpacity="0.8" />
          </linearGradient>
        </defs>
        <circle cx="50" cy="50" r="38" fill="url(#grad-audio)" stroke="rgba(255,255,255,0.4)" strokeWidth="1.5" />
        <path d="M36 40 L36 60 M43 32 L43 68 M50 24 L50 76 M57 32 L57 68 M64 40 L64 60" stroke="white" strokeWidth="3" strokeLinecap="round" />
        <path d="M28 46 L28 54 M72 46 L72 54" stroke="#38BDF8" strokeWidth="2.5" strokeLinecap="round" />
        <circle cx="50" cy="50" r="14" fill="#0EA5E9" fillOpacity="0.1" stroke="white" strokeWidth="1" />
        <polygon points="48,46 56,50 48,54" fill="white" />
      </svg>
    ),
  },
  {
    id: "mixed",
    title: "В разнобой",
    subtitle: "Mixed Roulette",
    description: "Быстрая ротация всех упражнений бэкенда для комплексного закрепления.",
    gradient: "from-indigo-400 to-sky-400",
    illustration: (
      <svg className="w-24 h-24 mx-auto" viewBox="0 0 100 100" fill="none" xmlns="http://www.w3.org/2000/svg">
        <defs>
          <linearGradient id="grad-mix-1" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stopColor="#6366F1" stopOpacity="0.8" />
            <stop offset="100%" stopColor="#38BDF8" stopOpacity="0.2" />
          </linearGradient>
        </defs>
        <circle cx="50" cy="50" r="38" fill="url(#grad-mix-1)" stroke="rgba(255,255,255,0.4)" strokeWidth="1.5" />
        <g transform="translate(50,50) scale(0.9)">
          <path d="M-20,-20 L20,-20 L20,20 L-20,20 Z" stroke="white" strokeWidth="1.5" fill="none" transform="rotate(15)" />
          <path d="M-20,-20 L20,-20 L20,20 L-20,20 Z" stroke="#38BDF8" strokeWidth="1" fill="none" transform="rotate(45)" fillOpacity="0.1" />
          <path d="M-20,-20 L20,-20 L20,20 L-20,20 Z" stroke="white" strokeWidth="1" fill="none" strokeDasharray="3,3" transform="rotate(75)" />
        </g>
        <circle cx="50" cy="50" r="5" fill="#38BDF8" />
      </svg>
    ),
  },
];
