// Skeleton shown while a dictionary page loads, shaped like the page (the count and pager, then
// the table on desktop or the card list on mobile). The title and search bar above it are in the
// layout and stay on screen.
export default function Loading() {
	return (
		<div className="animate-pulse" aria-busy="true" aria-label="Loading dictionary">
			<div className="mb-4 flex min-h-7 items-center justify-between gap-4">
				<div className="h-4 w-24 rounded bg-gray-200 dark:bg-gray-800" />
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
