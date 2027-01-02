import "server-only";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { apiFetch } from "@/lib/api/client";
import { SESSION_COOKIE, SESSION_EXPIRED_PATH } from "@/lib/session/cookie";
import type { GrammarPage } from "./types";

/**
 * Fetches one page of grammar topics for the logged-in user, oldest first, each with all of its
 * entries.
 *
 * The page is already behind requireSession, so a 401 here means the session expired in
 * between: it goes to SESSION_EXPIRED_PATH like requireSession does. Other errors throw.
 */
export async function getGrammarPage(page: number): Promise<GrammarPage> {
	const token = (await cookies()).get(SESSION_COOKIE)?.value;
	if (!token) {
		redirect("/");
	}

	const query = new URLSearchParams({ page: String(page) });
	const result = await apiFetch<GrammarPage>(`/api/grammar?${query}`, { token });
	if (!result.ok) {
		if (result.status === 401) {
			redirect(SESSION_EXPIRED_PATH);
		}
		throw new Error(`Loading the grammar failed: ${result.status} ${result.error}`);
	}
	return result.data;
}
