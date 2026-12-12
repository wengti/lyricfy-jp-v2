// @vitest-environment node
import { beforeEach, describe, expect, it, vi } from "vitest";
import { revalidatePath } from "next/cache";
import { cookies } from "next/headers";
import { loadQuizWords, saveQuizResults } from "./quiz";
import { SESSION_COOKIE } from "@/lib/session/cookie";
import { jsonResponse, mockBackend, TEST_API_URL } from "@/lib/test-utils/backend";
import { makeEntry } from "@/lib/test-utils/dictionary";

vi.mock("server-only", () => ({}));
vi.mock("next/cache", () => ({ revalidatePath: vi.fn() }));
vi.mock("next/headers", () => ({ cookies: vi.fn() }));

function withCookies(jar: Record<string, string>) {
	vi.mocked(cookies).mockResolvedValue({
		get: (name: string) => (name in jar ? { name, value: jar[name] } : undefined),
	} as unknown as Awaited<ReturnType<typeof cookies>>);
}

beforeEach(() => withCookies({ [SESSION_COOKIE]: "session-token" }));

describe("loadQuizWords", () => {
	it("asks the backend for the mode and count, and returns the words", async () => {
		const fetchMock = mockBackend();
		const words = [makeEntry({ id: "a" }), makeEntry({ id: "b" })];
		fetchMock.mockResolvedValue(jsonResponse(200, { data: words }));

		await expect(loadQuizWords("newest", 12)).resolves.toEqual({ words, error: null });

		const [url, init] = fetchMock.mock.calls[0];
		expect(url).toBe(`${TEST_API_URL}/api/quiz/words?mode=newest&count=12`);
		expect(init?.method).toBe("GET");
		expect(init?.headers).toMatchObject({ Authorization: "Bearer session-token" });
	});

	it.each([
		[400, "Choose between 1 and 100 words."],
		[401, "Your session has expired. Please log in again."],
		[500, "Something went wrong. Please try again."],
	])("explains a %i from the backend", async (status, message) => {
		mockBackend().mockResolvedValue(jsonResponse(status, { error: "backend detail" }));

		await expect(loadQuizWords("random", 30)).resolves.toEqual({ words: null, error: message });
	});

	it("says when the backend can't be reached", async () => {
		mockBackend().mockRejectedValue(new TypeError("fetch failed"));

		const { error } = await loadQuizWords("random", 30);
		expect(error).toBe("Can't reach the server. Please try again in a moment.");
	});

	it("doesn't call the backend without a session", async () => {
		const fetchMock = mockBackend();
		withCookies({});

		const { error } = await loadQuizWords("random", 30);
		expect(error).toBe("Your session has expired. Please log in again.");
		expect(fetchMock).not.toHaveBeenCalled();
	});
});

describe("saveQuizResults", () => {
	const RESULTS = [
		{ id: "a", correct: true },
		{ id: "b", correct: false },
	];

	it("sends the results and refreshes the dictionary's scores", async () => {
		const fetchMock = mockBackend();
		fetchMock.mockResolvedValue(jsonResponse(200, { data: { recorded: 2 } }));

		await expect(saveQuizResults(RESULTS)).resolves.toEqual({ error: null });

		const [url, init] = fetchMock.mock.calls[0];
		expect(url).toBe(`${TEST_API_URL}/api/quiz/results`);
		expect(init?.method).toBe("POST");
		expect(init?.headers).toMatchObject({ Authorization: "Bearer session-token" });
		expect(JSON.parse(String(init?.body))).toEqual({ results: RESULTS });
		expect(revalidatePath).toHaveBeenCalledWith("/dictionary");
	});

	it.each([
		[400, "Couldn't save your results. Please try again."],
		[401, "Your session has expired. Please log in again."],
		[500, "Couldn't save your results. Please try again."],
	])("explains a %i from the backend", async (status, message) => {
		mockBackend().mockResolvedValue(jsonResponse(status, { error: "backend detail" }));

		await expect(saveQuizResults(RESULTS)).resolves.toEqual({ error: message });
		expect(revalidatePath).not.toHaveBeenCalled();
	});

	it("says when the backend can't be reached", async () => {
		mockBackend().mockRejectedValue(new TypeError("fetch failed"));

		const { error } = await saveQuizResults(RESULTS);
		expect(error).toBe("Can't reach the server. Please try again in a moment.");
	});

	it("doesn't call the backend without a session", async () => {
		const fetchMock = mockBackend();
		withCookies({});

		const { error } = await saveQuizResults(RESULTS);
		expect(error).toBe("Your session has expired. Please log in again.");
		expect(fetchMock).not.toHaveBeenCalled();
	});
});
