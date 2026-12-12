import type { DictionaryEntry, FuriganaSegment } from "@/lib/dictionary/types";

// One dictionary entry, as a table row on desktop and as a card on mobile. The page renders
// both and hides one with CSS, as v1 did.

/** The example sentence, with readings above the kanji when there are any. */
export function ExampleSentence({ text, furigana }: { text: string; furigana: FuriganaSegment[] | null }) {
	if (!furigana || furigana.length === 0) return <>{text}</>;
	return (
		<>
			{furigana.map((segment, i) =>
				segment.reading ? (
					<ruby key={i}>
						{segment.original}
						<rp>(</rp>
						<rt className="text-xs font-normal">{segment.reading}</rt>
						<rp>)</rp>
					</ruby>
				) : (
					<span key={i}>{segment.original}</span>
				),
			)}
		</>
	);
}

/** Quiz success rate and attempt count; nothing until the word has been quizzed. */
export function ScoreBadge({ attempts, successes }: { attempts: number; successes: number }) {
	if (attempts === 0) return null;
	const pct = Math.round((successes / attempts) * 100);
	const color =
		pct >= 80
			? "text-green-600 dark:text-green-400"
			: pct >= 50
				? "text-yellow-600 dark:text-yellow-400"
				: "text-red-600 dark:text-red-400";
	return (
		<span className={`shrink-0 text-xs font-medium ${color}`}>
			{pct}%<span className="font-normal text-gray-400 dark:text-gray-500"> · {attempts}×</span>
		</span>
	);
}

function source(entry: DictionaryEntry): string | null {
	if (!entry.sourceSong) return null;
	return entry.sourceArtist ? `${entry.sourceSong} — ${entry.sourceArtist}` : entry.sourceSong;
}

function Tag({ name }: { name: string }) {
	return (
		<span className="rounded-full bg-indigo-50 px-2 py-0.5 text-xs font-medium text-indigo-600 dark:bg-indigo-900/30 dark:text-indigo-400">
			{name}
		</span>
	);
}

/** Desktop table row, inside <tbody> on sm+ screens. */
export function DictionaryEntryRow({ entry }: { entry: DictionaryEntry }) {
	const from = source(entry);
	return (
		<tr className="border-b border-gray-100 last:border-b-0 hover:bg-gray-50 dark:border-gray-800 dark:hover:bg-gray-800/50">
			<td className="px-4 py-3">
				<div className="font-medium text-gray-900 dark:text-gray-100">{entry.japaneseText}</div>
				<div className="text-sm text-gray-500 dark:text-gray-400">{entry.hiragana}</div>
			</td>
			<td className="px-4 py-3 text-sm text-gray-700 dark:text-gray-300">{entry.englishTranslation}</td>
			<td className="px-4 py-3">
				{entry.exampleJapanese && (
					<div className="text-sm">
						<div className="text-gray-700 dark:text-gray-300">
							<ExampleSentence text={entry.exampleJapanese} furigana={entry.exampleFurigana} />
						</div>
						{entry.exampleEnglish && (
							<div className="text-gray-400 dark:text-gray-500">{entry.exampleEnglish}</div>
						)}
					</div>
				)}
			</td>
			<td className="px-4 py-3">
				<ScoreBadge attempts={entry.attemptCount} successes={entry.successCount} />
			</td>
			<td className="w-40 max-w-0 px-4 py-3">
				{from && (
					<div className="truncate text-xs text-gray-400 dark:text-gray-500" title={from}>
						{from}
					</div>
				)}
				{entry.tags.length > 0 && (
					<div className="mt-1 flex flex-wrap gap-1">
						{entry.tags.map((tag) => (
							<Tag key={tag} name={tag} />
						))}
					</div>
				)}
			</td>
		</tr>
	);
}

/** Mobile card, stacked in a list on screens narrower than sm. */
export function DictionaryEntryCard({ entry }: { entry: DictionaryEntry }) {
	const from = source(entry);
	return (
		<li className="px-4 py-3">
			<div className="flex flex-wrap items-baseline gap-x-2">
				<span className="font-medium text-gray-900 dark:text-gray-100">{entry.japaneseText}</span>
				<span className="text-sm text-gray-500 dark:text-gray-400">{entry.hiragana}</span>
				<ScoreBadge attempts={entry.attemptCount} successes={entry.successCount} />
			</div>

			<div className="mt-1 text-sm text-gray-700 dark:text-gray-300">{entry.englishTranslation}</div>

			{entry.exampleJapanese && (
				<div className="mt-2 text-sm">
					<div className="text-gray-600 dark:text-gray-300">
						<ExampleSentence text={entry.exampleJapanese} furigana={entry.exampleFurigana} />
					</div>
					{entry.exampleEnglish && <div className="text-gray-400 dark:text-gray-500">{entry.exampleEnglish}</div>}
				</div>
			)}

			{(from || entry.tags.length > 0) && (
				<div className="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1">
					{from && <span className="text-xs text-gray-400 dark:text-gray-500">{from}</span>}
					{entry.tags.map((tag) => (
						<Tag key={tag} name={tag} />
					))}
				</div>
			)}
		</li>
	);
}
