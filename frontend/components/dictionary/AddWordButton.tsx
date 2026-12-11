"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { Plus } from "lucide-react";
import AddWordModal from "./AddWordModal";
import { pageHref } from "./Pagination";

/** Opens the modal for adding a word to the dictionary. */
export default function AddWordButton() {
	const router = useRouter();
	const [open, setOpen] = useState(false);

	function handleSaved() {
		setOpen(false);
		// The new word is at the top of page 1: go there if a search or later page would hide it
		if (window.location.search) router.push(pageHref(1));
	}

	return (
		<>
			<button
				type="button"
				onClick={() => setOpen(true)}
				className="ml-auto flex items-center gap-1.5 rounded-lg bg-indigo-600 px-3 py-2 text-sm font-medium text-white transition-colors hover:bg-indigo-700"
			>
				<Plus size={16} aria-hidden="true" />
				Add word
			</button>
			{/* Mounted only while open, so it starts blank each time */}
			{open && <AddWordModal onClose={() => setOpen(false)} onSaved={handleSaved} />}
		</>
	);
}
