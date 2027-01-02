import { describe, expect, it } from "vitest";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HideAnswersToggle } from "./AnswerControls";
import { AnswerVisibilityProvider } from "./AnswerVisibility";
import GrammarTopic from "./GrammarTopic";
import { makeGrammarEntry, makeGrammarTopic } from "@/lib/test-utils/grammar";
import type { GrammarTopic as Topic } from "@/lib/grammar/types";

const pastTense = makeGrammarTopic({
	id: "t1",
	name: "Past tense",
	entries: [
		makeGrammarEntry({ id: "e1", question: "るverb (ichidan)", answer: "た" }),
		makeGrammarEntry({ id: "e2", position: 2, question: "るverb (godan)", answer: "った" }),
	],
});
const teForm = makeGrammarTopic({
	id: "t2",
	name: "Te form",
	entries: [makeGrammarEntry({ id: "e3", question: "るverb (ichidan)", answer: "て" })],
});

/** A page of the grammar as the layout and page put it together: the toggle, then the topics. */
function Page({ topics }: { topics: Topic[] }) {
	return (
		<>
			<HideAnswersToggle />
			{topics.map((topic, i) => (
				<GrammarTopic key={topic.id} topic={topic} number={i + 1} />
			))}
		</>
	);
}

function renderPage(topics: Topic[] = [pastTense, teForm]) {
	const user = userEvent.setup();
	const view = render(
		<AnswerVisibilityProvider>
			<Page topics={topics} />
		</AnswerVisibilityProvider>,
	);
	return { user, ...view };
}

const toggle = () => screen.getByRole("button", { name: "Hide answers" });
const topic = (name: string) => screen.getByRole("region", { name });
const revealButtons = (name: string) => within(topic(name)).queryAllByRole("button", { name: "Reveal" });

describe("revision mode", () => {
	it("shows every answer until it's turned on", () => {
		renderPage();

		expect(toggle()).toHaveAttribute("aria-pressed", "false");
		expect(screen.getByText("った")).toBeInTheDocument();
		expect(screen.queryByRole("button", { name: "Reveal" })).toBeNull();
		expect(screen.queryByRole("button", { name: /all answers/ })).toBeNull();
	});

	it("replaces every answer with a reveal button, and remembers it", async () => {
		const { user } = renderPage();

		await user.click(toggle());

		expect(toggle()).toHaveAttribute("aria-pressed", "true");
		for (const answer of ["た", "った", "て"]) {
			expect(screen.queryByText(answer)).toBeNull();
		}
		expect(revealButtons("1. Past tense")).toHaveLength(2);
		expect(revealButtons("2. Te form")).toHaveLength(1);
		// The questions stay
		expect(within(topic("1. Past tense")).getByText("るverb (godan)")).toBeInTheDocument();
		expect(localStorage.getItem("grammar-hide-answers")).toBe("1");
	});

	it("reveals one entry's answer", async () => {
		const { user } = renderPage();
		await user.click(toggle());

		await user.click(revealButtons("1. Past tense")[1]);

		expect(screen.getByText("った")).toBeInTheDocument();
		expect(screen.queryByText("た")).toBeNull();
		expect(revealButtons("1. Past tense")).toHaveLength(1);
	});

	it("reveals a whole topic, then hides it again", async () => {
		const { user } = renderPage();
		await user.click(toggle());

		await user.click(screen.getByRole("button", { name: "Reveal all answers in Past tense" }));

		expect(within(topic("1. Past tense")).getByText("た")).toBeInTheDocument();
		expect(within(topic("1. Past tense")).getByText("った")).toBeInTheDocument();
		// Other topics stay hidden
		expect(revealButtons("2. Te form")).toHaveLength(1);

		await user.click(screen.getByRole("button", { name: "Hide all answers in Past tense" }));

		expect(revealButtons("1. Past tense")).toHaveLength(2);
	});

	it("offers to hide a topic once its entries have all been revealed one by one", async () => {
		const { user } = renderPage();
		await user.click(toggle());

		await user.click(revealButtons("2. Te form")[0]);

		expect(screen.getByRole("button", { name: "Hide all answers in Te form" })).toBeInTheDocument();
	});

	it("shows everything when turned off, and hides everything again when turned back on", async () => {
		const { user } = renderPage();
		await user.click(toggle());
		await user.click(revealButtons("1. Past tense")[0]);

		await user.click(toggle());
		expect(toggle()).toHaveAttribute("aria-pressed", "false");
		expect(screen.getByText("た")).toBeInTheDocument();
		expect(screen.getByText("て")).toBeInTheDocument();
		expect(localStorage.getItem("grammar-hide-answers")).toBeNull();

		// What was revealed before doesn't stay revealed
		await user.click(toggle());
		expect(screen.queryByText("た")).toBeNull();
	});

	it("carries over to the next page", async () => {
		const { user, rerender } = renderPage([pastTense]);
		await user.click(toggle());

		// Changing page swaps the topics under the layout, which stays mounted
		rerender(
			<AnswerVisibilityProvider>
				<Page topics={[teForm]} />
			</AnswerVisibilityProvider>,
		);

		expect(toggle()).toHaveAttribute("aria-pressed", "true");
		expect(screen.queryByText("て")).toBeNull();
		expect(revealButtons("1. Te form")).toHaveLength(1);
	});

	it("starts on when it was left on (after leaving the page or reloading)", () => {
		localStorage.setItem("grammar-hide-answers", "1");
		renderPage();

		expect(toggle()).toHaveAttribute("aria-pressed", "true");
		expect(screen.queryByText("た")).toBeNull();
	});
});
