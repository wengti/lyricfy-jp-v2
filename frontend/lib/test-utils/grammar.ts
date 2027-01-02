import type { GrammarEntry, GrammarPage, GrammarTopic } from "@/lib/grammar/types";

// Fixtures for tests that render grammar data.

/** An entry; override any field. */
export function makeGrammarEntry(overrides: Partial<GrammarEntry> = {}): GrammarEntry {
	return {
		id: "e1",
		position: 1,
		question: "るverb (ichidan)",
		answer: "た",
		createdAt: "2026-04-01T00:00:00Z",
		updatedAt: "2026-04-01T00:00:00Z",
		...overrides,
	};
}

/** A topic with one entry; override any field. */
export function makeGrammarTopic(overrides: Partial<GrammarTopic> = {}): GrammarTopic {
	return {
		id: "t1",
		name: "Past tense",
		entries: [makeGrammarEntry()],
		createdAt: "2026-04-01T00:00:00Z",
		updatedAt: "2026-04-01T00:00:00Z",
		...overrides,
	};
}

/** A page of topics; override any field. */
export function makeGrammarPage(overrides: Partial<GrammarPage> = {}): GrammarPage {
	return { topics: [], page: 1, pageSize: 10, total: 0, totalPages: 0, ...overrides };
}
