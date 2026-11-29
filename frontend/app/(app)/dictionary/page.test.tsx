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
	it("shows the total number of entries next to the title", async () => {
		vi.mocked(getDictionaryPage).mockResolvedValue(
			makePage({ entries: [makeEntry()], total: 53, totalPages: 3 }),
		);
		await renderPage();

		const heading = screen.getByRole("heading", { name: "Dictionary" });
		expect(within(heading.parentElement!).getByLabelText("53 entries")).toHaveTextContent("53");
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

		expect(getDictionaryPage).toHaveBeenCalledWith(2);
		expect(screen.getByRole("navigation", { name: "Pagination" })).toHaveTextContent("Page 2 of 3");
		// Arrows in the header too, so you needn't scroll down to change page
		const top = screen.getByRole("navigation", { name: "Pagination (top)" });
		expect(within(top).getByRole("link", { name: "Next page" })).toHaveAttribute("href", "/dictionary?page=3");
	});

	it("loads page 1 when the URL's page is not a page number", async () => {
		vi.mocked(getDictionaryPage).mockResolvedValue(makePage());
		await renderPage({ page: "abc" });

		expect(getDictionaryPage).toHaveBeenCalledWith(1);
	});

	it("sends a page past the end to the last page", async () => {
		vi.mocked(getDictionaryPage).mockResolvedValue(makePage({ page: 9, total: 45, totalPages: 3 }));

		await expect(renderPage({ page: "9" })).rejects.toThrow("NEXT_REDIRECT:/dictionary?page=3");
	});

	it("says so when the dictionary is empty", async () => {
		vi.mocked(getDictionaryPage).mockResolvedValue(makePage());
		await renderPage();

		expect(screen.getByLabelText("0 entries")).toHaveTextContent("0");
		expect(screen.getByText("Your dictionary is empty.")).toBeInTheDocument();
		expect(screen.queryByRole("table")).toBeNull();
	});
});
