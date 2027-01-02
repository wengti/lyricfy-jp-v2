import { redirect } from "next/navigation";
import { ScrollText } from "lucide-react";
import Pagination, { pageHref } from "@/components/dictionary/Pagination";
import { HideAnswersToggle } from "@/components/grammar/AnswerControls";
import GrammarTopic from "@/components/grammar/GrammarTopic";
import { parsePageParam } from "@/lib/dictionary/api";
import { getGrammarPage } from "@/lib/grammar/api";

const PATH = "/grammar";

// Browse the grammar collection a page of topics at a time, oldest first, each topic with all of
// its entries. The page number lives in the URL (?page=N) so it can be linked to and the back
// button works. The title is in the layout.
export default async function GrammarPage({
	searchParams,
}: {
	searchParams: Promise<{ [key: string]: string | string[] | undefined }>;
}) {
	const params = await searchParams;
	const { topics, page, pageSize, total, totalPages } = await getGrammarPage(parsePageParam(params.page));

	// Past the last page (e.g. a stale link after topics were deleted): show the last page instead
	if (topics.length === 0 && totalPages > 0) {
		redirect(pageHref(totalPages, "", PATH));
	}

	return (
		<>
			<div className="mb-4 flex min-h-7 items-center justify-between gap-4">
				<p className="text-sm text-gray-500 dark:text-gray-400">
					{total} {total === 1 ? "topic" : "topics"}
				</p>
				{total > 0 && (
					<div className="flex items-center gap-2">
						<HideAnswersToggle />
						<Pagination page={page} totalPages={totalPages} path={PATH} compact />
					</div>
				)}
			</div>

			{total === 0 ? (
				<div className="rounded-2xl border border-dashed border-gray-200 py-16 text-center dark:border-gray-700">
					<ScrollText size={32} className="mx-auto mb-3 text-gray-300 dark:text-gray-600" />
					<p className="text-sm text-gray-500 dark:text-gray-400">Your grammar collection is empty.</p>
				</div>
			) : (
				<>
					<div className="space-y-4">
						{topics.map((topic, i) => (
							<GrammarTopic key={topic.id} topic={topic} number={(page - 1) * pageSize + i + 1} />
						))}
					</div>
					<Pagination page={page} totalPages={totalPages} path={PATH} />
				</>
			)}
		</>
	);
}
