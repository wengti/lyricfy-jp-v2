"use client";

import { useEffect, useRef, useState } from "react";
import { LoaderCircle } from "lucide-react";
import { deleteEntry } from "@/app/actions/dictionary";
import type { DictionaryEntry } from "@/lib/dictionary/types";

// Asks the user to confirm deleting a word before it's gone for good. Like WordModal, it's a
// native modal <dialog>. Cancel has the focus, so a stray Enter doesn't delete.
export default function DeleteWordDialog({
	entry,
	onClose,
	onDeleted,
}: {
	entry: DictionaryEntry;
	onClose: () => void;
	onDeleted: () => void;
}) {
	const dialog = useRef<HTMLDialogElement>(null);
	const cancelButton = useRef<HTMLButtonElement>(null);
	const [busy, setBusy] = useState(false);
	const [error, setError] = useState<string | null>(null);

	useEffect(() => {
		const el = dialog.current;
		el?.showModal();
		cancelButton.current?.focus();
		return () => el?.close();
	}, []);

	async function confirm() {
		setBusy(true);
		setError(null);
		try {
			const result = await deleteEntry(entry.id);
			if (!result.error) {
				onDeleted();
				return;
			}
			setError(result.error);
		} catch {
			setError("Can't reach the server. Please try again in a moment.");
		}
		setBusy(false);
	}

	return (
		<dialog
			ref={dialog}
			aria-labelledby="delete-word-title"
			aria-describedby="delete-word-description"
			onCancel={(e) => {
				if (busy) e.preventDefault();
			}}
			// See WordModal for why it checks the dialog isn't open
			onClose={(e) => {
				if (!e.currentTarget.open) onClose();
			}}
			className="m-auto w-[calc(100%-2rem)] max-w-sm rounded-2xl bg-white p-6 shadow-xl backdrop:bg-black/40 dark:bg-gray-900"
		>
			<h2 id="delete-word-title" className="font-semibold text-gray-900 dark:text-gray-100">
				Delete this word?
			</h2>
			<div id="delete-word-description" className="mt-3 text-sm text-gray-600 dark:text-gray-400">
				<p>
					<span lang="ja" className="font-medium text-gray-900 dark:text-gray-100">
						{entry.japaneseText}
					</span>{" "}
					<span lang="ja">({entry.hiragana})</span> — {entry.englishTranslation}
				</p>
				<p className="mt-2">It will be removed with its example and quiz history. This can&apos;t be undone.</p>
			</div>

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
					ref={cancelButton}
					type="button"
					onClick={onClose}
					disabled={busy}
					className="rounded-lg px-4 py-2 text-sm text-gray-600 hover:bg-gray-100 disabled:opacity-50 dark:text-gray-400 dark:hover:bg-gray-800"
				>
					Cancel
				</button>
				<button
					type="button"
					onClick={confirm}
					disabled={busy}
					className="flex items-center gap-1.5 rounded-lg bg-red-600 px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-red-700 disabled:opacity-60"
				>
					{busy && <LoaderCircle size={14} aria-hidden="true" className="animate-spin" />}
					{busy ? "Deleting…" : "Delete"}
				</button>
			</div>
		</dialog>
	);
}
