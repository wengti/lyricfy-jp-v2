"use client";

import { useEffect, useRef, useState } from "react";
import { LoaderCircle, Sparkles, X } from "lucide-react";
import { addEntry, updateEntry } from "@/app/actions/dictionary";
import type { DictionaryEntry, FuriganaSegment, NewEntry, Suggestion } from "@/lib/dictionary/types";

const INPUT_CLASS =
	"w-full rounded-lg border border-gray-300 px-3 py-2 text-base outline-none focus:border-indigo-500 focus:ring-2 focus:ring-indigo-200 disabled:opacity-60 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-100 dark:placeholder-gray-500 dark:focus:ring-indigo-800";
const LABEL_CLASS = "mb-1.5 block text-sm font-medium text-gray-700 dark:text-gray-300";
const SIDE_BUTTON_CLASS =
	"flex shrink-0 items-center gap-1.5 rounded-lg border border-gray-300 px-3 py-2 text-sm text-gray-600 transition-colors hover:bg-gray-50 disabled:opacity-50 dark:border-gray-600 dark:text-gray-400 dark:hover:bg-gray-800";

const EMPTY: NewEntry = {
	japaneseText: "",
	hiragana: "",
	englishTranslation: "",
	exampleJapanese: "",
	exampleFurigana: null,
	exampleEnglish: "",
	tags: [],
};

/** The form's starting values for editing an existing entry. */
function formValues(entry: DictionaryEntry): NewEntry {
	return {
		japaneseText: entry.japaneseText,
		hiragana: entry.hiragana,
		englishTranslation: entry.englishTranslation,
		exampleJapanese: entry.exampleJapanese ?? "",
		exampleFurigana: entry.exampleFurigana,
		exampleEnglish: entry.exampleEnglish ?? "",
		tags: entry.tags,
	};
}

const NETWORK_ERROR = "Can't reach the server. Please try again in a moment.";

/** tags plus the one being typed, unless it's blank or already there. */
function withTag(tags: string[], typed: string): string[] {
	const tag = typed.trim();
	return tag && !tags.includes(tag) ? [...tags, tag] : tags;
}

