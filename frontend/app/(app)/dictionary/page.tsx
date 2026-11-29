import { redirect } from "next/navigation";
import { BookOpen } from "lucide-react";
import { DictionaryEntryCard, DictionaryEntryRow } from "@/components/dictionary/DictionaryEntry";
import Pagination, { pageHref } from "@/components/dictionary/Pagination";
import { getDictionaryPage, parsePageParam } from "@/lib/dictionary/api";

// Browse the dictionary a page at a time, newest first. The page number lives in the URL
// (?page=N) so pages can be linked to and the back button works.
export default async function DictionaryPage({
	searchParams,
}: {
	searchParams: Promise<{ [key: string]: string | string[] | undefined }>;
}) {
	const requested = parsePageParam((await searchParams).page);
	const { entries, page, total, totalPages } = await getDictionaryPage(requested);

	// Past the last page (e.g. a stale link after entries were deleted): show the last page instead
	if (entries.length === 0 && totalPages > 0) {
		redirect(pageHref(totalPages));
	}

	return (
		<div className="mx-auto max-w-5xl px-4 py-8">
			<div className="mb-6 flex items-center justify-between gap-4">
				<div className="flex items-center gap-2">
					<BookOpen size={22} className="text-indigo-600 dark:text-indigo-400" />
					<h1 className="text-xl font-bold text-gray-900 dark:text-gray-100">Dictionary</h1>
					<span
						className="rounded-full bg-gray-100 px-2 py-0.5 text-xs text-gray-500 dark:bg-gray-800 dark:text-gray-400"
						aria-label={`${total} ${total === 1 ? "entry" : "entries"}`}
					>
						{total}
					</span>
				</div>
				<Pagination page={page} totalPages={totalPages} compact />
			</div>

			{total === 0 ? (
				<div className="rounded-2xl border border-dashed border-gray-200 py-16 text-center dark:border-gray-700">
					<BookOpen size={32} className="mx-auto mb-3 text-gray-300 dark:text-gray-600" />
					<p className="text-sm text-gray-500 dark:text-gray-400">Your dictionary is empty.</p>
				</div>
			) : (
				<>
					{/* Mobile: card list */}
					<ul className="divide-y divide-gray-100 rounded-2xl border border-gray-200 bg-white sm:hidden dark:divide-gray-800 dark:border-gray-700 dark:bg-gray-900">
						{entries.map((entry) => (
							<DictionaryEntryCard key={entry.id} entry={entry} />
						))}
					</ul>

					{/* Desktop: table */}
					<div className="hidden overflow-hidden rounded-2xl border border-gray-200 bg-white sm:block dark:border-gray-700 dark:bg-gray-900">
						<table className="w-full text-left">
							<thead className="border-b border-gray-100 bg-gray-50 text-xs font-medium tracking-wide text-gray-500 uppercase dark:border-gray-800 dark:bg-gray-800/50 dark:text-gray-400">
								<tr>
									<th className="px-4 py-3">Japanese</th>
									<th className="px-4 py-3">English</th>
									<th className="px-4 py-3">Example</th>
									<th className="px-4 py-3">Score</th>
									<th className="w-40 px-4 py-3">Source / Tags</th>
								</tr>
							</thead>
							<tbody>
								{entries.map((entry) => (
									<DictionaryEntryRow key={entry.id} entry={entry} />
								))}
							</tbody>
						</table>
					</div>

					<Pagination page={page} totalPages={totalPages} />
				</>
			)}
		</div>
	);
}
