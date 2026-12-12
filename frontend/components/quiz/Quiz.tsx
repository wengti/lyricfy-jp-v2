"use client";

import { useState } from "react";
import Link from "next/link";
import { loadQuizWords, saveQuizResults } from "@/app/actions/quiz";
import type { DictionaryEntry } from "@/lib/dictionary/types";
import { DEFAULT_WORD_COUNT, type QuizMode, type QuizResult } from "@/lib/quiz/types";
import QuizSession from "./QuizSession";
import QuizSetup, { parseWordCount } from "./QuizSetup";
import QuizSummary, { type SaveState } from "./QuizSummary";

type Phase =
	| { name: "setup" }
	| { name: "empty" } // the dictionary has no words to quiz
	| { name: "session"; words: DictionaryEntry[] }
	| { name: "summary"; words: DictionaryEntry[]; results: QuizResult[]; save: SaveState };

function shuffle<T>(items: T[]): T[] {
	const a = [...items];
	for (let i = a.length - 1; i > 0; i--) {
		const j = Math.floor(Math.random() * (i + 1));
		[a[i], a[j]] = [a[j], a[i]];
	}
	return a;
}

// The quiz page: setup (how to pick the words) → flashcards → summary. A summary with missed
// words offers a retry of just those words, a round like any other; once a round has no misses,
// a new session goes back to setup, which keeps the last mode and count. Each finished round,
// retries included, saves its words' counts; a round quit part way saves nothing.
export default function Quiz() {
	const [phase, setPhase] = useState<Phase>({ name: "setup" });
	const [mode, setMode] = useState<QuizMode>("random");
	const [count, setCount] = useState(String(DEFAULT_WORD_COUNT));
	const [loading, setLoading] = useState(false);
	const [error, setError] = useState<string | null>(null);

	async function start() {
		const n = parseWordCount(count);
		if (n === null) return;
		setLoading(true);
		setError(null);
		try {
			const { words, error } = await loadQuizWords(mode, n);
			if (error !== null) {
				setError(error);
			} else if (words.length === 0) {
				setPhase({ name: "empty" });
			} else {
				// Latest comes back newest first; shuffle so the order isn't a giveaway
				setPhase({ name: "session", words: shuffle(words) });
			}
		} catch {
			setError("Something went wrong. Please try again.");
		} finally {
			setLoading(false);
		}
	}

	async function save(words: DictionaryEntry[], results: QuizResult[]) {
		setPhase({ name: "summary", words, results, save: { status: "saving" } });
		let next: SaveState;
		try {
			const { error } = await saveQuizResults(results);
			next = error === null ? { status: "saved" } : { status: "failed", error };
		} catch {
			next = { status: "failed", error: "Couldn't save your results. Please try again." };
		}
		// Only if the user is still looking at this quiz's summary
		setPhase((p) => (p.name === "summary" && p.results === results ? { ...p, save: next } : p));
	}

	switch (phase.name) {
		case "setup":
			return (
				<QuizSetup
					mode={mode}
					count={count}
					onModeChange={setMode}
					onCountChange={setCount}
					onStart={start}
					loading={loading}
					error={error}
				/>
			);
		case "empty":
			return (
				<div className="rounded-2xl border border-dashed border-gray-200 py-12 text-center dark:border-gray-700">
					<p className="text-sm text-gray-500 dark:text-gray-400">No words in your dictionary yet.</p>
					<Link
						href="/dictionary"
						className="mt-2 block text-sm font-medium text-indigo-600 hover:underline dark:text-indigo-400"
					>
						Add some words first
					</Link>
				</div>
			);
		case "session":
			return (
				<QuizSession
					words={phase.words}
					onFinish={(results) => save(phase.words, results)}
					onQuit={() => setPhase({ name: "setup" })}
				/>
			);
		case "summary":
			return (
				<QuizSummary
					words={phase.words}
					results={phase.results}
					save={phase.save}
					onRetrySave={() => save(phase.words, phase.results)}
					onRetryMissed={(missed) => setPhase({ name: "session", words: shuffle(missed) })}
					onNewSession={() => setPhase({ name: "setup" })}
				/>
			);
	}
}