// The form for adding a word, or editing one when given `entry`, which it then starts from. Type
// the Japanese and press Autofill to have the AI suggest the rest, then review and save. It's a
// native modal <dialog>, which handles focus and Escape. Clicking outside doesn't close it, so a
// stray click can't lose what was typed.
export default function WordModal({
	entry: existing,
	onClose,
	onSaved,
}: {
	entry?: DictionaryEntry;
	onClose: () => void;
	onSaved: () => void;
}) {
	const dialog = useRef<HTMLDialogElement>(null);
	const firstInput = useRef<HTMLInputElement>(null);
	const autofillRequest = useRef<AbortController>(null);
	const [entry, setEntry] = useState(() => (existing ? formValues(existing) : EMPTY));
	const [tagInput, setTagInput] = useState("");
	const [busy, setBusy] = useState<"autofill" | "save" | null>(null);
	const [error, setError] = useState<string | null>(null);

	useEffect(() => {
		const el = dialog.current;
		el?.showModal();
		// showModal focuses the close button. (autoFocus won't do: React applies it before this.)
		firstInput.current?.focus();
		return () => {
			el?.close();
			autofillRequest.current?.abort();
		};
	}, []);

	function update(fields: Partial<NewEntry>) {
		setEntry((prev) => ({ ...prev, ...fields }));
	}

	async function autofill() {
		const controller = new AbortController();
		autofillRequest.current = controller;
		setBusy("autofill");
		setError(null);
		try {
			const res = await fetch("/api/dictionary/autofill", {
				method: "POST",
				headers: { "Content-Type": "application/json" },
				body: JSON.stringify({ japaneseText: entry.japaneseText }),
				signal: controller.signal,
			});
			const json = (await res.json()) as { data?: Suggestion; error?: string };
			if (json.data) {
				update(json.data);
			} else {
				setError(json.error ?? "Autofill failed. Please try again.");
			}
		} catch {
			if (controller.signal.aborted) return; // the modal was closed
			setError(NETWORK_ERROR);
		}
		setBusy(null);
	}

	async function save() {
		setBusy("save");
		setError(null);
		try {
			// A tag typed but not added yet is surely meant to be saved too
			const values = { ...entry, tags: withTag(entry.tags, tagInput) };
			const result = existing ? await updateEntry(existing.id, values) : await addEntry(values);
			if (!result.error) {
				onSaved();
				return;
			}
			setError(result.error);
		} catch {
			setError(NETWORK_ERROR);
		}
		setBusy(null);
	}

	function addTag() {
		update({ tags: withTag(entry.tags, tagInput) });
		setTagInput("");
	}

	return (
		<dialog
			ref={dialog}
			aria-labelledby="word-modal-title"
			// Escape mustn't close it mid-save: if saving failed, what was typed would be lost
			onCancel={(e) => {
				if (busy === "save") e.preventDefault();
			}}
			// Close events arrive late, so check it wasn't reopened since (React's development
			// mode runs the effect above twice)
			onClose={(e) => {
				if (!e.currentTarget.open) onClose();
			}}
			className="m-auto max-h-[calc(100dvh-2rem)] w-[calc(100%-2rem)] max-w-lg overflow-y-auto rounded-2xl bg-white shadow-xl backdrop:bg-black/40 dark:bg-gray-900"
		>
			<div className="flex items-center justify-between border-b border-gray-200 px-6 py-4 dark:border-gray-700">
				<h2 id="word-modal-title" className="font-semibold text-gray-900 dark:text-gray-100">
					{existing ? "Edit word" : "Add word"}
				</h2>
				<button
					type="button"
					aria-label="Close"
					onClick={onClose}
					disabled={busy === "save"}
					className="rounded p-1 text-gray-400 hover:text-gray-700 disabled:opacity-50 dark:hover:text-gray-200"
				>
					<X size={18} />
				</button>
			</div>

			<form
				className="px-6 py-5"
				onSubmit={(e) => {
					e.preventDefault();
					save();
				}}
			>
				{/* Locked while busy: an autofill must land on the word it was asked for */}
				<fieldset disabled={busy !== null} className="space-y-4">
					<div>
						<label htmlFor="word-japanese" className={LABEL_CLASS}>
							Japanese word / phrase <RequiredMark />
						</label>
						<div className="flex gap-2">
							<input
								ref={firstInput}
								id="word-japanese"
								lang="ja"
								required
								autoComplete="off"
								value={entry.japaneseText}
								onChange={(e) => update({ japaneseText: e.target.value })}
								className={INPUT_CLASS}
								placeholder="例：桜"
							/>
							<button
								type="button"
								onClick={autofill}
								disabled={!entry.japaneseText.trim()}
								className={SIDE_BUTTON_CLASS}
							>
								{busy === "autofill" ? <Spinner /> : <Sparkles size={14} aria-hidden="true" />}
								{busy === "autofill" ? "Filling…" : "Autofill"}
							</button>
						</div>
					</div>

					<div className="grid gap-4 sm:grid-cols-2">
						<div>
							<label htmlFor="word-hiragana" className={LABEL_CLASS}>
								Hiragana <RequiredMark />
							</label>
							<input
								id="word-hiragana"
								lang="ja"
								required
								autoComplete="off"
								value={entry.hiragana}
								onChange={(e) => update({ hiragana: e.target.value })}
								className={INPUT_CLASS}
								placeholder="さくら"
							/>
						</div>
						<div>
							<label htmlFor="word-english" className={LABEL_CLASS}>
								English <RequiredMark />
							</label>
							<input
								id="word-english"
								required
								autoComplete="off"
								value={entry.englishTranslation}
								onChange={(e) => update({ englishTranslation: e.target.value })}
								className={INPUT_CLASS}
								placeholder="cherry blossom"
							/>
						</div>
					</div>

					<div>
						<label htmlFor="word-example-japanese" className={LABEL_CLASS}>
							Example sentence (Japanese)
						</label>
						<textarea
							id="word-example-japanese"
							lang="ja"
							rows={2}
							value={entry.exampleJapanese}
							// The readings belong to the old sentence, so they go
							onChange={(e) => update({ exampleJapanese: e.target.value, exampleFurigana: null })}
							className={`resize-none ${INPUT_CLASS}`}
							placeholder="桜が咲いています。"
						/>
						{entry.exampleFurigana && (
							<FuriganaEditor
								segments={entry.exampleFurigana}
								onChange={(exampleFurigana) => update({ exampleFurigana })}
							/>
						)}
					</div>

					<div>
						<label htmlFor="word-example-english" className={LABEL_CLASS}>
							Example sentence (English)
						</label>
						<input
							id="word-example-english"
							autoComplete="off"
							value={entry.exampleEnglish}
							onChange={(e) => update({ exampleEnglish: e.target.value })}
							className={INPUT_CLASS}
							placeholder="The cherry blossoms are blooming."
						/>
					</div>

					<div>
						<label htmlFor="word-tag" className={LABEL_CLASS}>
							Tags
						</label>
						<div className="flex gap-2">
							<input
								id="word-tag"
								autoComplete="off"
								value={tagInput}
								onChange={(e) => setTagInput(e.target.value)}
								onKeyDown={(e) => {
									// Not the Enter that confirms Japanese input
									if (e.key === "Enter" && !e.nativeEvent.isComposing) {
										e.preventDefault();
										addTag();
									}
								}}
								className={INPUT_CLASS}
								placeholder="Press Enter to add a tag"
							/>
							<button type="button" aria-label="Add tag" onClick={addTag} className={SIDE_BUTTON_CLASS}>
								Add
							</button>
						</div>
						{entry.tags.length > 0 && (
							<ul className="mt-2 flex flex-wrap gap-1">
								{entry.tags.map((tag) => (
									<li
										key={tag}
										className="flex items-center gap-1 rounded-full bg-indigo-50 px-2 py-0.5 text-xs font-medium text-indigo-600 dark:bg-indigo-900/30 dark:text-indigo-400"
									>
										{tag}
										<button
											type="button"
											aria-label={`Remove tag ${tag}`}
											onClick={() => update({ tags: entry.tags.filter((t) => t !== tag) })}
											className="hover:text-indigo-900 dark:hover:text-indigo-200"
										>
											<X size={12} />
										</button>
									</li>
								))}
							</ul>
						)}
					</div>
				</fieldset>

				{error && (
					<div
						role="alert"
						className="mt-4 rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700 dark:bg-red-900/30 dark:text-red-300"
					>
						{error}
					</div>
				)}

				<div className="mt-6 flex justify-end gap-3">
					<button
						type="button"
						onClick={onClose}
						disabled={busy === "save"}
						className="rounded-lg px-4 py-2 text-sm text-gray-600 hover:bg-gray-100 disabled:opacity-50 dark:text-gray-400 dark:hover:bg-gray-800"
					>
						Cancel
					</button>
					<button
						type="submit"
						disabled={busy !== null}
						className="flex items-center gap-1.5 rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-indigo-700 disabled:opacity-60"
					>
						{busy === "save" && <Spinner />}
						{busy === "save" ? "Saving…" : existing ? "Save changes" : "Save word"}
					</button>
				</div>
			</form>
		</dialog>
	);
}

