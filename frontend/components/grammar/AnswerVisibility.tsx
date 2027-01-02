"use client";

import { createContext, useContext, useState, useSyncExternalStore } from "react";

// Revision mode for the grammar page: answers can be hidden, then revealed one entry or one topic
// at a time. The provider sits in the grammar layout, which stays mounted while you change page,
// so the mode carries across pages; it's also kept in localStorage, so it survives leaving the
// page or reloading it.

interface AnswerVisibility {
	/** Whether answers are hidden (revision mode) */
	hidden: boolean;
	/** Turns revision mode on or off. Either way, every entry starts hidden again next time. */
	setHidden: (hidden: boolean) => void;
	/** Whether this entry's answer shows: always when not hidden, else once revealed */
	isShown: (entryId: string) => boolean;
	/** Reveals these entries' answers while hidden */
	reveal: (entryIds: string[]) => void;
	/** Hides these entries' answers again */
	conceal: (entryIds: string[]) => void;
}

// Without a provider (e.g. a topic rendered on its own) every answer shows
const AnswerVisibilityContext = createContext<AnswerVisibility>({
	hidden: false,
	setHidden: () => {},
	isShown: () => true,
	reveal: () => {},
	conceal: () => {},
});

const STORAGE_KEY = "grammar-hide-answers";

// localStorage as an external store. The "storage" event only fires in other tabs, so changes
// made here notify the listeners directly.
const listeners = new Set<() => void>();

function subscribe(onChange: () => void) {
	listeners.add(onChange);
	window.addEventListener("storage", onChange);
	return () => {
		listeners.delete(onChange);
		window.removeEventListener("storage", onChange);
	};
}

function getSnapshot(): boolean {
	try {
		return localStorage.getItem(STORAGE_KEY) === "1";
	} catch {
		return false; // storage blocked (e.g. some private modes): start with answers showing
	}
}

// The server can't see localStorage, so the first paint after a full reload shows the answers
// until the browser takes over; moving between pages doesn't repaint from the server's view.
const getServerSnapshot = () => false;

function store(hidden: boolean) {
	try {
		if (hidden) localStorage.setItem(STORAGE_KEY, "1");
		else localStorage.removeItem(STORAGE_KEY);
	} catch {
		// Not saved, but the listeners below still update this tab
	}
	listeners.forEach((listener) => listener());
}

export function AnswerVisibilityProvider({ children }: { children: React.ReactNode }) {
	const hidden = useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot);
	const [revealed, setRevealed] = useState<ReadonlySet<string>>(new Set());

	const value: AnswerVisibility = {
		hidden,
		setHidden(next) {
			setRevealed(new Set());
			store(next);
		},
		isShown: (entryId) => !hidden || revealed.has(entryId),
		reveal(entryIds) {
			setRevealed((prev) => new Set([...prev, ...entryIds]));
		},
		conceal(entryIds) {
			setRevealed((prev) => {
				const next = new Set(prev);
				entryIds.forEach((id) => next.delete(id));
				return next;
			});
		},
	};

	return <AnswerVisibilityContext value={value}>{children}</AnswerVisibilityContext>;
}

export function useAnswerVisibility() {
	return useContext(AnswerVisibilityContext);
}
