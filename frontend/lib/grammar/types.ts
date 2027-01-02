// Shapes returned by the backend's /api/grammar. They mirror its model.GrammarTopic and grammar
// service types; dates arrive as ISO strings.

/** One rule of a topic: a question and its answer. position counts from 1. */
export interface GrammarEntry {
	id: string;
	position: number;
	question: string;
	answer: string;
	createdAt: string;
	updatedAt: string;
}

/** One topic, such as "Past tense", with all of its entries in position order. */
export interface GrammarTopic {
	id: string;
	name: string;
	entries: GrammarEntry[];
	createdAt: string;
	updatedAt: string;
}

/** One page of topics, oldest first. Page counts from 1; totalPages is 0 when there are none. */
export interface GrammarPage {
	topics: GrammarTopic[];
	page: number;
	pageSize: number;
	total: number;
	totalPages: number;
}
