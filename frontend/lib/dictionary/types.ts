// Shapes returned by GET /api/dictionary. They mirror the backend's model.DictionaryEntry and
// dictionary service Page; dates arrive as ISO strings.

/** One piece of an example sentence. reading is null for kana and punctuation. */
export interface FuriganaSegment {
	original: string;
	reading: string | null;
}

export interface DictionaryEntry {
	id: string;
	japaneseText: string;
	hiragana: string;
	englishTranslation: string;
	exampleJapanese: string | null;
	exampleFurigana: FuriganaSegment[] | null;
	exampleEnglish: string | null;
	sourceSong: string | null;
	sourceArtist: string | null;
	sourceLyricsLine: string | null;
	tags: string[];
	attemptCount: number;
	successCount: number;
	lastAttemptedAt: string | null;
	createdAt: string;
	updatedAt: string;
}

/** One page of the dictionary. Page counts from 1; totalPages is 0 when the dictionary is empty. */
export interface DictionaryPage {
	entries: DictionaryEntry[];
	page: number;
	pageSize: number;
	total: number;
	totalPages: number;
}
