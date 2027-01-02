import type { GrammarTopic as Topic } from "@/lib/grammar/types";
import { GrammarAnswer, TopicRevealButton } from "./AnswerControls";

/**
 * The letter an entry is listed under: a to z, then aa, ab... like spreadsheet columns, so a topic
 * never runs out. index counts from 0.
 */
export function entryLabel(index: number): string {
	let label = "";
	for (let n = index + 1; n > 0; n = Math.floor((n - 1) / 26)) {
		label = String.fromCharCode(97 + ((n - 1) % 26)) + label;
	}
	return label;
}

// One topic of the grammar collection: its number and name, then its entries lettered a, b, c...
// with the question on the left and the answer on the right. While answers are hidden (see
// AnswerVisibility), each answer is a reveal button and the header can reveal them all.
export default function GrammarTopic({ topic, number }: {
	topic: Topic;
	/** The topic's number in the whole collection, counting from 1, not just on this page */
	number: number;
}) {
	const headingId = `grammar-topic-${topic.id}`;
	return (
		<section
			aria-labelledby={headingId}
			className="overflow-hidden rounded-2xl border border-gray-200 bg-white dark:border-gray-700 dark:bg-gray-900"
		>
			<div className="flex items-center gap-2 border-b border-gray-100 bg-gray-50 px-4 py-3 dark:border-gray-800 dark:bg-gray-800/50">
				<h2 id={headingId} className="font-semibold text-gray-900 dark:text-gray-100">
					<span className="text-gray-400 tabular-nums dark:text-gray-500">{number}.</span> {topic.name}
				</h2>
				<TopicRevealButton topicName={topic.name} entryIds={topic.entries.map((entry) => entry.id)} />
			</div>
			{topic.entries.length === 0 ? (
				<p className="px-4 py-3 text-sm text-gray-500 dark:text-gray-400">No entries yet.</p>
			) : (
				<ol className="divide-y divide-gray-100 dark:divide-gray-800">
					{topic.entries.map((entry, i) => (
						<li key={entry.id} className="grid grid-cols-[1.5rem_1fr_1fr] gap-x-3 px-4 py-2.5 text-sm">
							<span className="text-gray-400 dark:text-gray-500">{entryLabel(i)}</span>
							<span className="min-w-0 wrap-break-word text-gray-700 dark:text-gray-300">{entry.question}</span>
							<span className="min-w-0 wrap-break-word border-l border-gray-200 pl-3 font-medium text-gray-900 dark:border-gray-700 dark:text-gray-100">
								<GrammarAnswer entryId={entry.id} answer={entry.answer} />
							</span>
						</li>
					))}
				</ol>
			)}
		</section>
	);
}
