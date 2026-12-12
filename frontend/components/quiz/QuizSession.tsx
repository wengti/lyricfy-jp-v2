"use client";

import { useState } from "react";
import { CheckCircle, ChevronLeft, ChevronRight, Circle, XCircle } from "lucide-react";
import Flashcard from "./Flashcard";
import type { DictionaryEntry } from "@/lib/dictionary/types";
import type { QuizResult } from "@/lib/quiz/types";

interface Props {
	words: DictionaryEntry[];
	/** Called once every word has an answer, with the answers in the words' order */
	onFinish: (results: QuizResult[]) => void;
	/** Called when the user leaves before finishing: nothing is saved */
	onQuit: () => void;
}

/** Each word's answer so far: true got it, false missed, null not yet answered. */
type Answer = boolean | null;

function statusLabel(answer: Answer): string {
	return answer === null ? "not answered" : answer ? "got it" : "missed";
}

// The flashcards of one quiz. Answering a card moves to the next unanswered one; the dots and
// arrows move freely, and an answered card can be looked at again but not re-answered. The quiz
// ends when the last card is answered. Quitting first saves nothing.
export default function QuizSession({ words, onFinish, onQuit }: Props) {
	const [answers, setAnswers] = useState<Answer[]>(() => words.map(() => null));
	const [current, setCurrent] = useState(0);
	const [confirmingQuit, setConfirmingQuit] = useState(false);

	function answer(correct: boolean) {
		const next = answers.with(current, correct);
		setAnswers(next);
		if (next.every((a) => a !== null)) {
			onFinish(words.map((w, i) => ({ id: w.id, correct: next[i] === true })));
			return;
		}
		for (let step = 1; step < words.length; step++) {
			const i = (current + step) % words.length;
			if (next[i] === null) {
				setCurrent(i);
				break;
			}
		}
	}

	const answeredCount = answers.filter((a) => a !== null).length;

	return (
		<div>
			<div className="mb-2 flex flex-wrap gap-1.5" role="group" aria-label="Cards">
				{answers.map((a, i) => (
					<button
						key={words[i].id}
						type="button"
						onClick={() => setCurrent(i)}
						aria-label={`Card ${i + 1}, ${statusLabel(a)}`}
						aria-current={i === current ? "step" : undefined}
						className={`rounded-full transition-all ${i === current ? "ring-2 ring-indigo-400 ring-offset-1 dark:ring-offset-gray-950" : ""}`}
					>
						{a === true ? (
							<CheckCircle size={16} className="text-green-500" aria-hidden="true" />
						) : a === false ? (
							<XCircle size={16} className="text-red-400" aria-hidden="true" />
						) : (
							<Circle size={16} className="text-gray-300 dark:text-gray-600" aria-hidden="true" />
						)}
					</button>
				))}
			</div>

			<p className="mb-6 text-xs text-gray-400 dark:text-gray-500">
				{answeredCount} of {words.length} answered. Answer every card to finish and save your results.
			</p>

			<Flashcard
				key={words[current].id}
				entry={words[current]}
				answered={answers[current] !== null}
				onAnswer={answer}
			/>

			<div className="mt-6 flex items-center justify-between">
				<button
					type="button"
					onClick={() => setCurrent((i) => (i - 1 + words.length) % words.length)}
					aria-label="Previous card"
					className="rounded-xl border border-gray-200 bg-white p-3 text-gray-500 hover:bg-gray-50 dark:border-gray-700 dark:bg-gray-900 dark:text-gray-400 dark:hover:bg-gray-800"
				>
					<ChevronLeft size={18} aria-hidden="true" />
				</button>
				<span className="text-xs text-gray-400 dark:text-gray-500">
					{current + 1} / {words.length}
				</span>
				<button
					type="button"
					onClick={() => setCurrent((i) => (i + 1) % words.length)}
					aria-label="Next card"
					className="rounded-xl border border-gray-200 bg-white p-3 text-gray-500 hover:bg-gray-50 dark:border-gray-700 dark:bg-gray-900 dark:text-gray-400 dark:hover:bg-gray-800"
				>
					<ChevronRight size={18} aria-hidden="true" />
				</button>
			</div>

			<div className="mt-4 text-center">
				{confirmingQuit ? (
					<div className="flex flex-col items-center gap-2 rounded-xl border border-orange-200 bg-orange-50 px-4 py-3 dark:border-orange-800 dark:bg-orange-900/20">
						<span className="text-center text-xs text-orange-700 dark:text-orange-300">
							Quit this quiz? Your answers won&apos;t be saved.
						</span>
						<div className="flex gap-4">
							<button
								type="button"
								onClick={() => setConfirmingQuit(false)}
								className="text-xs text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200"
							>
								Keep going
							</button>
							<button
								type="button"
								onClick={onQuit}
								className="text-xs font-medium text-orange-600 hover:text-orange-800 dark:text-orange-400 dark:hover:text-orange-200"
							>
								Quit
							</button>
						</div>
					</div>
				) : (
					<button
						type="button"
						onClick={() => setConfirmingQuit(true)}
						className="text-xs text-gray-400 underline hover:text-gray-600 dark:text-gray-500 dark:hover:text-gray-300"
					>
						Quit quiz
					</button>
				)}
			</div>
		</div>
	);
}
