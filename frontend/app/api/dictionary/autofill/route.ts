import { NextResponse, type NextRequest } from "next/server";
import { apiFetch, BackendUnavailableError } from "@/lib/api/client";
import type { Suggestion } from "@/lib/dictionary/types";
import { SESSION_COOKIE } from "@/lib/session/cookie";

// What to tell the user for each error status from the backend
const ERRORS: Record<number, string> = {
	400: "Autofill needs a Japanese word or phrase of up to 200 characters.",
	401: "Your session has expired. Please log in again.",
	422: "Autofill doesn't know that word. Check the spelling, or fill in the details yourself.",
	503: "Autofill isn't available right now.",
};
const DEFAULT_ERROR = "Autofill failed. Please try again.";

// Passes the modal's autofill request on to the backend: {"japaneseText": "..."} in, and
// {"data": Suggestion} or {"error": "message to show"} out.
//
// It's a route rather than a server action because the AI can take many seconds: Next runs server
// actions one at a time, so after closing the modal you'd have to wait for it before saving
// another word. A fetch can simply be cancelled.
export async function POST(request: NextRequest) {
	const token = request.cookies.get(SESSION_COOKIE)?.value;
	if (!token) return errorResponse(401);

	const body: unknown = await request.json().catch(() => null);
	if (typeof body !== "object" || body === null || !("japaneseText" in body) || typeof body.japaneseText !== "string") {
		return errorResponse(400);
	}

	try {
		const result = await apiFetch<Suggestion>("/api/dictionary/autofill", {
			method: "POST",
			body: { japaneseText: body.japaneseText },
			token,
		});
		return result.ok ? NextResponse.json({ data: result.data }) : errorResponse(result.status);
	} catch (err) {
		if (err instanceof BackendUnavailableError) return errorResponse(503);
		throw err;
	}
}

function errorResponse(status: number) {
	return NextResponse.json({ error: ERRORS[status] ?? DEFAULT_ERROR }, { status });
}
