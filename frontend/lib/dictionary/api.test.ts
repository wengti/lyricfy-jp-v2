// @vitest-environment node
import { describe, expect, it, vi } from "vitest";
import { cookies } from "next/headers";
import { getDictionaryPage, parsePageParam, parseSearchParam } from "./api";
import { BackendUnavailableError } from "@/lib/api/client";
import { SESSION_COOKIE, SESSION_EXPIRED_PATH } from "@/lib/session/cookie";
import { jsonResponse, mockBackend, TEST_API_URL } from "@/lib/test-utils/backend";
import { makePage } from "@/lib/test-utils/dictionary";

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

const emptyPage = makePage();

describe("getDictionaryPage", () => {
	it("asks the backend for the page with the session token", async () => {
		const fetchMock = mockBackend();
		fetchMock.mockResolvedValue(jsonResponse(200, { data: { ...emptyPage, page: 3 } }));
		withCookies({ [SESSION_COOKIE]: "session-token" });

		await expect(getDictionaryPage(3)).resolves.toEqual({ ...emptyPage, page: 3 });

		const [url, init] = fetchMock.mock.calls[0];
		expect(url).toBe(`${TEST_API_URL}/api/dictionary?page=3`);
		expect(init?.headers).toMatchObject({ Authorization: "Bearer session-token" });
	});

	it("passes a search on to the backend", async () => {
		const fetchMock = mockBackend();
		fetchMock.mockResolvedValue(jsonResponse(200, { data: emptyPage }));
		withCookies({ [SESSION_COOKIE]: "session-token" });

		await getDictionaryPage(1, "猫 & dog");

		const [url] = fetchMock.mock.calls[0];
		expect(url).toBe(`${TEST_API_URL}/api/dictionary?page=1&search=%E7%8C%AB+%26+dog`);
	});

	it("sends visitors without a session cookie to the login page", async () => {
		const fetchMock = mockBackend();
		withCookies({});

		await expect(getDictionaryPage(1)).rejects.toThrow("NEXT_REDIRECT:/");
		expect(fetchMock).not.toHaveBeenCalled();
	});

	it("sends a session that expired mid-visit to the route that clears the cookie", async () => {
		mockBackend().mockResolvedValue(jsonResponse(401, { error: "invalid or expired session" }));
		withCookies({ [SESSION_COOKIE]: "expired-token" });

		await expect(getDictionaryPage(1)).rejects.toThrow(`NEXT_REDIRECT:${SESSION_EXPIRED_PATH}`);
	});

	it("fails loudly on other backend errors", async () => {
		mockBackend().mockResolvedValue(jsonResponse(500, { error: "Internal Server Error" }));
		withCookies({ [SESSION_COOKIE]: "session-token" });

		await expect(getDictionaryPage(1)).rejects.toThrow("Loading the dictionary failed: 500");
	});

	it("throws BackendUnavailableError when the backend is down", async () => {
		mockBackend().mockRejectedValue(new TypeError("fetch failed"));
		withCookies({ [SESSION_COOKIE]: "session-token" });

		await expect(getDictionaryPage(1)).rejects.toBeInstanceOf(BackendUnavailableError);
	});
});

describe("parsePageParam", () => {
	it.each([
		[undefined, 1],
		["", 1],
		["1", 1],
		["7", 7],
		[["4", "9"], 4],
		["0", 1],
		["-2", 1],
		["2.5", 1],
		["abc", 1],
		["99999999999999999999", 1],
	])("reads %j as page %i", (value, want) => {
		expect(parsePageParam(value)).toBe(want);
	});
});

describe("parseSearchParam", () => {
	it.each([
		[undefined, ""],
		["", ""],
		["   ", ""],
		[" neko ", "neko"],
		["猫", "猫"],
		[["rain", "snow"], "rain"],
	])("reads %j as %j", (value, want) => {
		expect(parseSearchParam(value)).toBe(want);
	});
});
