import { ScrollText } from "lucide-react";

// The title stays on screen while the page under it (the topics) reloads for each page change.
export default function GrammarLayout({ children }: { children: React.ReactNode }) {
	return (
		<div className="mx-auto max-w-5xl px-4 py-8">
			<div className="mb-4 flex items-center gap-2">
				<ScrollText size={22} className="text-indigo-600 dark:text-indigo-400" />
				<h1 className="text-xl font-bold text-gray-900 dark:text-gray-100">Grammar</h1>
			</div>
			{children}
		</div>
	);
}
