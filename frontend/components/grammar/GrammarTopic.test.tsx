import { describe, expect, it } from "vitest";
import { render, screen, within } from "@testing-library/react";
import GrammarTopic, { entryLabel } from "./GrammarTopic";
import { makeGrammarEntry, makeGrammarTopic } from "@/lib/test-utils/grammar";

describe("GrammarTopic", () => {
	it("shows the topic's number and name, then each entry lettered with its question and answer", () => {
		render(
			<GrammarTopic
				number={3}
				topic={makeGrammarTopic({
					name: "Past tense",
					entries: [
						makeGrammarEntry({ id: "e1", position: 1, question: "るverb (ichidan)", answer: "た" }),
						makeGrammarEntry({ id: "e2", position: 2, question: "るverb (godan)", answer: "った" }),
					],
				})}
			/>,
		);

		const topic = screen.getByRole("region", { name: "3. Past tense" });
		const items = within(topic).getAllByRole("listitem");
		expect(items).toHaveLength(2);
		expect(items[0]).toHaveTextContent("aるverb (ichidan)た");
		expect(items[1]).toHaveTextContent("bるverb (godan)った");
	});

	it("says so when the topic has no entries", () => {
		render(<GrammarTopic number={1} topic={makeGrammarTopic({ entries: [] })} />);

		expect(screen.getByText("No entries yet.")).toBeInTheDocument();
		expect(screen.queryByRole("list")).toBeNull();
	});
});

describe("entryLabel", () => {
	it.each([
		[0, "a"],
		[1, "b"],
		[25, "z"],
		[26, "aa"],
		[27, "ab"],
		[51, "az"],
		[52, "ba"],
		[701, "zz"],
		[702, "aaa"],
	])("labels entry %i as %j", (index, want) => {
		expect(entryLabel(index)).toBe(want);
	});
});
