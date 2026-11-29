// Skeleton shown while a dictionary page loads, shaped like the page (header, then the table
// on desktop or the card list on mobile).
export default function Loading() {
	return (
		<div className="mx-auto max-w-5xl animate-pulse px-4 py-8" aria-busy="true" aria-label="Loading dictionary">
			<div className="mb-6 flex items-center justify-between gap-4">
				<div className="flex items-center gap-2">
					<div className="h-6 w-6 rounded bg-gray-200 dark:bg-gray-800" />
					<div className="h-7 w-28 rounded bg-gray-200 dark:bg-gray-800" />
					<div className="h-5 w-8 rounded-full bg-gray-200 dark:bg-gray-800" />
				</div>
				<div className="flex gap-1">
					<div className="h-6 w-6 rounded-lg bg-gray-200 dark:bg-gray-800" />
					<div className="h-6 w-6 rounded-lg bg-gray-200 dark:bg-gray-800" />
				</div>
			</div>

			<div className="hidden overflow-hidden rounded-2xl border border-gray-200 bg-white sm:block dark:border-gray-800 dark:bg-gray-900">
				<div className="h-10 bg-gray-100 dark:bg-gray-800" />
				{Array.from({ length: 8 }).map((_, i) => (
					<div key={i} className="flex items-center gap-4 border-t border-gray-100 px-4 py-3 dark:border-gray-800">
						<div className="h-4 w-1/4 rounded bg-gray-200 dark:bg-gray-800" />
						<div className="h-4 w-1/4 rounded bg-gray-200 dark:bg-gray-800" />
						<div className="h-4 flex-1 rounded bg-gray-200 dark:bg-gray-800" />
						<div className="h-4 w-16 rounded bg-gray-200 dark:bg-gray-800" />
						<div className="h-4 w-12 rounded bg-gray-200 dark:bg-gray-800" />
					</div>
				))}
			</div>

			<div className="divide-y divide-gray-100 rounded-2xl border border-gray-200 bg-white sm:hidden dark:divide-gray-800 dark:border-gray-800 dark:bg-gray-900">
				{Array.from({ length: 6 }).map((_, i) => (
					<div key={i} className="space-y-2 px-4 py-4">
						<div className="h-5 w-1/2 rounded bg-gray-200 dark:bg-gray-800" />
						<div className="h-4 w-2/3 rounded bg-gray-200 dark:bg-gray-800" />
					</div>
				))}
			</div>
		</div>
	);
}
