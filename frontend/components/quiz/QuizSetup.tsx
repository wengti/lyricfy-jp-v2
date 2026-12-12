"use client";

import { Clock, Play, Shuffle } from "lucide-react";
import { MAX_WORD_COUNT, type QuizMode } from "@/lib/quiz/types";

const MODES: { value: QuizMode; label: string; hint: string; icon: typeof Shuffle }[] = [
	{ value: "random", label: "Random", hint: "Words picked at random", icon: Shuffle },
	{ value: "newest", label: "Latest", hint: "Your most recently added words", icon: Clock },
];

interface Props {
	mode: QuizMode;
	/** The number field's text, kept as typed so it can be cleared and retyped */
	count: string;
	onModeChange: (mode: QuizMode) => void;
	onCountChange: (count: string) => void;
	onStart: () => void;
	loading: boolean;
	error: string | null;
}

/** The count as a number if it's a whole number the backend accepts, otherwise null. */
export function parseWordCount(count: string): number | null {
	if (!/^\d+$/.test(count.trim())) return null;
	const n = Number(count);
	return n >= 1 && n <= MAX_WORD_COUNT ? n : null;
}

// Choose how the quiz picks its words, and how many, then start. Every quiz is English → Japanese.
export default function QuizSetup({ mode, count, onModeChange, onCountChange, onStart, loading, error }: Props) {
	const valid = parseWordCount(count) !== null;

	return (
		<form
			onSubmit={(e) => {
				e.preventDefault();
				if (valid && !loading) onStart();
			}}
			className="space-y-6 rounded-2xl border border-gray-200 bg-white p-6 dark:border-gray-700 dark:bg-gray-900"
		>
			<fieldset>
				<legend className="mb-2 block text-sm font-medium text-gray-700 dark:text-gray-300">Words</legend>
				<div className="grid grid-cols-2 gap-2">
					{MODES.map(({ value, label, hint, icon: Icon }) => (
						<label
							key={value}
							className={`flex cursor-pointer flex-col items-center gap-1 rounded-lg border px-3 py-3 text-center transition-colors has-focus-visible:ring-2 has-focus-visible:ring-indigo-400 ${
								mode === value
									? "border-indigo-300 bg-indigo-50 text-indigo-700 dark:border-indigo-700 dark:bg-indigo-900/30 dark:text-indigo-300"
									: "border-gray-200 text-gray-600 hover:bg-gray-50 dark:border-gray-700 dark:text-gray-400 dark:hover:bg-gray-800"
							}`}
						>
							<input
								type="radio"
								name="mode"
								value={value}
								checked={mode === value}
								onChange={() => onModeChange(value)}
								className="sr-only"
							/>
							<Icon size={18} aria-hidden="true" />
							<span className="text-sm font-medium">{label}</span>
							<span className="text-xs text-gray-400 dark:text-gray-500">{hint}</span>
						</label>
					))}
				</div>
			</fieldset>

			<div>
				<label htmlFor="quiz-count" className="mb-2 block text-sm font-medium text-gray-700 dark:text-gray-300">
					Number of words
				</label>
				<input
					id="quiz-count"
					type="number"
					inputMode="numeric"
					min={1}
					max={MAX_WORD_COUNT}
					step={1}
					value={count}
					onChange={(e) => onCountChange(e.target.value)}
					aria-invalid={!valid}
					aria-describedby="quiz-count-hint"
					className="w-28 rounded-lg border border-gray-300 px-3 py-2 text-sm outline-none focus:border-indigo-500 aria-invalid:border-red-400 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-100"
				/>
				<p id="quiz-count-hint" className="mt-1 text-xs text-gray-400 dark:text-gray-500">
					1 to {MAX_WORD_COUNT}. A smaller dictionary is quizzed whole.
				</p>
			</div>

			<p className="text-xs text-gray-400 dark:text-gray-500">English → Japanese</p>

			{error && (
				<p role="alert" className="text-sm text-red-600 dark:text-red-400">
					{error}
				</p>
			)}

			<div className="border-t border-gray-100 pt-4 dark:border-gray-800">
				<button
					type="submit"
					disabled={!valid || loading}
					className="flex w-full items-center justify-center gap-2 rounded-xl bg-indigo-600 py-3 text-sm font-medium text-white hover:bg-indigo-700 disabled:opacity-50"
				>
					<Play size={16} aria-hidden="true" />
					{loading ? "Loading words…" : "Start"}
				</button>
			</div>
		</form>
	);
}
