"use server";

import { revalidatePath } from "next/cache";
import { cookies } from "next/headers";
import { apiFetch, BackendUnavailableError } from "@/lib/api/client";
import type { DictionaryEntry } from "@/lib/dictionary/types";
import { MAX_WORD_COUNT, type QuizMode, type QuizResult } from "@/lib/quiz/types";
import { SESSION_COOKIE } from "@/lib/session/cookie";

const SESSION_EXPIRED = "Your session has expired. Please log in again.";
const UNREACHABLE = "Can't reach the server. Please try again in a moment.";
const FAILED = "Something went wrong. Please try again.";

type Loaded = { words: DictionaryEntry[]; error: null } | { words: null; error: string };

/**
 * Picks the words for a new quiz: count of them, at random or the newest. A dictionary with
 * fewer words comes back whole, and an empty one as an empty list. Returns a message to show
 * the user if it couldn't.
 */
export async function loadQuizWords(mode: QuizMode, count: number): Promise<Loaded> {
	const token = (await cookies()).get(SESSION_COOKIE)?.value;
	if (!token) return { words: null, error: SESSION_EXPIRED };

	const query = new URLSearchParams({ mode, count: String(count) });
	let result;
	try {
		result = await apiFetch<DictionaryEntry[]>(`/api/quiz/words?${query}`, { token });
	} catch (err) {
		if (err instanceof BackendUnavailableError) return { words: null, error: UNREACHABLE };
		throw err;
	}

	if (!result.ok) {
		switch (result.status) {
			case 400:
				return { words: null, error: `Choose between 1 and ${MAX_WORD_COUNT} words.` };
			case 401:
				return { words: null, error: SESSION_EXPIRED };
			default:
				return { words: null, error: FAILED };
		}
	}
	return { words: result.data, error: null };
}

/**
 * Saves the answers of a finished quiz to each word's attempt and success counts. Only a quiz
 * the user completed is saved. Returns a message to show the user if it couldn't, so they can
 * try again without losing their answers.
 */
export async function saveQuizResults(results: QuizResult[]): Promise<{ error: string | null }> {
	const token = (await cookies()).get(SESSION_COOKIE)?.value;
	if (!token) return { error: SESSION_EXPIRED };

	let result;
	try {
		result = await apiFetch<{ recorded: number }>("/api/quiz/results", {
			method: "POST",
			body: { results },
			token,
		});
	} catch (err) {
		if (err instanceof BackendUnavailableError) return { error: UNREACHABLE };
		throw err;
	}

	if (!result.ok) {
		return { error: result.status === 401 ? SESSION_EXPIRED : "Couldn't save your results. Please try again." };
	}

	// The dictionary shows each word's score: don't let the browser show it from before the quiz
	revalidatePath("/dictionary");
	return { error: null };
}
