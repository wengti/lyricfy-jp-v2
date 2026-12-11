"use server";

import { refresh } from "next/cache";
import { cookies } from "next/headers";
import { apiFetch, BackendUnavailableError } from "@/lib/api/client";
import type { DictionaryEntry, NewEntry } from "@/lib/dictionary/types";
import { SESSION_COOKIE } from "@/lib/session/cookie";

const SESSION_EXPIRED = "Your session has expired. Please log in again.";

/**
 * Adds a word to the dictionary and reloads the list. Returns a message to show the user if it
 * couldn't. An expired session is a message too, not a redirect, so what they typed isn't lost.
 */
export async function addEntry(entry: NewEntry): Promise<{ error: string | null }> {
	const token = (await cookies()).get(SESSION_COOKIE)?.value;
	if (!token) return { error: SESSION_EXPIRED };

	let result;
	try {
		result = await apiFetch<DictionaryEntry>("/api/dictionary", { method: "POST", body: entry, token });
	} catch (err) {
		if (err instanceof BackendUnavailableError) {
			return { error: "Can't reach the server. Please try again in a moment." };
		}
		throw err;
	}

	if (!result.ok) {
		switch (result.status) {
			case 400:
				return { error: "Please fill in the Japanese, hiragana and English." };
			case 401:
				return { error: SESSION_EXPIRED };
			case 409:
				return { error: "This word is already in your dictionary." };
			default:
				return { error: "Something went wrong. Please try again." };
		}
	}

	refresh();
	return { error: null };
}
