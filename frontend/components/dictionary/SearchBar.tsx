"use client";

import { useEffect, useRef, useState, useTransition } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { LoaderCircle, Search, X } from "lucide-react";
import { pageHref } from "./Pagination";

// Search box for the dictionary. The search lives in the URL (?q=), so the page renders the
// results on the server and a search can be linked to. Typing updates the URL after a short
// pause rather than on every keystroke; Enter searches at once.
//
// It sits in the dictionary layout, not the page: the page is swapped for its loading skeleton
// while results load, and the input must stay mounted so it keeps focus as you type.

/** How long typing must pause before the search runs */
export const SEARCH_DEBOUNCE_MS = 300;

export default function SearchBar() {
	const router = useRouter();
	const urlQuery = useSearchParams().get("q")?.trim() ?? "";
	const [value, setValue] = useState(urlQuery);
	// Searches this box has sent that the URL hasn't reached yet, oldest first. There can be
	// several: you can type more and pause again before the first one's results arrive.
	const [inFlight, setInFlight] = useState<string[]>([]);
	// The URL's search when this box last looked, to notice when it changes
	const [lastUrlQuery, setLastUrlQuery] = useState(urlQuery);
	const [pending, startTransition] = useTransition();
	const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

	if (urlQuery !== lastUrlQuery) {
		setLastUrlQuery(urlQuery);
		if (inFlight.includes(urlQuery)) {
			// One of this box's own searches arrived: keep the text, you may have typed more
			// since. Once the newest has arrived, nothing is left on its way.
			if (urlQuery === inFlight.at(-1)) setInFlight([]);
		} else {
			// Something else changed the URL (e.g. the navbar's Dictionary link, which clears
			// the search): show its search
			setValue(urlQuery);
			setInFlight([]);
		}
	}

	useEffect(() => () => clearTimeout(timer.current), []);

	function search(text: string) {
		clearTimeout(timer.current);
		const query = text.trim();
		// Don't search again for what was last asked for
		if (query === (inFlight.at(-1) ?? urlQuery)) return;
		setInFlight((prev) => [...prev, query]);
		// A new search starts again from page 1. replace, not push: the back button should
		// leave the dictionary, not step back through every word typed.
		startTransition(() => router.replace(pageHref(1, query), { scroll: false }));
	}

	function handleChange(text: string) {
		setValue(text);
		clearTimeout(timer.current);
		timer.current = setTimeout(() => search(text), SEARCH_DEBOUNCE_MS);
	}

	return (
		<form
			role="search"
			className="relative mb-4"
			onSubmit={(e) => {
				e.preventDefault();
				search(value);
			}}
		>
			<label htmlFor="dictionary-search" className="sr-only">
				Search the dictionary
			</label>
			<Search
				size={16}
				aria-hidden="true"
				className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-gray-400"
			/>
			<input
				id="dictionary-search"
				type="search"
				value={value}
				onChange={(e) => handleChange(e.target.value)}
				placeholder="Search Japanese, reading or English…"
				autoComplete="off"
				spellCheck={false}
				className="w-full rounded-lg border border-gray-300 bg-white py-2 pr-16 pl-9 text-base outline-none focus:border-indigo-500 focus:ring-2 focus:ring-indigo-200 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-100 dark:placeholder-gray-500 dark:focus:ring-indigo-800 [&::-webkit-search-cancel-button]:hidden"
			/>
			<div className="absolute top-1/2 right-2 flex -translate-y-1/2 items-center gap-1">
				{pending && (
					<LoaderCircle size={16} role="status" aria-label="Searching" className="animate-spin text-gray-400" />
				)}
				{value && (
					<button
						type="button"
						aria-label="Clear search"
						onClick={() => {
							setValue("");
							search("");
						}}
						className="rounded p-1 text-gray-400 hover:bg-gray-100 hover:text-gray-600 dark:hover:bg-gray-700 dark:hover:text-gray-300"
					>
						<X size={14} />
					</button>
				)}
			</div>
		</form>
	);
}

/** Stand-in shown while the search bar loads on a full page load; same size, so nothing jumps. */
export function SearchBarFallback() {
	return <div className="mb-4 h-10.5 rounded-lg border border-gray-300 dark:border-gray-600" aria-hidden="true" />;
}
