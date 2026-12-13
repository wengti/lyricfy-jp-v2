import { beforeEach, describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import EntryActions from "./EntryActions";
import { addEntry, deleteEntry, updateEntry } from "@/app/actions/dictionary";
import { makeEntry } from "@/lib/test-utils/dictionary";

// The buttons and the dialogs they open, with the server's side stubbed. The form itself is
// tested through AddWordButton.test.tsx.
vi.mock("@/app/actions/dictionary", () => ({ addEntry: vi.fn(), updateEntry: vi.fn(), deleteEntry: vi.fn() }));

const ENTRY = makeEntry({
	id: "entry-1",
	exampleJapanese: "雨が降る。",
	exampleFurigana: [
		{ original: "雨", reading: "あめ" },
		{ original: "が降る。", reading: null },
	],
	exampleEnglish: "It rains.",
	sourceSong: "Spica",
	tags: ["weather"],
	attemptCount: 4,
	successCount: 3,
});

const field = (name: string | RegExp) => screen.getByLabelText(name);
const button = (name: string | RegExp) => screen.getByRole("button", { name });

function setup() {
	const user = userEvent.setup();
	render(<EntryActions entry={ENTRY} />);
	return user;
}

beforeEach(() => {
	vi.mocked(updateEntry).mockReset().mockResolvedValue({ error: null });
	vi.mocked(deleteEntry).mockReset().mockResolvedValue({ error: null });
});

describe("editing a word", () => {
	it("opens the form filled in with the word as it is", async () => {
		const user = setup();
		await user.click(button("Edit 雨"));

		expect(screen.getByRole("heading", { name: "Edit word" })).toBeInTheDocument();
		expect(field(/^Japanese word/)).toHaveValue("雨");
		expect(field(/^Hiragana/)).toHaveValue("あめ");
		expect(field(/^English/)).toHaveValue("rain");
		expect(field("Example sentence (Japanese)")).toHaveValue("雨が降る。");
		expect(field("Reading of 雨")).toHaveValue("あめ");
		expect(field("Example sentence (English)")).toHaveValue("It rains.");
		expect(within(screen.getByRole("list")).getByText("weather")).toBeInTheDocument();
	});

	it("saves the changes to this entry", async () => {
		const user = setup();
		await user.click(button("Edit 雨"));
		await user.clear(field(/^English/));
		await user.type(field(/^English/), "rainfall");
		await user.type(field("Tags"), "n5");
		await user.click(button("Save changes"));

		expect(updateEntry).toHaveBeenCalledExactlyOnceWith("entry-1", {
			japaneseText: "雨",
			hiragana: "あめ",
			englishTranslation: "rainfall",
			exampleJapanese: "雨が降る。",
			exampleFurigana: ENTRY.exampleFurigana,
			exampleEnglish: "It rains.",
			tags: ["weather", "n5"],
		});
		expect(addEntry).not.toHaveBeenCalled();
		await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
	});

	it("keeps the form open when saving fails", async () => {
		vi.mocked(updateEntry).mockResolvedValue({ error: "This word is already in your dictionary." });
		const user = setup();
		await user.click(button("Edit 雨"));
		await user.click(button("Save changes"));

		expect(await screen.findByRole("alert")).toHaveTextContent("already in your dictionary");
		expect(screen.getByRole("dialog")).toBeInTheDocument();
	});

	it("starts again from the word after cancelling", async () => {
		const user = setup();
		await user.click(button("Edit 雨"));
		await user.type(field(/^English/), "fall");
		await user.click(button("Cancel"));
		await user.click(button("Edit 雨"));

		expect(field(/^English/)).toHaveValue("rain");
		expect(updateEntry).not.toHaveBeenCalled();
	});
});

describe("deleting a word", () => {
	it("asks first, naming the word, with Cancel focused", async () => {
		const user = setup();
		await user.click(button("Delete 雨"));

		const dialog = screen.getByRole("dialog", { name: "Delete this word?" });
		expect(dialog).toHaveTextContent("雨 (あめ) — rain");
		expect(dialog).toHaveTextContent("can't be undone");
		expect(within(dialog).getByRole("button", { name: "Cancel" })).toHaveFocus();
		expect(deleteEntry).not.toHaveBeenCalled();
	});

	it("doesn't delete when cancelled", async () => {
		const user = setup();
		await user.click(button("Delete 雨"));
		await user.click(button("Cancel"));

		expect(screen.queryByRole("dialog")).toBeNull();
		expect(deleteEntry).not.toHaveBeenCalled();
	});

	it("deletes once confirmed", async () => {
		const user = setup();
		await user.click(button("Delete 雨"));
		await user.click(button("Delete"));

		expect(deleteEntry).toHaveBeenCalledExactlyOnceWith("entry-1");
		await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
	});

	it("says why it failed, and lets you try again", async () => {
		vi.mocked(deleteEntry).mockResolvedValue({ error: "Something went wrong. Please try again." });
		const user = setup();
		await user.click(button("Delete 雨"));
		await user.click(button("Delete"));

		expect(await screen.findByRole("alert")).toHaveTextContent("Something went wrong");
		expect(button("Delete")).toBeEnabled();
	});

	it("says so when the server can't be reached", async () => {
		vi.mocked(deleteEntry).mockRejectedValue(new TypeError("Failed to fetch"));
		const user = setup();
		await user.click(button("Delete 雨"));
		await user.click(button("Delete"));

		expect(await screen.findByRole("alert")).toHaveTextContent("Can't reach the server");
	});

	it("can't be closed while deleting", async () => {
		vi.mocked(deleteEntry).mockReturnValue(new Promise(() => {}));
		const user = setup();
		await user.click(button("Delete 雨"));
		await user.click(button("Delete"));

		expect(button("Cancel")).toBeDisabled();
		expect(button("Deleting…")).toBeDisabled();
		const escape = new Event("cancel", { cancelable: true });
		fireEvent(screen.getByRole("dialog"), escape);
		expect(escape.defaultPrevented).toBe(true);
	});
});
