"use server";

import { refresh } from "next/cache";
import { cookies } from "next/headers";
import { apiFetch, BackendUnavailableError } from "@/lib/api/client";
import type { DictionaryEntry, NewEntry } from "@/lib/dictionary/types";
import { SESSION_COOKIE } from "@/lib/session/cookie";

type ActionResult = { error: string | null };

const SESSION_EXPIRED = "Your session has expired. Please log in again.";
const MISSING_TEXT = "Please fill in the Japanese, hiragana and English.";
const DUPLICATE = "This word is already in your dictionary.";
const GONE = "This word is no longer in your dictionary.";

/**
 * Sends one change to the backend and reloads the list if it worked. A status in `messages` is
 * explained to the user with that message; `ok` lists the error statuses that count as success.
 * An expired session is a message too, not a redirect, so what the user typed isn't lost.
 */
async function change(
	path: string,
	init: { method: string; body?: unknown },
	messages: Record<number, string>,
	ok: number[] = [],
): Promise<ActionResult> {
	const token = (await cookies()).get(SESSION_COOKIE)?.value;
	if (!token) return { error: SESSION_EXPIRED };

	let result;
	try {
		result = await apiFetch<DictionaryEntry>(path, { ...init, token });
	} catch (err) {
		if (err instanceof BackendUnavailableError) {
			return { error: "Can't reach the server. Please try again in a moment." };
		}
		throw err;
	}

	if (!result.ok && !ok.includes(result.status)) {
		if (result.status === 401) return { error: SESSION_EXPIRED };
		return { error: messages[result.status] ?? "Something went wrong. Please try again." };
	}

	refresh();
	return { error: null };
}

/** Adds a word to the dictionary and reloads the list. Returns a message to show the user if it couldn't. */
export async function addEntry(entry: NewEntry): Promise<ActionResult> {
	return change("/api/dictionary", { method: "POST", body: entry }, { 400: MISSING_TEXT, 409: DUPLICATE });
}

/**
 * Saves the edited details of a word and reloads the list. Fields the form doesn't show (the
 * source song, quiz results) keep their values. Returns a message to show the user if it couldn't.
 */
export async function updateEntry(id: string, entry: NewEntry): Promise<ActionResult> {
	// To the backend, a null field means "leave it as it is", but here it means the readings were
	// dropped (the sentence was edited), so they must be cleared
	const body = { ...entry, exampleFurigana: entry.exampleFurigana ?? [] };
	const result = await change(
		`/api/dictionary/${encodeURIComponent(id)}`,
		{ method: "PATCH", body },
		{ 400: MISSING_TEXT, 404: GONE, 409: DUPLICATE },
	);
	// A word deleted elsewhere: reload, so it disappears from the list behind the modal
	if (result.error === GONE) refresh();
	return result;
}

/**
 * Deletes a word and reloads the list. A word that's already gone counts as deleted. Returns a
 * message to show the user if it couldn't.
 */
export async function deleteEntry(id: string): Promise<ActionResult> {
	return change(`/api/dictionary/${encodeURIComponent(id)}`, { method: "DELETE" }, {}, [404]);
}
