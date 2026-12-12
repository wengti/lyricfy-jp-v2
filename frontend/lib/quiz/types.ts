// Shapes sent to and returned by the backend's /api/quiz. They mirror its quiz service.

/** How the quiz picks its words: at random, or the most recently added. */
export type QuizMode = "random" | "newest";

/** How many words a quiz has unless the user changes it, and the most the backend allows. */
export const DEFAULT_WORD_COUNT = 30;
export const MAX_WORD_COUNT = 100;

/** The answer to one word of a finished quiz. */
export interface QuizResult {
	id: string;
	correct: boolean;
}
