// @vitest-environment node
import { describe, expect, it, vi } from "vitest";
import { cookies } from "next/headers";
import { getGrammarPage } from "./api";
import { BackendUnavailableError } from "@/lib/api/client";
import { SESSION_COOKIE, SESSION_EXPIRED_PATH } from "@/lib/session/cookie";
import { jsonResponse, mockBackend, TEST_API_URL } from "@/lib/test-utils/backend";
import { makeGrammarPage, makeGrammarTopic } from "@/lib/test-utils/grammar";

// `server-only` throws when imported outside a Next.js server build; it's a no-op here
vi.mock("server-only", () => ({}));
// Outside a real request there are no cookies to read, so the test supplies them
vi.mock("next/headers", () => ({ cookies: vi.fn() }));
vi.mock("next/navigation", async () => {
	const { throwingRedirect } = await import("@/lib/test-utils/backend");
	return { redirect: vi.fn(throwingRedirect) };
});

function withCookies(jar: Record<string, string>) {
	vi.mocked(cookies).mockResolvedValue({
		get: (name: string) => (name in jar ? { name, value: jar[name] } : undefined),
	} as unknown as Awaited<ReturnType<typeof cookies>>);
}

describe("getGrammarPage", () => {
	it("asks the backend for the page with the session token", async () => {
		const page = makeGrammarPage({ topics: [makeGrammarTopic()], page: 2, total: 11, totalPages: 2 });
		const fetchMock = mockBackend();
		fetchMock.mockResolvedValue(jsonResponse(200, { data: page }));
		withCookies({ [SESSION_COOKIE]: "session-token" });

		await expect(getGrammarPage(2)).resolves.toEqual(page);

		const [url, init] = fetchMock.mock.calls[0];
		expect(url).toBe(`${TEST_API_URL}/api/grammar?page=2`);
		expect(init?.headers).toMatchObject({ Authorization: "Bearer session-token" });
	});

	it("sends visitors without a session cookie to the login page", async () => {
		const fetchMock = mockBackend();
		withCookies({});

		await expect(getGrammarPage(1)).rejects.toThrow("NEXT_REDIRECT:/");
		expect(fetchMock).not.toHaveBeenCalled();
	});

	it("sends a session that expired mid-visit to the route that clears the cookie", async () => {
		mockBackend().mockResolvedValue(jsonResponse(401, { error: "invalid or expired session" }));
		withCookies({ [SESSION_COOKIE]: "expired-token" });

		await expect(getGrammarPage(1)).rejects.toThrow(`NEXT_REDIRECT:${SESSION_EXPIRED_PATH}`);
	});

	it("fails loudly on other backend errors", async () => {
		mockBackend().mockResolvedValue(jsonResponse(500, { error: "Internal Server Error" }));
		withCookies({ [SESSION_COOKIE]: "session-token" });

		await expect(getGrammarPage(1)).rejects.toThrow("Loading the grammar failed: 500");
	});

	it("throws BackendUnavailableError when the backend is down", async () => {
		mockBackend().mockRejectedValue(new TypeError("fetch failed"));
		withCookies({ [SESSION_COOKIE]: "session-token" });

		await expect(getGrammarPage(1)).rejects.toBeInstanceOf(BackendUnavailableError);
	});
});
