import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import { DictionaryEntryCard, DictionaryEntryRow, ScoreBadge } from "./DictionaryEntry";
import type { DictionaryEntry } from "@/lib/dictionary/types";
import { makeEntry } from "@/lib/test-utils/dictionary";

// The edit and delete buttons are tested in EntryActions.test.tsx
vi.mock("@/app/actions/dictionary", () => ({}));

const full = makeEntry({
	exampleJapanese: "雨が降る。",
	exampleFurigana: [
		{ original: "雨", reading: "あめ" },
		{ original: "が", reading: null },
		{ original: "降", reading: "ふ" },
		{ original: "る。", reading: null },
	],
	exampleEnglish: "It rains.",
	sourceSong: "夜に駆ける",
	sourceArtist: "YOASOBI",
	tags: ["weather", "n5"],
	attemptCount: 4,
	successCount: 3,
});

function renderRow(entry: DictionaryEntry) {
	return render(
		<table>
			<tbody>
				<DictionaryEntryRow entry={entry} />
			</tbody>
		</table>,
	);
}

describe("DictionaryEntryRow", () => {
	it("shows the word, reading, translation, example, source and tags", () => {
		const { container } = renderRow(full);

		expect(screen.getByText("雨", { selector: "div" })).toBeInTheDocument();
		expect(screen.getByText("あめ", { selector: "div" })).toBeInTheDocument();
		expect(screen.getByText("rain")).toBeInTheDocument();
		expect(screen.getByText("It rains.")).toBeInTheDocument();
		expect(screen.getByText("夜に駆ける — YOASOBI")).toBeInTheDocument();
		expect(screen.getByText("weather")).toBeInTheDocument();
		expect(screen.getByText("n5")).toBeInTheDocument();
		expect(screen.getByText("75%")).toBeInTheDocument();

		// Readings go above the kanji; kana segments get none
		const readings = Array.from(container.querySelectorAll("rt")).map((rt) => rt.textContent);
		expect(readings).toEqual(["あめ", "ふ"]);
	});

	it("shows the plain example when it has no readings", () => {
		const { container } = renderRow(makeEntry({ exampleJapanese: "雨が降る。" }));

		expect(screen.getByText("雨が降る。")).toBeInTheDocument();
		expect(container.querySelector("ruby")).toBeNull();
	});

	it("shows the song without an artist", () => {
		renderRow(makeEntry({ sourceSong: "Spica" }));
		expect(screen.getByText("Spica")).toBeInTheDocument();
	});
});

describe("DictionaryEntryCard", () => {
	it("shows the same details as the row", () => {
		render(
			<ul>
				<DictionaryEntryCard entry={full} />
			</ul>,
		);

		expect(screen.getByRole("listitem")).toHaveTextContent("雨");
		expect(screen.getByText("rain")).toBeInTheDocument();
		expect(screen.getByText("It rains.")).toBeInTheDocument();
		expect(screen.getByText("夜に駆ける — YOASOBI")).toBeInTheDocument();
		expect(screen.getByText("weather")).toBeInTheDocument();
		expect(screen.getByText("75%")).toBeInTheDocument();
	});
});

describe("ScoreBadge", () => {
	it("shows nothing for a word never quizzed", () => {
		const { container } = render(<ScoreBadge attempts={0} successes={0} />);
		expect(container).toBeEmptyDOMElement();
	});

	it.each([
		[5, 4, "80%", "text-green-600"],
		[2, 1, "50%", "text-yellow-600"],
		[3, 1, "33%", "text-red-600"],
	])("colours %i attempts with %i successes as %s", (attempts, successes, pct, color) => {
		render(<ScoreBadge attempts={attempts} successes={successes} />);
		const badge = screen.getByText(pct);
		expect(badge).toHaveClass(color);
		expect(badge).toHaveTextContent(`${pct} · ${attempts}×`);
	});
});
