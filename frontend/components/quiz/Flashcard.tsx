"use client";

import { useState } from "react";
import { CheckCircle, XCircle } from "lucide-react";
import { ExampleSentence } from "@/components/dictionary/DictionaryEntry";
import type { DictionaryEntry } from "@/lib/dictionary/types";

interface Props {
	entry: DictionaryEntry;
	/** Whether this word already has an answer; its card then shows no answer buttons */
	answered: boolean;
	onAnswer: (correct: boolean) => void;
}

// One English → Japanese flashcard: the English on the front, and on the back the Japanese with
// its reading and example sentence. Clicking the card flips it, as in v1. Each face is its own
// button, so the card works from the keyboard; the face turned away is inert. Give it a key per
// word so a new word starts face up.
export default function Flashcard({ entry, answered, onAnswer }: Props) {
	const [flipped, setFlipped] = useState(false);
	const flip = () => setFlipped((f) => !f);

	return (
		<div className="mx-auto h-80 w-full max-w-sm perspective-[1000px]">
			<div
				className={`relative h-full w-full transition-transform duration-500 transform-3d ${flipped ? "rotate-y-180" : ""}`}
			>
				{/* Front */}
				<button
					type="button"
					onClick={flip}
					inert={flipped}
					aria-label={`${entry.englishTranslation}. Show the Japanese`}
					className="absolute inset-0 flex flex-col items-center justify-center rounded-2xl border border-gray-200 bg-white shadow-md backface-hidden dark:border-gray-700 dark:bg-gray-900"
				>
					<span className="px-6 text-center text-3xl font-bold text-gray-900 dark:text-gray-100">
						{entry.englishTranslation}
					</span>
					<span className="mt-6 text-xs text-gray-300 dark:text-gray-600">Tap to reveal</span>
				</button>

				{/* Back */}
				<div
					inert={!flipped}
					className="absolute inset-0 flex rotate-y-180 flex-col rounded-2xl border border-indigo-100 bg-indigo-50 shadow-md backface-hidden dark:border-indigo-800 dark:bg-indigo-900/30"
				>
					<button
						type="button"
						onClick={flip}
						aria-label="Show the English again"
						className="flex min-h-0 flex-1 flex-col items-center justify-center overflow-y-auto px-6 pt-4 text-center"
					>
						<span className="mb-2 text-sm text-indigo-400 dark:text-indigo-500">{entry.englishTranslation}</span>
						<span className="text-3xl font-bold text-indigo-900 dark:text-indigo-100">{entry.japaneseText}</span>
						{entry.hiragana !== entry.japaneseText && (
							<span className="mt-1 text-base text-indigo-500 dark:text-indigo-400">{entry.hiragana}</span>
						)}
						{entry.exampleJapanese && (
							<span className="mt-4 block">
								<span className="block text-base leading-loose text-indigo-700 dark:text-indigo-300">
									<ExampleSentence text={entry.exampleJapanese} furigana={entry.exampleFurigana} />
								</span>
								{entry.exampleEnglish && (
									<span className="block text-xs text-indigo-400 dark:text-indigo-500">{entry.exampleEnglish}</span>
								)}
							</span>
						)}
					</button>

					<div className="flex justify-center gap-3 py-4">
						{answered ? (
							<p className="py-1.5 text-xs text-indigo-400 dark:text-indigo-500">Already answered</p>
						) : (
							<>
								<button
									type="button"
									onClick={() => onAnswer(false)}
									className="flex items-center gap-1.5 rounded-lg border border-red-200 bg-red-50 px-4 py-1.5 text-xs font-medium text-red-600 hover:bg-red-100 dark:border-red-800 dark:bg-red-900/40 dark:text-red-400 dark:hover:bg-red-900/60"
								>
									<XCircle size={13} aria-hidden="true" />
									Missed
								</button>
								<button
									type="button"
									onClick={() => onAnswer(true)}
									className="flex items-center gap-1.5 rounded-lg border border-green-200 bg-green-50 px-4 py-1.5 text-xs font-medium text-green-700 hover:bg-green-100 dark:border-green-800 dark:bg-green-900/40 dark:text-green-400 dark:hover:bg-green-900/60"
								>
									<CheckCircle size={13} aria-hidden="true" />
									Got it!
								</button>
							</>
						)}
					</div>
				</div>
			</div>
		</div>
	);
}
