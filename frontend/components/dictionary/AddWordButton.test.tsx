import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import AddWordButton from "./AddWordButton";
import { addEntry } from "@/app/actions/dictionary";
import { jsonResponse } from "@/lib/test-utils/backend";

// The button and its modal together, with the server's side stubbed
vi.mock("@/app/actions/dictionary", () => ({ addEntry: vi.fn() }));
const push = vi.fn();
vi.mock("next/navigation", () => ({ useRouter: () => ({ push }) }));

const SUGGESTION = {
	hiragana: "あめ",
	englishTranslation: "rain",
	exampleJapanese: "雨が降る。",
	exampleFurigana: [
		{ original: "雨", reading: "あめ" },
		{ original: "が", reading: null },
		{ original: "降", reading: "ふ" },
		{ original: "る。", reading: null },
	],
	exampleEnglish: "It rains.",
};

const fetchMock = vi.fn<typeof fetch>();
const field = (name: string | RegExp) => screen.getByLabelText(name);
const button = (name: string) => screen.getByRole("button", { name });

async function openModal() {
	const user = userEvent.setup();
	render(<AddWordButton />);
	await user.click(button("Add word"));
	return user;
}

async function openAndAutofill() {
	const user = await openModal();
	await user.type(field(/^Japanese word/), "雨");
	await user.click(button("Autofill"));
	await waitFor(() => expect(field(/^Hiragana/)).toHaveValue("あめ"));
	return user;
}

beforeEach(() => {
	vi.stubGlobal("fetch", fetchMock);
	fetchMock.mockReset().mockImplementation(async () => jsonResponse(200, { data: SUGGESTION }));
	vi.mocked(addEntry).mockReset().mockResolvedValue({ error: null });
});
afterEach(() => window.history.replaceState(null, "", "/"));

describe("adding a word", () => {
	it("opens the modal, and starts blank again after cancelling", async () => {
		const user = await openModal();
		expect(field(/^Japanese word/)).toHaveFocus();
		await user.type(field(/^Japanese word/), "雨");
		await user.click(button("Cancel"));
		expect(screen.queryByRole("dialog")).toBeNull();

		await user.click(button("Add word"));
		expect(field(/^Japanese word/)).toHaveValue("");
		expect(addEntry).not.toHaveBeenCalled();
	});

	it("saves what was filled in by hand, including a tag not yet added", async () => {
		const user = await openModal();
		await user.type(field(/^Japanese word/), "雨");
		await user.type(field(/^Hiragana/), "あめ");
		await user.type(field(/^English/), "rain");
		await user.type(field("Tags"), "weather{Enter}n5");
		await user.click(button("Save word"));

		expect(addEntry).toHaveBeenCalledExactlyOnceWith({
			japaneseText: "雨",
			hiragana: "あめ",
			englishTranslation: "rain",
			exampleJapanese: "",
			exampleFurigana: null,
			exampleEnglish: "",
			tags: ["weather", "n5"],
		});
		await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
		expect(push).not.toHaveBeenCalled();
	});

	it("removes a tag", async () => {
		const user = await openAndAutofill();
		await user.type(field("Tags"), "weather{Enter}n5{Enter}");
		await user.click(button("Remove tag weather"));
		await user.click(button("Save word"));

		expect(vi.mocked(addEntry).mock.calls[0][0].tags).toEqual(["n5"]);
	});

	it("goes to page 1 of the whole dictionary after saving from a search", async () => {
		window.history.replaceState(null, "", "/dictionary?q=neko&page=2");
		const user = await openAndAutofill();
		await user.click(button("Save word"));

		await waitFor(() => expect(push).toHaveBeenCalledWith("/dictionary"));
	});

	it("keeps the modal and its contents when saving fails", async () => {
		vi.mocked(addEntry).mockResolvedValue({ error: "This word is already in your dictionary." });
		const user = await openAndAutofill();
		await user.click(button("Save word"));

		expect(await screen.findByRole("alert")).toHaveTextContent("already in your dictionary");
		expect(field(/^Hiragana/)).toHaveValue("あめ");
		expect(button("Save word")).toBeEnabled();
	});

	it("says so when the server can't be reached to save", async () => {
		vi.mocked(addEntry).mockRejectedValue(new TypeError("Failed to fetch"));
		const user = await openAndAutofill();
		await user.click(button("Save word"));

		expect(await screen.findByRole("alert")).toHaveTextContent("Can't reach the server");
	});

	it("can't be closed while saving", async () => {
		vi.mocked(addEntry).mockReturnValue(new Promise(() => {}));
		const user = await openAndAutofill();
		await user.click(button("Save word"));

		expect(button("Cancel")).toBeDisabled();
		expect(button("Close")).toBeDisabled();
		const escape = new Event("cancel", { cancelable: true });
		fireEvent(screen.getByRole("dialog"), escape);
		expect(escape.defaultPrevented).toBe(true);
	});

	it("closes when the browser closes the dialog, as on Escape", async () => {
		await openModal();
		const dialog = screen.getByRole<HTMLDialogElement>("dialog");
		dialog.close();

		await waitFor(() => expect(dialog).not.toBeInTheDocument());
	});
});

