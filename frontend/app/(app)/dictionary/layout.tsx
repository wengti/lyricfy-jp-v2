import { Suspense } from "react";
import { BookOpen } from "lucide-react";
import AddWordButton from "@/components/dictionary/AddWordButton";
import SearchBar, { SearchBarFallback } from "@/components/dictionary/SearchBar";

// The title and search bar stay on screen while the page under them (the entries) reloads for
// each search or page change. A layout isn't re-rendered when only the URL's query changes, so
// the search input keeps its focus and text.
export default function DictionaryLayout({ children }: { children: React.ReactNode }) {
	return (
		<div className="mx-auto max-w-5xl px-4 py-8">
			<div className="mb-4 flex items-center gap-2">
				<BookOpen size={22} className="text-indigo-600 dark:text-indigo-400" />
				<h1 className="text-xl font-bold text-gray-900 dark:text-gray-100">Dictionary</h1>
				<AddWordButton />
			</div>
			{/* useSearchParams has no URL to read while prerendering, so the bar waits for the request */}
			<Suspense fallback={<SearchBarFallback />}>
				<SearchBar />
			</Suspense>
			{children}
		</div>
	);
}
