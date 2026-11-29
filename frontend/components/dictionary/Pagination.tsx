import Link from "next/link";
import { ChevronLeft, ChevronRight } from "lucide-react";

// Previous/next pager for the dictionary. Pages are plain links (?page=N), so the page renders
// on the server and needs no client JavaScript. Hidden when everything fits on one page.
//
// The full pager sits under the list with "Page X of Y"; the compact one sits in the header,
// arrows only, so you can change page without scrolling down.

export function pageHref(page: number): string {
	return page <= 1 ? "/dictionary" : `/dictionary?page=${page}`;
}

function PageButton({ page, label, disabled, compact, children }: {
	page: number;
	label: string;
	disabled: boolean;
	compact: boolean;
	children: React.ReactNode;
}) {
	const base = `block rounded-lg border border-gray-300 text-gray-500 dark:border-gray-600 dark:text-gray-400 ${
		compact ? "p-1" : "p-1.5"
	}`;
	if (disabled) {
		return (
			<span aria-disabled="true" aria-label={label} className={`${base} opacity-40`}>
				{children}
			</span>
		);
	}
	return (
		<Link href={pageHref(page)} aria-label={label} className={`${base} hover:bg-gray-100 dark:hover:bg-gray-800`}>
			{children}
		</Link>
	);
}

export default function Pagination({ page, totalPages, compact = false }: {
	page: number;
	totalPages: number;
	compact?: boolean;
}) {
	if (totalPages <= 1) return null;
	const iconSize = compact ? 14 : 16;
	return (
		<nav
			aria-label={compact ? "Pagination (top)" : "Pagination"}
			className={compact ? "flex items-center gap-1" : "mt-4 flex items-center justify-center gap-2"}
		>
			<PageButton page={page - 1} label="Previous page" disabled={page <= 1} compact={compact}>
				<ChevronLeft size={iconSize} />
			</PageButton>
			{!compact && (
				<span className="text-sm text-gray-600 dark:text-gray-400">
					Page <strong>{page}</strong> of <strong>{totalPages}</strong>
				</span>
			)}
			<PageButton page={page + 1} label="Next page" disabled={page >= totalPages} compact={compact}>
				<ChevronRight size={iconSize} />
			</PageButton>
		</nav>
	);
}
