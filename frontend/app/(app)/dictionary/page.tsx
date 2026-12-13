import { redirect } from "next/navigation";
import { BookOpen } from "lucide-react";
import { DictionaryEntryCard, DictionaryEntryRow } from "@/components/dictionary/DictionaryEntry";
import Pagination, { pageHref } from "@/components/dictionary/Pagination";
import { getDictionaryPage, parsePageParam, parseSearchParam } from "@/lib/dictionary/api";

// Browse the dictionary a page at a time, newest first, optionally narrowed by a search. The page
// number and search live in the URL (?page=N&q=...) so they can be linked to and the back button
// works. The title and search bar are in the layout.
export default async function DictionaryPage({
	searchParams,
}: {
	searchParams: Promise<{ [key: string]: string | string[] | undefined }>;
}) {
	const params = await searchParams;
	const requested = parsePageParam(params.page);
	const search = parseSearchParam(params.q);
	const { entries, page, total, totalPages } = await getDictionaryPage(requested, search);

	// Past the last page (e.g. a stale link after entries were deleted): show the last page instead
	if (entries.length === 0 && totalPages > 0) {
		redirect(pageHref(totalPages, search));
	}

	return (
		<>
			<div className="mb-4 flex min-h-7 items-center justify-between gap-4">
				<p className="text-sm text-gray-500 dark:text-gray-400">{countLabel(total, search)}</p>
				<Pagination page={page} totalPages={totalPages} search={search} compact />
			</div>

			{total === 0 ? (
				<div className="rounded-2xl border border-dashed border-gray-200 py-16 text-center dark:border-gray-700">
					<BookOpen size={32} className="mx-auto mb-3 text-gray-300 dark:text-gray-600" />
					<p className="text-sm text-gray-500 dark:text-gray-400">
						{search ? `No entries match “${search}”.` : "Your dictionary is empty."}
					</p>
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
									<th className="w-0 px-2 py-3">
										<span className="sr-only">Actions</span>
									</th>
								</tr>
							</thead>
							<tbody>
								{entries.map((entry) => (
									<DictionaryEntryRow key={entry.id} entry={entry} />
								))}
							</tbody>
						</table>
					</div>

					<Pagination page={page} totalPages={totalPages} search={search} />
				</>
			)}
		</>
	);
}

/** "53 entries" when browsing; "3 matches for “neko”" when searching. */
function countLabel(total: number, search: string): string {
	if (!search) return `${total} ${total === 1 ? "entry" : "entries"}`;
	return `${total} ${total === 1 ? "match" : "matches"} for “${search}”`;
}
