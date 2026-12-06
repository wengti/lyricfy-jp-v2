import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { act, fireEvent, render, screen } from "@testing-library/react";
import SearchBar, { SEARCH_DEBOUNCE_MS } from "./SearchBar";

// The router is stubbed: these tests check which URL the bar asks for, and the test sets the
// URL's query the bar reads
const replace = vi.fn();
let urlQuery = "";
vi.mock("next/navigation", () => ({
	useRouter: () => ({ replace }),
	useSearchParams: () => new URLSearchParams(urlQuery),
}));

function setup(query = "") {
	urlQuery = query;
	const utils = render(<SearchBar />);
	return { input: screen.getByLabelText("Search the dictionary"), ...utils };
}

/** Types text into the box, one character at a time, appending to what's there. */
function type(input: HTMLElement, text: string) {
	for (const ch of text) {
		fireEvent.change(input, { target: { value: (input as HTMLInputElement).value + ch } });
	}
}

/** Lets the typing pause run out. */
function pause() {
	act(() => vi.advanceTimersByTime(SEARCH_DEBOUNCE_MS));
}

beforeEach(() => {
	// Only the typing pause; React schedules its own work with other timers
	vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
});
afterEach(() => {
	vi.useRealTimers();
});

describe("SearchBar", () => {
	it("starts with the URL's search", () => {
		const { input } = setup("q=neko");
		expect(input).toHaveValue("neko");
	});

	it("searches once typing pauses, from page 1, without a history entry per keystroke", () => {
		const { input } = setup("page=3");

		type(input, "neko");
		expect(replace).not.toHaveBeenCalled();

		pause();
		expect(replace).toHaveBeenCalledTimes(1);
		expect(replace).toHaveBeenCalledWith("/dictionary?q=neko", { scroll: false });
	});

	it("searches Japanese text", () => {
		const { input } = setup();

		type(input, "猫");
		pause();

		expect(replace).toHaveBeenCalledWith(`/dictionary?q=${encodeURIComponent("猫")}`, { scroll: false });
	});

	it("searches at once on Enter", () => {
		const { input } = setup();

		type(input, "rain");
		fireEvent.submit(screen.getByRole("search"));
		expect(replace).toHaveBeenCalledWith("/dictionary?q=rain", { scroll: false });

		// The pending pause doesn't search a second time
		pause();
		expect(replace).toHaveBeenCalledTimes(1);
	});

	it("ignores spaces around the search, and doesn't search the same thing twice", () => {
		const { input } = setup("q=rain");

		type(input, " ");
		pause();

		expect(replace).not.toHaveBeenCalled();
	});

	it("goes back to the whole dictionary when cleared", () => {
		setup("q=rain");

		fireEvent.click(screen.getByRole("button", { name: "Clear search" }));

		expect(screen.getByLabelText("Search the dictionary")).toHaveValue("");
		expect(replace).toHaveBeenCalledWith("/dictionary", { scroll: false });
		expect(screen.queryByRole("button", { name: "Clear search" })).toBeNull();
	});

	it("follows the URL when something else changes it", () => {
		const { input, rerender } = setup("q=rain");

		// e.g. the navbar's Dictionary link, which drops the search
		urlQuery = "";
		rerender(<SearchBar />);

		expect(input).toHaveValue("");
	});

	it("keeps what you typed while its own search loads", () => {
		const { input, rerender } = setup();

		type(input, "ne");
		pause();
		type(input, "ko");

		// The URL catches up with the first search while the second is still waiting
		urlQuery = "q=ne";
		rerender(<SearchBar />);

		expect(input).toHaveValue("neko");
	});

	it("keeps what you typed when an older search arrives after a newer one was sent", () => {
		const { input, rerender } = setup();

		type(input, "neko");
		pause();
		type(input, "ss");
		pause();
		expect(replace).toHaveBeenLastCalledWith("/dictionary?q=nekoss", { scroll: false });

		// "neko" lands while "nekoss" is still on its way
		urlQuery = "q=neko";
		rerender(<SearchBar />);
		expect(input).toHaveValue("nekoss");

		urlQuery = "q=nekoss";
		rerender(<SearchBar />);
		expect(input).toHaveValue("nekoss");

		// Searches all arrived, so a change from elsewhere is followed again
		urlQuery = "";
		rerender(<SearchBar />);
		expect(input).toHaveValue("");
	});
});
