// Skeleton shown while a grammar page loads, shaped like the page (the count and pager, then
// topic cards). The title above it is in the layout and stays on screen.
export default function Loading() {
	return (
		<div className="animate-pulse" aria-busy="true" aria-label="Loading grammar">
			<div className="mb-4 flex min-h-7 items-center justify-between gap-4">
				<div className="h-4 w-20 rounded bg-gray-200 dark:bg-gray-800" />
				<div className="flex gap-1">
					<div className="h-6 w-6 rounded-lg bg-gray-200 dark:bg-gray-800" />
					<div className="h-6 w-6 rounded-lg bg-gray-200 dark:bg-gray-800" />
				</div>
			</div>

			<div className="space-y-4">
				{Array.from({ length: 3 }).map((_, i) => (
					<div
						key={i}
						className="overflow-hidden rounded-2xl border border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900"
					>
						<div className="flex h-12 items-center bg-gray-50 px-4 dark:bg-gray-800/50">
							<div className="h-4 w-40 rounded bg-gray-200 dark:bg-gray-800" />
						</div>
						{Array.from({ length: 3 }).map((_, j) => (
							<div key={j} className="flex items-center gap-3 border-t border-gray-100 px-4 py-3 dark:border-gray-800">
								<div className="h-4 w-4 rounded bg-gray-200 dark:bg-gray-800" />
								<div className="h-4 flex-1 rounded bg-gray-200 dark:bg-gray-800" />
								<div className="h-4 flex-1 rounded bg-gray-200 dark:bg-gray-800" />
							</div>
						))}
					</div>
				))}
			</div>
		</div>
	);
}
