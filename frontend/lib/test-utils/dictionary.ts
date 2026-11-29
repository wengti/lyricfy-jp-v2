import type { DictionaryEntry, DictionaryPage } from "@/lib/dictionary/types";

// Fixtures for tests that render dictionary data.

/** A bare entry (word, reading, translation only); override any field. */
export function makeEntry(overrides: Partial<DictionaryEntry> = {}): DictionaryEntry {
	return {
		id: "1",
		japaneseText: "雨",
		hiragana: "あめ",
		englishTranslation: "rain",
		exampleJapanese: null,
		exampleFurigana: null,
		exampleEnglish: null,
		sourceSong: null,
		sourceArtist: null,
		sourceLyricsLine: null,
		tags: [],
		attemptCount: 0,
		successCount: 0,
		lastAttemptedAt: null,
		createdAt: "2026-04-01T00:00:00Z",
		updatedAt: "2026-04-01T00:00:00Z",
		...overrides,
	};
}

/** A page of the dictionary; override any field. */
export function makePage(overrides: Partial<DictionaryPage> = {}): DictionaryPage {
	return { entries: [], page: 1, pageSize: 20, total: 0, totalPages: 0, ...overrides };
}
