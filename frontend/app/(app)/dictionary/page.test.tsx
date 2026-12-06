import { describe, expect, it, vi } from "vitest";
import { render, screen, within } from "@testing-library/react";
import DictionaryPage from "./page";
import { getDictionaryPage } from "@/lib/dictionary/api";
import { makeEntry, makePage } from "@/lib/test-utils/dictionary";

// The backend call is covered in lib/dictionary/api.test.ts; here it returns canned pages
vi.mock("@/lib/dictionary/api", async (importOriginal) => {
	const actual = await importOriginal<typeof import("@/lib/dictionary/api")>();
	return { ...actual, getDictionaryPage: vi.fn() };
});
vi.mock("server-only", () => ({}));
vi.mock("next/headers", () => ({ cookies: vi.fn() }));
vi.mock("next/navigation", async () => {
	const { throwingRedirect } = await import("@/lib/test-utils/backend");
	return { redirect: vi.fn(throwingRedirect) };
});

/** Renders the page as Next would for a URL with these search params. */
async function renderPage(searchParams: Record<string, string> = {}) {
	render(await DictionaryPage({ searchParams: Promise.resolve(searchParams) }));
}

describe("DictionaryPage", () => {
	it("shows the total number of entries", async () => {
		vi.mocked(getDictionaryPage).mockResolvedValue(
			makePage({ entries: [makeEntry()], total: 53, totalPages: 3 }),
		);
		await renderPage();

		expect(screen.getByText("53 entries")).toBeInTheDocument();
		expect(getDictionaryPage).toHaveBeenCalledWith(1, "");
	});

	it("lists the entries on the page", async () => {
		vi.mocked(getDictionaryPage).mockResolvedValue(
			makePage({
				entries: [
					makeEntry({ id: "1", englishTranslation: "rain" }),
					makeEntry({ id: "2", japaneseText: "胸", hiragana: "むね", englishTranslation: "chest" }),
				],
				total: 2,
				totalPages: 1,
			}),
		);
		await renderPage();

		// Each entry is rendered twice: a card for mobile and a table row for desktop
		const table = screen.getByRole("table");
		expect(within(table).getAllByRole("row")).toHaveLength(3); // header + 2 entries
		expect(within(table).getByText("rain")).toBeInTheDocument();
		expect(within(table).getByText("chest")).toBeInTheDocument();
		expect(screen.getAllByRole("listitem")).toHaveLength(2);
		// Everything fits on one page, so there's no pager at the top or bottom
		expect(screen.queryByRole("navigation")).toBeNull();
	});

	it("loads the page named in the URL and shows the pager", async () => {
		vi.mocked(getDictionaryPage).mockResolvedValue(
			makePage({ entries: [makeEntry()], page: 2, total: 45, totalPages: 3 }),
		);
		await renderPage({ page: "2" });

		expect(getDictionaryPage).toHaveBeenCalledWith(2, "");
		expect(screen.getByRole("navigation", { name: "Pagination" })).toHaveTextContent("Page 2 of 3");
		// Arrows in the header too, so you needn't scroll down to change page
		const top = screen.getByRole("navigation", { name: "Pagination (top)" });
		expect(within(top).getByRole("link", { name: "Next page" })).toHaveAttribute("href", "/dictionary?page=3");
	});

	it("loads page 1 when the URL's page is not a page number", async () => {
		vi.mocked(getDictionaryPage).mockResolvedValue(makePage());
		await renderPage({ page: "abc" });

		expect(getDictionaryPage).toHaveBeenCalledWith(1, "");
	});

	it("sends a page past the end to the last page", async () => {
		vi.mocked(getDictionaryPage).mockResolvedValue(makePage({ page: 9, total: 45, totalPages: 3 }));

		await expect(renderPage({ page: "9" })).rejects.toThrow("NEXT_REDIRECT:/dictionary?page=3");
	});

	it("says so when the dictionary is empty", async () => {
		vi.mocked(getDictionaryPage).mockResolvedValue(makePage());
		await renderPage();

		expect(screen.getByText("0 entries")).toBeInTheDocument();
		expect(screen.getByText("Your dictionary is empty.")).toBeInTheDocument();
		expect(screen.queryByRole("table")).toBeNull();
	});

	it("searches for the URL's q, trimmed, and says how many entries match", async () => {
		vi.mocked(getDictionaryPage).mockResolvedValue(
			makePage({ entries: [makeEntry({ englishTranslation: "cat" })], total: 1, totalPages: 1 }),
		);
		await renderPage({ q: "  neko " });

		expect(getDictionaryPage).toHaveBeenCalledWith(1, "neko");
		expect(screen.getByText("1 match for “neko”")).toBeInTheDocument();
		expect(within(screen.getByRole("table")).getByText("cat")).toBeInTheDocument();
	});

	it("keeps the search in the pager links", async () => {
		vi.mocked(getDictionaryPage).mockResolvedValue(
			makePage({ entries: [makeEntry()], page: 2, total: 45, totalPages: 3 }),
		);
		await renderPage({ q: "猫", page: "2" });

		expect(getDictionaryPage).toHaveBeenCalledWith(2, "猫");
		const pager = screen.getByRole("navigation", { name: "Pagination" });
		expect(within(pager).getByRole("link", { name: "Previous page" })).toHaveAttribute(
			"href",
			`/dictionary?q=${encodeURIComponent("猫")}`,
		);
		expect(within(pager).getByRole("link", { name: "Next page" })).toHaveAttribute(
			"href",
			`/dictionary?q=${encodeURIComponent("猫")}&page=3`,
		);
	});

	it("sends a search page past the end to the last page of the results", async () => {
		vi.mocked(getDictionaryPage).mockResolvedValue(makePage({ page: 5, total: 25, totalPages: 2 }));

		await expect(renderPage({ q: "rain", page: "5" })).rejects.toThrow("NEXT_REDIRECT:/dictionary?q=rain&page=2");
	});

	it("says so when nothing matches the search", async () => {
		vi.mocked(getDictionaryPage).mockResolvedValue(makePage());
		await renderPage({ q: "zzz" });

		expect(screen.getByText("0 matches for “zzz”")).toBeInTheDocument();
		expect(screen.getByText("No entries match “zzz”.")).toBeInTheDocument();
		expect(screen.queryByText("Your dictionary is empty.")).toBeNull();
	});
});
