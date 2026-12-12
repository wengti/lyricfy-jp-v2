import { beforeEach, describe, expect, it, vi } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import Quiz from "./Quiz";
import { loadQuizWords, saveQuizResults } from "@/app/actions/quiz";
import { makeEntry } from "@/lib/test-utils/dictionary";

// The whole quiz in the browser, with the server's side stubbed
vi.mock("@/app/actions/quiz", () => ({ loadQuizWords: vi.fn(), saveQuizResults: vi.fn() }));

const WORDS = [
	makeEntry({ id: "rain", japaneseText: "雨", hiragana: "あめ", englishTranslation: "rain" }),
	makeEntry({
		id: "sky",
		japaneseText: "空",
		hiragana: "そら",
		englishTranslation: "sky",
		exampleJapanese: "空が青い。",
		exampleFurigana: [
			{ original: "空", reading: "そら" },
			{ original: "が", reading: null },
			{ original: "青", reading: "あお" },
			{ original: "い。", reading: null },
		],
		exampleEnglish: "The sky is blue.",
	}),
	makeEntry({ id: "sea", japaneseText: "海", hiragana: "うみ", englishTranslation: "sea" }),
];
const byEnglish = new Map(WORDS.map((w) => [w.englishTranslation, w]));

const button = (name: string | RegExp) => screen.getByRole("button", { name });

/** The word on the card being shown, read from its front face. */
function currentWord() {
	const front = screen.getByRole("button", { name: /\. Show the Japanese$/ });
	const english = front.getAttribute("aria-label")!.replace(/\. Show the Japanese$/, "");
	return byEnglish.get(english)!;
}

/** Flips the current card and answers it; returns which word it was. */
async function answer(user: ReturnType<typeof userEvent.setup>, correct: boolean) {
	const word = currentWord();
	await user.click(button(/Show the Japanese$/));
	await user.click(button(correct ? "Got it!" : "Missed"));
	return word;
}

async function startQuiz() {
	const user = userEvent.setup();
	render(<Quiz />);
	await user.click(button("Start"));
	await screen.findByRole("button", { name: /Show the Japanese$/ });
	return user;
}

beforeEach(() => {
	vi.mocked(loadQuizWords).mockReset().mockResolvedValue({ words: WORDS, error: null });
	vi.mocked(saveQuizResults).mockReset().mockResolvedValue({ error: null });
});

describe("setup", () => {
	it("offers random or latest, 30 words by default, and no word list", () => {
		render(<Quiz />);

		expect(screen.getByRole("radio", { name: /Random/ })).toBeChecked();
		expect(screen.getByRole("radio", { name: /Latest/ })).not.toBeChecked();
		expect(screen.getByLabelText("Number of words")).toHaveValue(30);
		expect(screen.queryByRole("checkbox")).toBeNull();
	});

	it("loads the words for the chosen mode and count", async () => {
		const user = userEvent.setup();
		render(<Quiz />);

		await user.click(screen.getByRole("radio", { name: /Latest/ }));
		await user.clear(screen.getByLabelText("Number of words"));
		await user.type(screen.getByLabelText("Number of words"), "12");
		await user.click(button("Start"));

		expect(loadQuizWords).toHaveBeenCalledWith("newest", 12);
		expect(await screen.findByRole("button", { name: /Show the Japanese$/ })).toBeInTheDocument();
	});

	it.each(["0", "101", "", "2.5"])("won't start with %j words", async (count) => {
		const user = userEvent.setup();
		render(<Quiz />);

		await user.clear(screen.getByLabelText("Number of words"));
		if (count) await user.type(screen.getByLabelText("Number of words"), count);

		expect(button("Start")).toBeDisabled();
	});

	it("shows the error if the words can't be loaded", async () => {
		vi.mocked(loadQuizWords).mockResolvedValue({ words: null, error: "Can't reach the server." });
		const user = userEvent.setup();
		render(<Quiz />);

		await user.click(button("Start"));

		expect(await screen.findByRole("alert")).toHaveTextContent("Can't reach the server.");
		expect(button("Start")).toBeEnabled();
	});

	it("points to the dictionary when it's empty", async () => {
		vi.mocked(loadQuizWords).mockResolvedValue({ words: [], error: null });
		const user = userEvent.setup();
		render(<Quiz />);

		await user.click(button("Start"));

		expect(await screen.findByRole("link", { name: "Add some words first" })).toHaveAttribute("href", "/dictionary");
	});
});

describe("flashcards", () => {
	it("shows the English first and the Japanese, reading and example on the back", async () => {
		const user = await startQuiz();
		// Find the card with the example sentence
		while (currentWord().id !== "sky") await user.click(button("Next card"));

		expect(button(/Show the Japanese$/)).toHaveTextContent("sky");
		await user.click(button(/Show the Japanese$/));

		const back = button("Show the English again");
		expect(back).toHaveTextContent("空");
		expect(back).toHaveTextContent("そら");
		expect(back).toHaveTextContent("The sky is blue.");
		expect(back.querySelectorAll("rt")).toHaveLength(2);
	});

	it("moves to the next card after an answer, and won't re-answer a card", async () => {
		const user = await startQuiz();

		const first = await answer(user, true);
		expect(currentWord()).not.toBe(first);
		expect(button("Card 1, got it")).toBeInTheDocument();

		await user.click(button("Card 1, got it"));
		await user.click(button(/Show the Japanese$/));
		expect(screen.getByText("Already answered")).toBeInTheDocument();
		expect(screen.queryByRole("button", { name: "Got it!" })).toBeNull();
	});

	it("saves nothing when quit part way, and goes back to setup", async () => {
		const user = await startQuiz();
		await answer(user, true);

		await user.click(button("Quit quiz"));
		await user.click(button("Quit"));

		expect(button("Start")).toBeInTheDocument();
		expect(saveQuizResults).not.toHaveBeenCalled();
	});
});

