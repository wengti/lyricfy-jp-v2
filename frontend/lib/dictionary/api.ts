import "server-only";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { apiFetch } from "@/lib/api/client";
import { SESSION_COOKIE, SESSION_EXPIRED_PATH } from "@/lib/session/cookie";
import type { DictionaryPage } from "./types";

/**
 * Fetches one page of the dictionary for the logged-in user, newest first. A non-empty search
 * keeps only entries whose Japanese, reading or English contains it (the backend ignores case).
 *
 * The page is already behind requireSession, so a 401 here means the session expired in
 * between: it goes to SESSION_EXPIRED_PATH like requireSession does. Other errors throw.
 */
export async function getDictionaryPage(page: number, search = ""): Promise<DictionaryPage> {
	const token = (await cookies()).get(SESSION_COOKIE)?.value;
	if (!token) {
		redirect("/");
	}

	const query = new URLSearchParams({ page: String(page) });
	if (search) query.set("search", search);
	const result = await apiFetch<DictionaryPage>(`/api/dictionary?${query}`, { token });
	if (!result.ok) {
		if (result.status === 401) {
			redirect(SESSION_EXPIRED_PATH);
		}
		throw new Error(`Loading the dictionary failed: ${result.status} ${result.error}`);
	}
	return result.data;
}

/** Reads ?page= from the URL. Anything that isn't a whole number from 1 up means page 1. */
export function parsePageParam(value: string | string[] | undefined): number {
	const raw = Array.isArray(value) ? value[0] : value;
	if (!raw || !/^\d+$/.test(raw)) return 1;
	const page = Number(raw);
	return page >= 1 && Number.isSafeInteger(page) ? page : 1;
}

/** Reads ?q= from the URL: the search text, trimmed. Absent means no search. */
export function parseSearchParam(value: string | string[] | undefined): string {
	const raw = Array.isArray(value) ? value[0] : value;
	return raw?.trim() ?? "";
}