describe("autofill", () => {
	it("needs a word first", async () => {
		const user = await openModal();
		expect(button("Autofill")).toBeDisabled();
		await user.type(field(/^Japanese word/), "雨");
		expect(button("Autofill")).toBeEnabled();
	});

	it("fills in the details, ready to save", async () => {
		const user = await openAndAutofill();

		expect(fetchMock.mock.calls[0][1]?.body).toBe(JSON.stringify({ japaneseText: "雨" }));
		expect(field("Example sentence (English)")).toHaveValue("It rains.");
		expect(addEntry).not.toHaveBeenCalled(); // nothing is saved until you say so

		await user.click(button("Save word"));
		expect(addEntry).toHaveBeenCalledWith({ japaneseText: "雨", ...SUGGESTION, tags: [] });
	});

	it("lets you correct a reading", async () => {
		const user = await openAndAutofill();
		// Only the kanji have readings
		expect(within(screen.getByRole("group", { name: "Furigana" })).getAllByRole("textbox")).toHaveLength(2);

		await user.clear(field("Reading of 降"));
		await user.type(field("Reading of 降"), "お");
		await user.click(button("Save word"));

		const saved = vi.mocked(addEntry).mock.calls[0][0];
		expect(saved.exampleFurigana?.[2]).toEqual({ original: "降", reading: "お" });
	});

	it("drops the readings when the sentence is edited, as they no longer match", async () => {
		const user = await openAndAutofill();
		await user.type(field("Example sentence (Japanese)"), "ね");

		expect(screen.queryByRole("group", { name: "Furigana" })).toBeNull();
		await user.click(button("Save word"));
		expect(vi.mocked(addEntry).mock.calls[0][0]).toMatchObject({
			exampleJapanese: "雨が降る。ね",
			exampleFurigana: null,
		});
	});

	it("shows why it failed, and keeps what you typed", async () => {
		fetchMock.mockImplementation(async () => jsonResponse(422, { error: "Autofill doesn't know that word." }));
		const user = await openModal();
		await user.type(field(/^Japanese word/), "雨雨雨");
		await user.click(button("Autofill"));

		expect(await screen.findByRole("alert")).toHaveTextContent("doesn't know that word");
		expect(field(/^Japanese word/)).toHaveValue("雨雨雨");
		expect(button("Autofill")).toBeEnabled();
	});

	it("locks the form while it runs, and stops when the modal is closed", async () => {
		fetchMock.mockReturnValue(new Promise(() => {}));
		const user = await openModal();
		await user.type(field(/^Japanese word/), "雨");
		await user.click(button("Autofill"));

		expect(field(/^Japanese word/)).toBeDisabled();
		expect(button("Save word")).toBeDisabled();

		await user.click(button("Cancel"));
		expect(fetchMock.mock.calls[0][1]?.signal?.aborted).toBe(true);
	});
});