/** The example sentence with an editable reading under each piece that has one. */
function FuriganaEditor({ segments, onChange }: {
	segments: FuriganaSegment[];
	onChange: (segments: FuriganaSegment[]) => void;
}) {
	return (
		<div
			role="group"
			aria-label="Furigana"
			lang="ja"
			className="mt-2 flex flex-wrap items-start gap-x-0.5 gap-y-2 rounded-lg border border-gray-200 bg-gray-50 px-3 py-2 dark:border-gray-700 dark:bg-gray-800"
		>
			{segments.map((segment, i) => (
				<div key={i} className="flex flex-col items-center text-sm text-gray-800 dark:text-gray-200">
					{segment.original}
					{segment.reading !== null && (
						<input
							aria-label={`Reading of ${segment.original}`}
							value={segment.reading}
							onChange={(e) =>
								onChange(segments.map((s, j) => (j === i ? { ...s, reading: e.target.value } : s)))
							}
							style={{ width: `${Math.max(segment.reading.length, 1) + 1}em` }}
							className="rounded border border-gray-300 bg-white text-center text-base text-indigo-600 outline-none focus:border-indigo-400 sm:text-sm dark:border-gray-600 dark:bg-gray-700 dark:text-indigo-300"
						/>
					)}
				</div>
			))}
		</div>
	);
}

function RequiredMark() {
	return (
		<span aria-hidden="true" className="text-red-500">
			*
		</span>
	);
}

function Spinner() {
	return <LoaderCircle size={14} aria-hidden="true" className="animate-spin" />;
}