describe("finishing", () => {
	it("saves every answer once the last card is answered, and shows the score", async () => {
		const user = await startQuiz();

		const got = await answer(user, true);
		const missed = await answer(user, false);
		expect(saveQuizResults).not.toHaveBeenCalled();
		const last = await answer(user, true);

		expect(saveQuizResults).toHaveBeenCalledOnce();
		expect(vi.mocked(saveQuizResults).mock.calls[0][0]).toEqual(
			expect.arrayContaining([
				{ id: got.id, correct: true },
				{ id: missed.id, correct: false },
				{ id: last.id, correct: true },
			]),
		);
		expect(screen.getByText("67%")).toBeInTheDocument();
		expect(screen.getByText("2 of 3 correct")).toBeInTheDocument();
		expect(screen.getByRole("list")).toHaveTextContent(missed.japaneseText);
		expect(await screen.findByText("Results saved")).toBeInTheDocument();
	});

	it("lets the user retry a failed save", async () => {
		vi.mocked(saveQuizResults)
			.mockResolvedValueOnce({ error: "Couldn't save your results. Please try again." })
			.mockResolvedValueOnce({ error: null });
		const user = await startQuiz();
		for (let i = 0; i < WORDS.length; i++) await answer(user, true);

		expect(await screen.findByRole("alert")).toHaveTextContent("Couldn't save your results.");
		await user.click(button("Retry"));

		expect(await screen.findByText("Results saved")).toBeInTheDocument();
		expect(saveQuizResults).toHaveBeenCalledTimes(2);
		expect(vi.mocked(saveQuizResults).mock.calls[1]).toEqual(vi.mocked(saveQuizResults).mock.calls[0]);
	});

	it("offers only a retry of the missed words, which is a round that saves too", async () => {
		const user = await startQuiz();
		await answer(user, true);
		const missed = await answer(user, false);
		await answer(user, true);
		await screen.findByText("Results saved");

		expect(screen.queryByRole("button", { name: "New session" })).toBeNull();
		await user.click(button("Retry missed (1)"));

		// The retry round has just the missed word
		expect(screen.getAllByRole("button", { name: /^Card \d/ })).toHaveLength(1);
		expect(currentWord()).toBe(missed);
		await answer(user, true);

		expect(saveQuizResults).toHaveBeenCalledTimes(2);
		expect(vi.mocked(saveQuizResults).mock.calls[1][0]).toEqual([{ id: missed.id, correct: true }]);
		expect(screen.getByText("1 of 1 correct")).toBeInTheDocument();
		expect(await screen.findByText("Results saved")).toBeInTheDocument();
		// No misses left: now a new session
		expect(screen.queryByRole("button", { name: /Retry missed/ })).toBeNull();
		await user.click(button("New session"));
		expect(button("Start")).toBeInTheDocument();
	});

	it("keeps offering a retry while words are still missed", async () => {
		const user = await startQuiz();
		for (let i = 0; i < WORDS.length; i++) await answer(user, false);
		await user.click(await screen.findByRole("button", { name: "Retry missed (3)" }));

		await answer(user, true);
		await answer(user, false);
		await answer(user, false);

		expect(await screen.findByRole("button", { name: "Retry missed (2)" })).toBeEnabled();
		expect(screen.queryByRole("button", { name: "New session" })).toBeNull();
	});

	it("waits for the save before a retry", async () => {
		let finishSave: (v: { error: null }) => void = () => {};
		vi.mocked(saveQuizResults).mockReturnValue(new Promise((resolve) => (finishSave = resolve)));
		const user = await startQuiz();
		for (let i = 0; i < WORDS.length; i++) await answer(user, false);

		expect(button("Retry missed (3)")).toBeDisabled();
		finishSave({ error: null });
		await waitFor(() => expect(button("Retry missed (3)")).toBeEnabled());
	});

	it("waits for the save before a new session, which starts at setup with the last choices", async () => {
		let finishSave: (v: { error: null }) => void = () => {};
		vi.mocked(saveQuizResults).mockReturnValue(new Promise((resolve) => (finishSave = resolve)));
		const user = userEvent.setup();
		render(<Quiz />);
		await user.click(screen.getByRole("radio", { name: /Latest/ }));
		await user.click(button("Start"));
		await screen.findByRole("button", { name: /Show the Japanese$/ });
		for (let i = 0; i < WORDS.length; i++) await answer(user, true);

		expect(button("New session")).toBeDisabled();
		finishSave({ error: null });
		await waitFor(() => expect(button("New session")).toBeEnabled());
		await user.click(button("New session"));

		expect(screen.getByRole("radio", { name: /Latest/ })).toBeChecked();
		expect(button("Start")).toBeInTheDocument();
	});
});
