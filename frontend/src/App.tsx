import { useEffect, useMemo, useRef, useState } from "react";
import { AppHeader } from "./components/layout/AppHeader";
import { BottomNavigation } from "./components/layout/BottomNavigation";
import { ProfileSheet } from "./components/layout/ProfileSheet";
import { ExamBuilderDialog } from "./components/ui/ExamBuilderDialog";
import { StreakBurst } from "./components/ui/StreakBurst";
import { Toast } from "./components/ui/Toast";
import * as api from "./api/client";
import { useTelegramWebApp } from "./hooks/useTelegramWebApp";
import { useToast } from "./hooks/useToast";
import { AddWordScreen } from "./screens/AddWordScreen";
import { DictionaryScreen } from "./screens/DictionaryScreen";
import { ExerciseScreen } from "./screens/ExerciseScreen";
import { HomeScreen } from "./screens/HomeScreen";
import { LearnNewScreen } from "./screens/LearnNewScreen";
import { ReviewScreen } from "./screens/ReviewScreen";
import { SearchScreen } from "./screens/SearchScreen";
import type {
  AddWordDraft,
  ExamConfig,
  Exercise,
  ExerciseModeId,
  ExerciseResult,
  LearnNewItem,
  LearnNewOption,
  Metrics,
  ReviewItem,
  ReviewQueueItem,
  ReviewScore,
  SearchMode,
  SearchResult,
  Tab,
  WordEntry,
} from "./types";
import { speakEnglishText } from "./utils/speech";

const defaultMetrics: Metrics = {
  activeDays: 8,
  reviewedCount: 54,
  learnedCount: 22,
  sentencesComposedCount: 14,
  examsCompletedCount: 0,
  correctAnswersCount: 0,
  incorrectAnswersCount: 0,
};

