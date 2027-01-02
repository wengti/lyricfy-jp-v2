import { describe, expect, it, vi } from "vitest";
import { render, screen, within } from "@testing-library/react";
import GrammarPage from "./page";
import { getGrammarPage } from "@/lib/grammar/api";
import { makeGrammarEntry, makeGrammarPage, makeGrammarTopic } from "@/lib/test-utils/grammar";

// The backend call is covered in lib/grammar/api.test.ts; here it returns canned pages
vi.mock("@/lib/grammar/api", () => ({ getGrammarPage: vi.fn() }));
vi.mock("server-only", () => ({}));
vi.mock("next/headers", () => ({ cookies: vi.fn() }));
vi.mock("next/navigation", async () => {
	const { throwingRedirect } = await import("@/lib/test-utils/backend");
	return { redirect: vi.fn(throwingRedirect) };
});

/** Renders the page as Next would for a URL with these search params. */
async function renderPage(searchParams: Record<string, string> = {}) {
	render(await GrammarPage({ searchParams: Promise.resolve(searchParams) }));
}

describe("GrammarPage", () => {
	it("lists the topics with their entries and shows the total", async () => {
		vi.mocked(getGrammarPage).mockResolvedValue(
			makeGrammarPage({
				topics: [
					makeGrammarTopic({
						id: "t1",
						name: "Past tense",
						entries: [
							makeGrammarEntry({ id: "e1", question: "るverb (ichidan)", answer: "た" }),
							makeGrammarEntry({ id: "e2", position: 2, question: "るverb (godan)", answer: "った" }),
						],
					}),
					makeGrammarTopic({ id: "t2", name: "Te form", entries: [makeGrammarEntry({ id: "e3", answer: "て" })] }),
				],
				total: 2,
				totalPages: 1,
			}),
		);
		await renderPage();

		expect(getGrammarPage).toHaveBeenCalledWith(1);
		expect(screen.getByText("2 topics")).toBeInTheDocument();
		const past = screen.getByRole("region", { name: "1. Past tense" });
		expect(within(past).getAllByRole("listitem")).toHaveLength(2);
		expect(within(past).getByText("った")).toBeInTheDocument();
		expect(screen.getByRole("region", { name: "2. Te form" })).toHaveTextContent("て");
		// Everything fits on one page, so there's no pager at the top or bottom, but answers can
		// still be hidden
		expect(screen.queryByRole("navigation")).toBeNull();
		expect(screen.getByRole("button", { name: "Hide answers" })).toBeInTheDocument();
	});

	it("numbers topics across pages and shows the pager", async () => {
		vi.mocked(getGrammarPage).mockResolvedValue(
			makeGrammarPage({ topics: [makeGrammarTopic({ name: "Potential form" })], page: 2, total: 11, totalPages: 2 }),
		);
		await renderPage({ page: "2" });

		expect(getGrammarPage).toHaveBeenCalledWith(2);
		// Page size 10, so the first topic on page 2 is the 11th
		expect(screen.getByRole("region", { name: "11. Potential form" })).toBeInTheDocument();
		expect(screen.getByRole("navigation", { name: "Pagination" })).toHaveTextContent("Page 2 of 2");
		const top = screen.getByRole("navigation", { name: "Pagination (top)" });
		expect(within(top).getByRole("link", { name: "Previous page" })).toHaveAttribute("href", "/grammar");
	});

	it("loads page 1 when the URL's page is not a page number", async () => {
		vi.mocked(getGrammarPage).mockResolvedValue(makeGrammarPage());
		await renderPage({ page: "abc" });

		expect(getGrammarPage).toHaveBeenCalledWith(1);
	});

	it("sends a page past the end to the last page", async () => {
		vi.mocked(getGrammarPage).mockResolvedValue(makeGrammarPage({ page: 9, total: 25, totalPages: 3 }));

		await expect(renderPage({ page: "9" })).rejects.toThrow("NEXT_REDIRECT:/grammar?page=3");
	});

	it("says so when the collection is empty", async () => {
		vi.mocked(getGrammarPage).mockResolvedValue(makeGrammarPage());
		await renderPage();

		expect(screen.getByText("0 topics")).toBeInTheDocument();
		expect(screen.getByText("Your grammar collection is empty.")).toBeInTheDocument();
		expect(screen.queryByRole("region")).toBeNull();
		// Nothing to hide
		expect(screen.queryByRole("button", { name: "Hide answers" })).toBeNull();
	});

	it("says 1 topic, not 1 topics", async () => {
		vi.mocked(getGrammarPage).mockResolvedValue(
			makeGrammarPage({ topics: [makeGrammarTopic()], total: 1, totalPages: 1 }),
		);
		await renderPage();

		expect(screen.getByText("1 topic")).toBeInTheDocument();
	});
});
