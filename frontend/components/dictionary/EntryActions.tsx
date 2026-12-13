"use client";

import { useState } from "react";
import { Pencil, Trash2 } from "lucide-react";
import DeleteWordDialog from "./DeleteWordDialog";
import WordModal from "./WordModal";
import type { DictionaryEntry } from "@/lib/dictionary/types";

const ICON_BUTTON_CLASS = "rounded-lg p-1.5 text-gray-400 transition-colors";

/** The edit and delete buttons of one dictionary entry, and the dialogs they open. */
export default function EntryActions({ entry }: { entry: DictionaryEntry }) {
	const [open, setOpen] = useState<"edit" | "delete" | null>(null);
	const close = () => setOpen(null);

	return (
		<div className="flex shrink-0 items-center gap-0.5">
			<button
				type="button"
				aria-label={`Edit ${entry.japaneseText}`}
				title="Edit"
				onClick={() => setOpen("edit")}
				className={`${ICON_BUTTON_CLASS} hover:bg-gray-100 hover:text-indigo-600 dark:hover:bg-gray-800 dark:hover:text-indigo-400`}
			>
				<Pencil size={15} aria-hidden="true" />
			</button>
			<button
				type="button"
				aria-label={`Delete ${entry.japaneseText}`}
				title="Delete"
				onClick={() => setOpen("delete")}
				className={`${ICON_BUTTON_CLASS} hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-900/30 dark:hover:text-red-400`}
			>
				<Trash2 size={15} aria-hidden="true" />
			</button>
			{/* Mounted only while open, so the form starts from the entry as it is now */}
			{open === "edit" && <WordModal entry={entry} onClose={close} onSaved={close} />}
			{open === "delete" && <DeleteWordDialog entry={entry} onClose={close} onDeleted={close} />}
		</div>
	);
}
