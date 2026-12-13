// @vitest-environment node
import { beforeEach, describe, expect, it, vi } from "vitest";
import { refresh } from "next/cache";
import { cookies } from "next/headers";
import { addEntry, deleteEntry, updateEntry } from "./dictionary";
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

describe("updateEntry", () => {
	it("sends the edited word to the backend and reloads the list", async () => {
		const fetchMock = mockBackend();
		fetchMock.mockResolvedValue(jsonResponse(200, { data: makeEntry() }));

		await expect(updateEntry("id/1", ENTRY)).resolves.toEqual({ error: null });

		const [url, init] = fetchMock.mock.calls[0];
		expect(url).toBe(`${TEST_API_URL}/api/dictionary/id%2F1`);
		expect(init?.method).toBe("PATCH");
		expect(init?.headers).toMatchObject({ Authorization: "Bearer session-token" });
		// No readings clears them, rather than leaving the old ones (which a null would)
		expect(JSON.parse(String(init?.body))).toEqual({ ...ENTRY, exampleFurigana: [] });
		expect(refresh).toHaveBeenCalledOnce();
	});

	it("sends the readings when there are some", async () => {
		const fetchMock = mockBackend();
		fetchMock.mockResolvedValue(jsonResponse(200, { data: makeEntry() }));
		const furigana = [{ original: "雨", reading: "あめ" }];

		await updateEntry("1", { ...ENTRY, exampleJapanese: "雨", exampleFurigana: furigana });

		expect(JSON.parse(String(fetchMock.mock.calls[0][1]?.body)).exampleFurigana).toEqual(furigana);
	});

	it.each([
		[400, "Please fill in the Japanese, hiragana and English."],
		[401, "Your session has expired. Please log in again."],
		[409, "This word is already in your dictionary."],
		[500, "Something went wrong. Please try again."],
	])("explains a %i from the backend", async (status, message) => {
		mockBackend().mockResolvedValue(jsonResponse(status, { error: "backend detail" }));

		await expect(updateEntry("1", ENTRY)).resolves.toEqual({ error: message });
		expect(refresh).not.toHaveBeenCalled();
	});

	it("explains a word deleted meanwhile, and reloads the list without it", async () => {
		mockBackend().mockResolvedValue(jsonResponse(404, { error: "dictionary entry not found" }));

		await expect(updateEntry("1", ENTRY)).resolves.toEqual({ error: "This word is no longer in your dictionary." });
		expect(refresh).toHaveBeenCalledOnce();
	});

	it("doesn't call the backend without a session", async () => {
		const fetchMock = mockBackend();
		withCookies({});

		const { error } = await updateEntry("1", ENTRY);
		expect(error).toBe("Your session has expired. Please log in again.");
		expect(fetchMock).not.toHaveBeenCalled();
	});
});

describe("deleteEntry", () => {
	it("deletes the word on the backend and reloads the list", async () => {
		const fetchMock = mockBackend();
		fetchMock.mockResolvedValue(new Response(null, { status: 204 }));

		await expect(deleteEntry("1")).resolves.toEqual({ error: null });

		const [url, init] = fetchMock.mock.calls[0];
		expect(url).toBe(`${TEST_API_URL}/api/dictionary/1`);
		expect(init?.method).toBe("DELETE");
		expect(init?.headers).toMatchObject({ Authorization: "Bearer session-token" });
		expect(init?.body).toBeUndefined();
		expect(refresh).toHaveBeenCalledOnce();
	});

	it("counts a word that's already gone as deleted", async () => {
		mockBackend().mockResolvedValue(jsonResponse(404, { error: "dictionary entry not found" }));

		await expect(deleteEntry("1")).resolves.toEqual({ error: null });
		expect(refresh).toHaveBeenCalledOnce();
	});

	it.each([
		[401, "Your session has expired. Please log in again."],
		[500, "Something went wrong. Please try again."],
	])("explains a %i from the backend", async (status, message) => {
		mockBackend().mockResolvedValue(jsonResponse(status, { error: "backend detail" }));

		await expect(deleteEntry("1")).resolves.toEqual({ error: message });
		expect(refresh).not.toHaveBeenCalled();
	});

	it("says when the backend can't be reached", async () => {
		mockBackend().mockRejectedValue(new TypeError("fetch failed"));

		const { error } = await deleteEntry("1");
		expect(error).toBe("Can't reach the server. Please try again in a moment.");
	});
});