export default function App() {
  const { user: telegramUser } = useTelegramWebApp();

  const { toast, showToast } = useToast();
  const [currentTab, setCurrentTab] = useState<Tab>("home");
  const [words, setWords] = useState<WordEntry[]>([]);
  const [reviews, setReviews] = useState<ReviewItem[]>([]);

  const [searchQuery, setSearchQuery] = useState("");
  const [searchMode, setSearchMode] = useState<SearchMode>("mixed");
  const [searchResults, setSearchResults] = useState<SearchResult[]>([]);
  const [searched, setSearched] = useState(false);
  const [prefilledAddWord, setPrefilledAddWord] = useState("");

  const [selectedWord, setSelectedWord] = useState<WordEntry | null>(null);
  const [currentExercise, setCurrentExercise] = useState<Exercise | null>(null);
  const [userAnswer, setUserAnswer] = useState("");
  const [exerciseResult, setExerciseResult] = useState<ExerciseResult | null>(null);
  const [checkingAnswer, setCheckingAnswer] = useState(false);
  const [examBuilderMode, setExamBuilderMode] = useState<ExerciseModeId | null>(null);
  const [examConfig, setExamConfig] = useState<ExamConfig | null>(null);
  const [examQuestionIndex, setExamQuestionIndex] = useState(0);
  const examConfigRef = useRef<ExamConfig | null>(null);
  const examCompletedCountRef = useRef(0);
  const [learnNewItems, setLearnNewItems] = useState<LearnNewItem[]>([]);
  const [learnNewIndex, setLearnNewIndex] = useState(0);
  const [learnNewSelectedOptionId, setLearnNewSelectedOptionId] = useState<string | null>(null);
  const [learnNewAnswerState, setLearnNewAnswerState] = useState<"idle" | "correct" | "wrong" | "timeout">("idle");
  const [learnNewPreparing, setLearnNewPreparing] = useState(false);
  const pendingLearnNewSavesRef = useRef(new Set<Promise<void>>());

  const [reviewQueue, setReviewQueue] = useState<ReviewQueueItem[]>([]);
  const [currentReviewIndex, setCurrentReviewIndex] = useState(0);
  const [showReviewAnswer, setShowReviewAnswer] = useState(false);

  const [isProfileOpen, setIsProfileOpen] = useState(false);
  const [isStreakBurstVisible, setIsStreakBurstVisible] = useState(false);
  const [metrics, setMetrics] = useState<Metrics>(defaultMetrics);

  const dueReviewsCount = useMemo(() => reviews.filter((review) => new Date(review.due_at) <= new Date()).length, [reviews]);

  useEffect(() => {
    api.setApiTelegramUser(telegramUser);
  }, [telegramUser]);

  useEffect(() => {
    let cancelled = false;
    const loadInitialData = async () => {
      try {
        const [loadedWords, dueReviews, loadedMetrics] = await Promise.all([api.listWords(), api.listDueReviews(), api.getMetrics()]);
        if (cancelled) return;
        setWords(loadedWords);
        setReviews(dueReviews);
        setMetrics(loadedMetrics);
      } catch (error) {
        if (!cancelled) {
          showToast(error instanceof Error ? error.message : "Не удалось загрузить данные с API", "error");
        }
      }
    };

    loadInitialData();
    return () => {
      cancelled = true;
    };
  }, [showToast, telegramUser]);

  useEffect(() => {
    const interactiveSelector = [
      "button",
      "a",
      "label[for]",
      "input[type='file']",
      "input[type='range']",
      "input[type='checkbox']",
      "input[type='radio']",
      "select",
      "[role='button']",
    ].join(",");

    const triggerLightHaptic = (event: PointerEvent) => {
      const target = event.target instanceof Element ? event.target.closest(interactiveSelector) : null;
      if (!target) return;
      if (target.getAttribute("aria-disabled") === "true" || target.hasAttribute("disabled")) return;

      try {
        const haptic = window.Telegram?.WebApp?.HapticFeedback;
        haptic?.selectionChanged?.();
        haptic?.impactOccurred?.("light");
      } catch {
        // Haptics are optional in Telegram clients.
      }
    };

    document.addEventListener("pointerup", triggerLightHaptic, { capture: true });
    return () => document.removeEventListener("pointerup", triggerLightHaptic, { capture: true });
  }, []);

  useEffect(() => {
    if (currentTab !== "search") return;
    handleSearch();
  }, [currentTab, searchMode]);

  useEffect(() => {
    const interval = window.setInterval(() => {
      if (!words.some((word) => word.status === "enriching")) return;

      api
        .listWords()
        .then((loadedWords) => {
          setWords(loadedWords);
          setSelectedWord((current) => loadedWords.find((word) => word.id === current?.id) ?? current);
        })
        .catch(() => undefined);
    }, 10000);

    return () => window.clearInterval(interval);
  }, [words]);

  const speakWord = (text: string) => {
    if (!speakEnglishText(text)) {
      showToast("Web Speech API не поддерживается вашим браузером", "warning");
    }
  };

  const triggerTelegramHaptic = () => {
    const haptic = window.Telegram?.WebApp?.HapticFeedback;
    try {
      haptic?.impactOccurred?.("heavy");
      haptic?.notificationOccurred?.("success");
    } catch {
      // Unsupported Telegram clients should not break the visual feedback.
    }
  };

  const showStreakBurst = () => {
    triggerTelegramHaptic();
    setIsStreakBurstVisible(true);
    window.setTimeout(() => setIsStreakBurstVisible(false), 3200);
  };

  const handleAddWord = async (draft: AddWordDraft): Promise<boolean> => {
    if (!draft.word.trim()) {
      showToast("Поле 'Слово' обязательно для заполнения!", "warning");
      return false;
    }

    const wordLower = draft.word.trim().toLowerCase();
    const existing = words.find((word) => word.word.toLowerCase() === wordLower);
    if (existing) {
      showToast(`Слово "${draft.word}" уже есть в вашем словаре!`, "warning");
      setSelectedWord(existing);
      setCurrentTab("dictionary");
      return false;
    }

    try {
      const newEntry = await api.addWord(draft);
      setWords((currentWords) => [newEntry, ...currentWords]);
      showToast(`Слово "${newEntry.word}" успешно сохранено!`, "success");
      setPrefilledAddWord("");
      setSelectedWord(newEntry);
      setCurrentTab("dictionary");
      return true;
    } catch (error) {
      showToast(error instanceof Error ? error.message : "Не удалось сохранить слово", "error");
      return false;
    }
  };

  const handleBulkImport = async (file: File | null, topic: string): Promise<boolean> => {
    if (!file) {
      showToast("Прикрепите файл со словами для массового импорта", "warning");
      return false;
    }

    if (!topic.trim()) {
      showToast("Укажите тематику базы слов", "warning");
      return false;
    }

    try {
      const result = await api.importWords(file, topic.trim());
      if (result.words.length > 0) {
        setWords((currentWords) => [...result.words, ...currentWords]);
      }
      showToast(`Импортировано: ${result.imported}, пропущено: ${result.skipped}`, "success");
      return true;
    } catch (error) {
      showToast(error instanceof Error ? error.message : "Не удалось импортировать файл", "error");
      return false;
    }
  };

  const handleSearch = async () => {
    setSearched(true);
    try {
      const results = await api.searchWords(searchQuery.trim(), searchMode);
      setSearchResults(results);
    } catch (error) {
      setSearchResults([]);
      showToast(error instanceof Error ? error.message : "Поиск через API не сработал", "error");
    }
  };

  const handleLikeGlobalResult = async (item: SearchResult) => {
    try {
      const liked = await api.likeLexicalItem(item.id);
      setWords((currentWords) => {
        if (currentWords.some((word) => word.id === liked.word.id || word.word.toLowerCase() === liked.word.word.toLowerCase())) {
          return currentWords;
        }
        return [liked.word, ...currentWords];
      });
      showToast(liked.already_exists ? `"${liked.word.word}" уже есть в личном словаре` : `"${liked.word.word}" сохранено в личный словарь`, "success");
    } catch (error) {
      showToast(error instanceof Error ? error.message : "Не удалось сохранить слово", "error");
    }
  };

  const handleUpdateTranslation = async (wordId: string, newTranslation: string) => {
    try {
      const updated = await api.updateWord(wordId, { translation: newTranslation });
      setWords((currentWords) => currentWords.map((word) => (word.id === wordId ? updated : word)));
      setSelectedWord((current) => (current?.id === wordId ? updated : current));
      showToast("Перевод успешно обновлен!", "success");
    } catch (error) {
      showToast(error instanceof Error ? error.message : "Не удалось обновить перевод", "error");
    }
  };

  const handleDeleteWord = async (wordId: string) => {
    try {
      await api.deleteWord(wordId);
      setWords((currentWords) => currentWords.filter((word) => word.id !== wordId));
      setReviews((currentReviews) => currentReviews.filter((review) => review.word_id !== wordId));
      setSelectedWord(null);
      showToast("Слово удалено из словаря", "error");
    } catch (error) {
      showToast(error instanceof Error ? error.message : "Не удалось удалить слово", "error");
    }
  };

  const generateExercise = async (targetMode?: ExerciseModeId, activeExamConfig?: ExamConfig) => {
    setLearnNewItems([]);
    setLearnNewIndex(0);
    setLearnNewSelectedOptionId(null);
    setLearnNewAnswerState("idle");
    setLearnNewPreparing(false);
    setUserAnswer("");
    setExerciseResult(null);
    setCheckingAnswer(false);
    if (!activeExamConfig) {
      setExamConfig(null);
      examConfigRef.current = null;
      examCompletedCountRef.current = 0;
      setExamQuestionIndex(0);
    }

    try {
      const requestConfig = activeExamConfig ?? (targetMode ? { title: "Практика", mode: targetMode, questionsCount: 1, difficulty: "B1" as const, source: "personal" as const } : null);
      const newExercise = await api.generateExercise(requestConfig);
      setCurrentExercise(newExercise);
      setCurrentTab("exercise");

      if (newExercise.type === "audition") {
        window.setTimeout(() => speakWord(newExercise.required_word), 500);
      }
    } catch (error) {
      showToast(error instanceof Error ? error.message : "Не удалось создать упражнение", "error");
    }
  };

  const startLearnNewExam = async (config: ExamConfig) => {
    examConfigRef.current = config;
    examCompletedCountRef.current = 0;
    setExamConfig(config);
    setExamQuestionIndex(1);
    setExamBuilderMode(null);
    setCurrentExercise(null);
    setUserAnswer("");
    setExerciseResult(null);
    setCheckingAnswer(false);
    setLearnNewItems([]);
    setLearnNewIndex(0);
    setLearnNewSelectedOptionId(null);
    setLearnNewAnswerState("idle");
    setLearnNewPreparing(true);
    setCurrentTab("exercise");

    try {
      const session = await api.generateLearnNewSession(config);
      if (session.items.length === 0) {
        showToast("Для такого экзамена пока нет слов в общей базе", "warning");
        examConfigRef.current = null;
        setExamConfig(null);
        setExamQuestionIndex(0);
        setLearnNewPreparing(false);
        setCurrentTab("home");
        return;
      }
      setLearnNewItems(session.items);
      setLearnNewPreparing(false);
    } catch (error) {
      examConfigRef.current = null;
      setExamConfig(null);
      setExamQuestionIndex(0);
      setLearnNewPreparing(false);
      setCurrentTab("home");
      showToast(error instanceof Error ? error.message : "Не удалось собрать экзамен", "error");
    }
  };

  const startExam = (config: ExamConfig) => {
    if (config.mode === "learn_new") {
      void startLearnNewExam(config);
      return;
    }
    examConfigRef.current = config;
    examCompletedCountRef.current = 0;
    setExamConfig(config);
    setExamQuestionIndex(1);
    setExamBuilderMode(null);
    generateExercise(config.mode, config);
  };

  const completeLearnNewExam = (activeConfig: ExamConfig) => {
    showToast(`Экзамен "${activeConfig.title}" завершен`, "success");
    const pendingSaves = Array.from(pendingLearnNewSavesRef.current);
    api
      .completeExam(activeConfig)
      .then(() => Promise.allSettled(pendingSaves))
      .then(() => api.getMetrics())
      .then(setMetrics)
      .catch(() => setMetrics((current) => ({ ...current, examsCompletedCount: current.examsCompletedCount + 1 })));
    examConfigRef.current = null;
    examCompletedCountRef.current = 0;
    setExamConfig(null);
    setExamQuestionIndex(0);
    setLearnNewItems([]);
    setLearnNewIndex(0);
    setLearnNewSelectedOptionId(null);
    setLearnNewAnswerState("idle");
    setLearnNewPreparing(false);
    setCurrentTab("home");
  };

  const continueLearnNewExam = () => {
    const activeConfig = examConfigRef.current ?? examConfig;
    if (!activeConfig) {
      setCurrentTab("home");
      return;
    }

    if (learnNewIndex + 1 >= learnNewItems.length) {
      completeLearnNewExam(activeConfig);
      return;
    }

    const nextIndex = learnNewIndex + 1;
    setLearnNewIndex(nextIndex);
    setExamQuestionIndex(nextIndex + 1);
    setLearnNewSelectedOptionId(null);
    setLearnNewAnswerState("idle");
  };

  const handleLearnNewAnswer = (option: LearnNewOption, timedOut = false) => {
    if (learnNewAnswerState !== "idle") return;
    const item = learnNewItems[learnNewIndex];
    if (!item) return;

    const nextState = timedOut ? "timeout" : option.kind === "correct" ? "correct" : "wrong";
    const expectedCorrect = nextState === "correct";
    setLearnNewSelectedOptionId(option.id);
    setLearnNewAnswerState(nextState);
    examCompletedCountRef.current += 1;
    setMetrics((current) => ({
      ...current,
      correctAnswersCount: current.correctAnswersCount + (expectedCorrect ? 1 : 0),
      incorrectAnswersCount: current.incorrectAnswersCount + (expectedCorrect ? 0 : 1),
    }));

    const savePromise = api
      .submitLearnNewAnswer(item, option.translation, timedOut)
      .catch(() => api.submitLearnNewAnswer(item, option.translation, timedOut))
      .then((result) => {
        setWords((currentWords) => {
          if (currentWords.some((word) => word.id === result.word.id || word.word.toLowerCase() === result.word.word.toLowerCase())) {
            return currentWords;
          }
          return [result.word, ...currentWords];
        });
        if (result.is_correct !== expectedCorrect) {
          setMetrics((current) => ({
            ...current,
            correctAnswersCount: current.correctAnswersCount + (result.is_correct ? 1 : -1),
            incorrectAnswersCount: current.incorrectAnswersCount + (result.is_correct ? -1 : 1),
          }));
        }
      })
      .catch((error) => {
        setMetrics((current) => ({
          ...current,
          correctAnswersCount: Math.max(0, current.correctAnswersCount - (expectedCorrect ? 1 : 0)),
          incorrectAnswersCount: Math.max(0, current.incorrectAnswersCount - (expectedCorrect ? 0 : 1)),
        }));
        showToast(error instanceof Error ? error.message : "Не удалось сохранить слово и ответ", "error");
      });
    pendingLearnNewSavesRef.current.add(savePromise);
    savePromise.finally(() => pendingLearnNewSavesRef.current.delete(savePromise));

    window.setTimeout(continueLearnNewExam, 520);
  };

  const continueExam = () => {
    const activeExamConfig = examConfigRef.current ?? examConfig;
    if (!activeExamConfig) {
      generateExercise();
      return;
    }

    if (examCompletedCountRef.current >= activeExamConfig.questionsCount) {
      showToast(`Экзамен "${activeExamConfig.title}" завершен`, "success");
      api
        .completeExam(activeExamConfig)
        .then(() => api.getMetrics())
        .then(setMetrics)
        .catch(() => setMetrics((current) => ({ ...current, examsCompletedCount: current.examsCompletedCount + 1 })));
      examConfigRef.current = null;
      examCompletedCountRef.current = 0;
      setExamConfig(null);
      setExamQuestionIndex(0);
      setCurrentTab("home");
      return;
    }

    setExamQuestionIndex(examCompletedCountRef.current + 1);
    generateExercise(activeExamConfig.mode, activeExamConfig);
  };

  const checkExerciseAnswer = async () => {
    if (!currentExercise) return;
    if (!userAnswer.trim()) {
      showToast("Напишите ваш ответ!", "warning");
      return;
    }

    setCheckingAnswer(true);
    try {
      const result = await api.checkExercise(currentExercise, userAnswer.trim());
      setExerciseResult(result);
      setCheckingAnswer(false);

      if (examConfigRef.current) {
        examCompletedCountRef.current += 1;
      }

      if (result.is_correct) {
        setMetrics((current) => ({
          ...current,
          correctAnswersCount: current.correctAnswersCount + 1,
          sentencesComposedCount: currentExercise.type === "make_sentence" ? current.sentencesComposedCount + 1 : current.sentencesComposedCount,
        }));
      } else {
        setMetrics((current) => ({ ...current, incorrectAnswersCount: current.incorrectAnswersCount + 1 }));
      }
    } catch (error) {
      setCheckingAnswer(false);
      showToast(error instanceof Error ? error.message : "Не удалось проверить ответ", "error");
    }
  };

  const startReviewSession = async () => {
    let dueReviews: ReviewQueueItem[] = [];
    try {
      dueReviews = await api.listDueReviews();
      setReviews(dueReviews);
    } catch (error) {
      showToast(error instanceof Error ? error.message : "Не удалось загрузить повторения", "error");
      return;
    }

    if (dueReviews.length === 0) {
      showToast("На сегодня все слова повторены! Отдыхайте.", "success");
      return;
    }

    setReviewQueue(dueReviews);
    setCurrentReviewIndex(0);
    setShowReviewAnswer(false);
    setCurrentTab("review");
  };

  const handleReviewScore = async (scoreName: ReviewScore) => {
    const currentItem = reviewQueue[currentReviewIndex];
    const daysToAdd = scoreName === "easy" ? 7 : scoreName === "good" ? 3 : scoreName === "hard" ? 1 : 0;

    try {
      await api.scoreReview(currentItem.review_id, scoreName);
      setReviews((currentReviews) => currentReviews.filter((review) => review.id !== currentItem.review_id));
    } catch (error) {
      showToast(error instanceof Error ? error.message : "Не удалось сохранить оценку повторения", "error");
      return;
    }

    setMetrics((current) => ({
      ...current,
      reviewedCount: current.reviewedCount + 1,
      learnedCount: scoreName === "easy" || scoreName === "good" ? current.learnedCount + 1 : current.learnedCount,
    }));

    showToast(`Повторение отложено на ${daysToAdd} дн.`, "info");

    if (currentReviewIndex + 1 < reviewQueue.length) {
      setCurrentReviewIndex((index) => index + 1);
      setShowReviewAnswer(false);
      return;
    }

    showToast("Сессия повторения успешно завершена!", "success");
    setCurrentTab("home");
  };

  const scheduleTomorrow = async (word: WordEntry) => {
    try {
      await api.scheduleReview(word.id);
      showToast(`Карточка "${word.word}" запланирована на повторение завтра!`, "info");
    } catch (error) {
      showToast(error instanceof Error ? error.message : "Не удалось запланировать повторение", "error");
    }
  };

  const renderCurrentScreen = () => {
    switch (currentTab) {
      case "home":
        return (
          <HomeScreen
            words={words}
            dueReviewsCount={dueReviewsCount}
            searchQuery={searchQuery}
            setSearchQuery={setSearchQuery}
            setSelectedWord={setSelectedWord}
            setCurrentTab={setCurrentTab}
            startReviewSession={startReviewSession}
            handleSearch={handleSearch}
            openExamBuilder={setExamBuilderMode}
          />
        );
      case "dictionary":
        return (
          <DictionaryScreen
            words={words}
            selectedWord={selectedWord}
            setSelectedWord={setSelectedWord}
            setCurrentTab={setCurrentTab}
            handleUpdateTranslation={handleUpdateTranslation}
            handleDeleteWord={handleDeleteWord}
            generateExercise={generateExercise}
            scheduleTomorrow={scheduleTomorrow}
          />
        );
      case "add":
        return <AddWordScreen initialWord={prefilledAddWord} onSubmit={handleAddWord} onBulkImport={handleBulkImport} />;
      case "search":
        return (
          <SearchScreen
            searchQuery={searchQuery}
            setSearchQuery={setSearchQuery}
            searchMode={searchMode}
            setSearchMode={setSearchMode}
            searched={searched}
            searchResults={searchResults}
            handleSearch={handleSearch}
            handleLikeGlobalResult={handleLikeGlobalResult}
            setSelectedWord={setSelectedWord}
            setCurrentTab={setCurrentTab}
            setPrefilledWord={setPrefilledAddWord}
          />
        );
      case "exercise":
        if (examConfig?.mode === "learn_new" && (learnNewPreparing || learnNewItems.length > 0)) {
          if (learnNewPreparing || learnNewItems.length === 0) {
            return (
              <div className="min-h-[360px] flex items-center justify-center animate-fade-in">
                <div className="bg-white border border-slate-100 rounded-2xl p-6 shadow-xs text-center space-y-3 w-full">
                  <div className="mx-auto w-10 h-10 rounded-full border-4 border-sky-100 border-t-sky-500 animate-spin" />
                  <div>
                    <h2 className="text-base font-bold text-slate-800">Собираем экзамен</h2>
                    <p className="text-xs text-slate-400 mt-1">Готовим слова и варианты ответов</p>
                  </div>
                </div>
              </div>
            );
          }
          return (
            <LearnNewScreen
              config={examConfig}
              items={learnNewItems}
              currentIndex={learnNewIndex}
              selectedOptionId={learnNewSelectedOptionId}
              answerState={learnNewAnswerState}
              onSelectOption={handleLearnNewAnswer}
            />
          );
        }
        return (
          <ExerciseScreen
            currentExercise={currentExercise}
            userAnswer={userAnswer}
            setUserAnswer={setUserAnswer}
            exerciseResult={exerciseResult}
            checkingAnswer={checkingAnswer}
            examConfig={examConfig}
            examQuestionIndex={examQuestionIndex}
            checkExerciseAnswer={checkExerciseAnswer}
            generateExercise={continueExam}
            speakWord={speakWord}
          />
        );
      case "review":
        return (
          <ReviewScreen
            reviewQueue={reviewQueue}
            currentReviewIndex={currentReviewIndex}
            showReviewAnswer={showReviewAnswer}
            setShowReviewAnswer={setShowReviewAnswer}
            handleReviewScore={handleReviewScore}
          />
        );
      default:
        return null;
    }
  };

  return (
    <div className="tg-fullscreen-shell min-h-screen bg-slate-50 text-slate-800 flex flex-col font-sans selection:bg-sky-100 antialiased">
      <AppHeader
        setCurrentTab={setCurrentTab}
        openProfile={() => setIsProfileOpen(true)}
        userPhotoUrl={telegramUser?.photo_url}
        activeDays={metrics.activeDays}
        onStreakClick={showStreakBurst}
      />
      <Toast toast={toast} />
      <StreakBurst activeDays={metrics.activeDays} isVisible={isStreakBurstVisible} />

      <main className="flex-1 max-w-lg w-full mx-auto p-4 pb-32">{renderCurrentScreen()}</main>

      <ExamBuilderDialog
        mode={examBuilderMode}
        isOpen={examBuilderMode !== null}
        onClose={() => setExamBuilderMode(null)}
        onStart={startExam}
      />

      <BottomNavigation
        currentTab={currentTab}
        dueReviewsCount={dueReviewsCount}
        setCurrentTab={setCurrentTab}
        clearSelectedWord={() => setSelectedWord(null)}
        startReviewSession={startReviewSession}
      />
      <ProfileSheet isOpen={isProfileOpen} metrics={metrics} wordsCount={words.length} userPhotoUrl={telegramUser?.photo_url} onClose={() => setIsProfileOpen(false)} />
    </div>
  );
}
