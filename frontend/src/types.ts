import type { ReactNode } from "react";

export type Tab = "home" | "dictionary" | "add" | "search" | "exercise" | "review";

export type WordStatus = "complete" | "enriching";

export type ExerciseModeId = "translation" | "make_sentence" | "audition" | "mixed" | "learn_new";

export type ExamDifficulty = "A1" | "B1" | "C1";

export type ExamSource = "personal" | "global";

export type ToastType = "success" | "warning" | "error" | "info";

export interface ToastMessage {
  text: string;
  type: ToastType;
}

export interface WordEntry {
  id: string;
  word: string;
  translation: string;
  explanation: string;
  example: string;
  user_note: string;
  level: string;
  topic: string;
  status: WordStatus;
  created_at: string;
  updated_at: string;
  similar?: WordEntry[];
}

export interface LexicalItem {
  id: string;
  text: string;
  translation: string;
  explanation: string;
  example: string;
  level: string;
  topic: string;
}

export interface ReviewItem {
  id: string;
  word_id: string;
  due_at: string;
  ease_factor: number;
  interval: number;
  repetitions: number;
}

export interface ReviewQueueItem extends ReviewItem {
  review_id: string;
  word: WordEntry;
}

export interface ExerciseMode {
  id: ExerciseModeId;
  title: string;
  subtitle: string;
  description: string;
  gradient: string;
  illustration: ReactNode;
}

export type ExerciseType = Exclude<ExerciseModeId, "mixed">;

export interface Exercise {
  id: string;
  type: ExerciseType;
  question: string;
  required_word: string;
  correct_answer?: string;
  translation: string;
  topic: string;
  level: string;
}

export interface ExerciseResult {
  is_correct: boolean;
  required_word: string;
  uses_words: boolean;
  grammar_ok: boolean;
  answer_level: string;
  feedback: string;
  correction: string;
  advanced_variant: string;
  accepted_alternative: string | null;
}

export interface ExamConfig {
  title: string;
  mode: ExerciseModeId;
  questionsCount: number;
  difficulty: ExamDifficulty;
  source: ExamSource;
  topic?: string;
}

export type ReviewScore = "again" | "hard" | "good" | "easy";

export type SearchMode = "mixed" | "user_only" | "global_only";

export type SearchResult = {
  id: string;
  word: string;
  translation: string;
  explanation: string;
  example: string;
  level: string;
  topic: string;
  source: "personal" | "global";
  score: number;
  status?: WordStatus;
  user_note?: string;
  created_at?: string;
  updated_at?: string;
  similar?: WordEntry[];
};

export interface Metrics {
  activeDays: number;
  reviewedCount: number;
  learnedCount: number;
  sentencesComposedCount: number;
  examsCompletedCount: number;
  correctAnswersCount: number;
  incorrectAnswersCount: number;
}

export interface AddWordDraft {
  word: string;
  translation: string;
  explanation: string;
  example: string;
  note: string;
  level: string;
  topic: string;
}

export interface LearnNewOption {
  id: string;
  translation: string;
  kind: "correct" | "near" | "wrong";
}

export interface LearnNewItem {
  id: string;
  word: string;
  translation: string;
  explanation: string;
  example: string;
  level: string;
  topic: string;
  options: LearnNewOption[];
}

export interface TelegramSafeAreaInset {
  top?: number;
  bottom?: number;
  left?: number;
  right?: number;
}

export interface TelegramUser {
  id: number;
  first_name: string;
  last_name?: string;
  username?: string;
  language_code?: string;
  is_premium?: boolean;
  photo_url?: string;
}

export interface TelegramWebApp {
  version?: string;
  initDataUnsafe?: {
    user?: TelegramUser;
  };
  HapticFeedback?: {
    impactOccurred?: (style: "light" | "medium" | "heavy" | "rigid" | "soft") => void;
    notificationOccurred?: (type: "error" | "success" | "warning") => void;
    selectionChanged?: () => void;
  };
  viewportHeight?: number;
  viewportStableHeight?: number;
  isExpanded?: boolean;
  safeAreaInset?: TelegramSafeAreaInset;
  contentSafeAreaInset?: TelegramSafeAreaInset;
  ready?: () => void;
  expand?: () => void;
  requestFullscreen?: () => void;
  disableVerticalSwipes?: () => void;
  isVersionAtLeast?: (version: string) => boolean;
  onEvent?: (eventType: string, callback: () => void) => void;
  offEvent?: (eventType: string, callback: () => void) => void;
}

declare global {
  interface Window {
    Telegram?: {
      WebApp?: TelegramWebApp;
    };
  }
}
