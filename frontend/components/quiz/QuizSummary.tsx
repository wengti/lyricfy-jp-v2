"use client";

import { RotateCcw } from "lucide-react";
import type { DictionaryEntry } from "@/lib/dictionary/types";
import type { QuizResult } from "@/lib/quiz/types";

/** Where saving the results has got to: saving, saved, or the message to show if it failed. */
export type SaveState = { status: "saving" } | { status: "saved" } | { status: "failed"; error: string };

interface Props {
	words: DictionaryEntry[];
	results: QuizResult[];
	save: SaveState;
	onRetrySave: () => void;
	onNewSession: () => void;
}

// The score of a finished quiz and the words to review, as in v1. The results are saved as this
// shows; if that fails the user can retry. A new session waits for the save, so leaving can't
// interrupt it, but after a failure the user may choose to start one and drop the results.
export default function QuizSummary({ words, results, save, onRetrySave, onNewSession }: Props) {
	const correct = new Set(results.filter((r) => r.correct).map((r) => r.id));
	const missed = words.filter((w) => !correct.has(w.id));
	const total = words.length;
	const pct = Math.round((correct.size / total) * 100);

	return (
		<div className="text-center">
			<h2 className="mb-6 text-xl font-bold text-gray-900 dark:text-gray-100">Quiz complete</h2>
			<div className="mb-2 text-5xl font-bold text-gray-900 dark:text-gray-100">{pct}%</div>
			<p className="mb-1 text-gray-500 dark:text-gray-400">
				{correct.size} of {total} correct
			</p>

			<div className="mx-auto mt-4 mb-4 h-3 w-full max-w-xs overflow-hidden rounded-full bg-gray-100 dark:bg-gray-800">
				<div className="h-full rounded-full bg-green-400 transition-all duration-500" style={{ width: `${pct}%` }} />
			</div>

			<div className="mb-8 min-h-5 text-xs" aria-live="polite">
				{save.status === "saving" && <p className="text-gray-400 dark:text-gray-500">Saving your results…</p>}
				{save.status === "saved" && <p className="text-green-600 dark:text-green-400">Results saved</p>}
				{save.status === "failed" && (
					<p role="alert" className="text-red-600 dark:text-red-400">
						{save.error}{" "}
						<button type="button" onClick={onRetrySave} className="font-medium underline">
							Retry
						</button>
					</p>
				)}
			</div>

			{missed.length > 0 && (
				<div className="mb-8">
					<p className="mb-3 text-sm font-medium text-gray-600 dark:text-gray-400">Words to review ({missed.length}):</p>
					<ul className="space-y-2 text-left">
						{missed.map((w) => (
							<li
								key={w.id}
								className="flex items-center justify-between gap-3 rounded-xl border border-red-100 bg-red-50 px-4 py-2 dark:border-red-800 dark:bg-red-900/30"
							>
								<div>
									<span className="font-medium text-red-800 dark:text-red-300">{w.japaneseText}</span>
									{w.hiragana !== w.japaneseText && (
										<p className="text-xs text-red-400 dark:text-red-500">{w.hiragana}</p>
									)}
								</div>
								<span className="text-right text-sm text-red-500 dark:text-red-400">{w.englishTranslation}</span>
							</li>
						))}
					</ul>
				</div>
			)}

			<button
				type="button"
				onClick={onNewSession}
				disabled={save.status === "saving"}
				className="inline-flex items-center gap-2 rounded-xl bg-indigo-600 px-6 py-2.5 text-sm font-medium text-white hover:bg-indigo-700 disabled:opacity-50"
			>
				<RotateCcw size={15} aria-hidden="true" />
				New session
			</button>
		</div>
	);
}
