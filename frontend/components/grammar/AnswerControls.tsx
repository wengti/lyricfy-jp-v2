"use client";

import { Eye, EyeOff } from "lucide-react";
import { useAnswerVisibility } from "./AnswerVisibility";

// The buttons of revision mode (see AnswerVisibility): the page-wide toggle, each entry's answer
// (a reveal button while hidden), and each topic's reveal-all / hide-all.

/** Turns revision mode on and off for every page of the grammar. */
export function HideAnswersToggle() {
	const { hidden, setHidden } = useAnswerVisibility();
	const Icon = hidden ? EyeOff : Eye;
	return (
		<button
			type="button"
			onClick={() => setHidden(!hidden)}
			aria-pressed={hidden}
			className={`flex items-center gap-1.5 rounded-lg border px-2 py-1 text-xs font-medium transition-colors ${
				hidden
					? "border-indigo-300 bg-indigo-50 text-indigo-700 dark:border-indigo-700 dark:bg-indigo-900/30 dark:text-indigo-300"
					: "border-gray-300 text-gray-600 hover:bg-gray-100 dark:border-gray-600 dark:text-gray-400 dark:hover:bg-gray-800"
			}`}
		>
			<Icon size={14} />
			Hide answers
		</button>
	);
}

/** An entry's answer, or while hidden a button that reveals it. */
export function GrammarAnswer({ entryId, answer }: { entryId: string; answer: string }) {
	const { isShown, reveal } = useAnswerVisibility();
	if (isShown(entryId)) return <>{answer}</>;
	return (
		<button
			type="button"
			onClick={() => reveal([entryId])}
			className="w-full rounded-md border border-dashed border-gray-300 px-2 py-0.5 text-left text-xs font-normal text-gray-400 hover:border-indigo-300 hover:bg-indigo-50 hover:text-indigo-600 dark:border-gray-600 dark:text-gray-500 dark:hover:border-indigo-700 dark:hover:bg-indigo-900/30 dark:hover:text-indigo-300"
		>
			Reveal
		</button>
	);
}

/**
 * While answers are hidden, reveals every answer of a topic, or hides them again once all are
 * showing. Nothing while answers are shown.
 */
export function TopicRevealButton({ topicName, entryIds }: { topicName: string; entryIds: string[] }) {
	const { hidden, isShown, reveal, conceal } = useAnswerVisibility();
	if (!hidden || entryIds.length === 0) return null;

	const allShown = entryIds.every(isShown);
	return (
		<button
			type="button"
			onClick={() => (allShown ? conceal(entryIds) : reveal(entryIds))}
			aria-label={`${allShown ? "Hide" : "Reveal"} all answers in ${topicName}`}
			className="ml-auto flex shrink-0 items-center gap-1 rounded-md px-2 py-1 text-xs font-medium text-indigo-600 hover:bg-indigo-50 dark:text-indigo-400 dark:hover:bg-indigo-900/30"
		>
			{allShown ? <EyeOff size={14} /> : <Eye size={14} />}
			{allShown ? "Hide all" : "Reveal all"}
		</button>
	);
}
