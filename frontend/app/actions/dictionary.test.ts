// @vitest-environment node
import { beforeEach, describe, expect, it, vi } from "vitest";
import { refresh } from "next/cache";
import { cookies } from "next/headers";
import { addEntry } from "./dictionary";
import { SESSION_COOKIE } from "@/lib/session/cookie";
import { jsonResponse, mockBackend, TEST_API_URL } from "@/lib/test-utils/backend";
import { makeEntry } from "@/lib/test-utils/dictionary";

vi.mock("server-only", () => ({}));
vi.mock("next/cache", () => ({ refresh: vi.fn() }));
vi.mock("next/headers", () => ({ cookies: vi.fn() }));

function withCookies(jar: Record<string, string>) {
	vi.mocked(cookies).mockResolvedValue({
		get: (name: string) => (name in jar ? { name, value: jar[name] } : undefined),
	} as unknown as Awaited<ReturnType<typeof cookies>>);
}

const ENTRY = {
	japaneseText: "雨",
	hiragana: "あめ",
	englishTranslation: "rain",
	exampleJapanese: "",
	exampleFurigana: null,
	exampleEnglish: "",
	tags: ["weather"],
};

beforeEach(() => withCookies({ [SESSION_COOKIE]: "session-token" }));

describe("addEntry", () => {
	it("sends the word to the backend and reloads the list", async () => {
		const fetchMock = mockBackend();
		fetchMock.mockResolvedValue(jsonResponse(201, { data: makeEntry() }));

		await expect(addEntry(ENTRY)).resolves.toEqual({ error: null });

		const [url, init] = fetchMock.mock.calls[0];
		expect(url).toBe(`${TEST_API_URL}/api/dictionary`);
		expect(init?.method).toBe("POST");
		expect(init?.headers).toMatchObject({ Authorization: "Bearer session-token" });
		expect(JSON.parse(String(init?.body))).toEqual(ENTRY);
		expect(refresh).toHaveBeenCalledOnce();
	});

	it.each([
		[400, "Please fill in the Japanese, hiragana and English."],
		[401, "Your session has expired. Please log in again."],
		[409, "This word is already in your dictionary."],
		[500, "Something went wrong. Please try again."],
	])("explains a %i from the backend", async (status, message) => {
		mockBackend().mockResolvedValue(jsonResponse(status, { error: "backend detail" }));

		await expect(addEntry(ENTRY)).resolves.toEqual({ error: message });
		expect(refresh).not.toHaveBeenCalled();
	});

	it("says when the backend can't be reached", async () => {
		mockBackend().mockRejectedValue(new TypeError("fetch failed"));

		const { error } = await addEntry(ENTRY);
		expect(error).toBe("Can't reach the server. Please try again in a moment.");
	});

	it("doesn't call the backend without a session", async () => {
		const fetchMock = mockBackend();
		withCookies({});

		const { error } = await addEntry(ENTRY);
		expect(error).toBe("Your session has expired. Please log in again.");
		expect(fetchMock).not.toHaveBeenCalled();
	});
});
