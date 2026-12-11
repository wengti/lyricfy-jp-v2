// @vitest-environment node
import { describe, expect, it, vi } from "vitest";
import { NextRequest } from "next/server";
import { POST } from "./route";
import { SESSION_COOKIE } from "@/lib/session/cookie";
import { jsonResponse, mockBackend, TEST_API_URL } from "@/lib/test-utils/backend";

vi.mock("server-only", () => ({}));

function makeRequest(body: string, { loggedIn = true } = {}) {
	const req = new NextRequest("http://localhost:3000/api/dictionary/autofill", { method: "POST", body });
	if (loggedIn) req.cookies.set(SESSION_COOKIE, "session-token");
	return req;
}

const WORD = JSON.stringify({ japaneseText: "雨" });

describe("POST /api/dictionary/autofill", () => {
	it("passes the word on and returns the suggestion", async () => {
		const suggestion = { hiragana: "あめ", englishTranslation: "rain" };
		const fetchMock = mockBackend();
		fetchMock.mockResolvedValue(jsonResponse(200, { data: suggestion }));

		const res = await POST(makeRequest(WORD));

		expect(res.status).toBe(200);
		expect(await res.json()).toEqual({ data: suggestion });
		const [url, init] = fetchMock.mock.calls[0];
		expect(url).toBe(`${TEST_API_URL}/api/dictionary/autofill`);
		expect(init?.headers).toMatchObject({ Authorization: "Bearer session-token" });
		expect(init?.body).toBe(WORD);
	});

	it.each([
		[400, /Japanese word or phrase/],
		[401, /session has expired/],
		[422, /doesn't know that word/],
		[502, /Autofill failed/],
		[503, /isn't available/],
	])("explains a %i from the backend", async (status, message) => {
		mockBackend().mockResolvedValue(jsonResponse(status, { error: "backend detail" }));

		const res = await POST(makeRequest(WORD));

		expect(res.status).toBe(status);
		expect((await res.json()).error).toMatch(message);
	});

	it("says when the backend can't be reached", async () => {
		mockBackend().mockRejectedValue(new TypeError("fetch failed"));
		expect((await POST(makeRequest(WORD))).status).toBe(503);
	});

	it("doesn't call the backend without a session", async () => {
		const fetchMock = mockBackend();

		expect((await POST(makeRequest(WORD, { loggedIn: false }))).status).toBe(401);
		expect(fetchMock).not.toHaveBeenCalled();
	});

	it.each(["not json", "null", "{}", '{"japaneseText":1}'])("rejects the body %s", async (body) => {
		const fetchMock = mockBackend();

		expect((await POST(makeRequest(body))).status).toBe(400);
		expect(fetchMock).not.toHaveBeenCalled();
	});
});
