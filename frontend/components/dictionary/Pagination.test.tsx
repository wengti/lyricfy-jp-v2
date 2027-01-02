import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import Pagination, { pageHref } from "./Pagination";

describe("Pagination", () => {
	it("is hidden when everything fits on one page", () => {
		const { container } = render(<Pagination page={1} totalPages={1} />);
		expect(container).toBeEmptyDOMElement();
	});

	it("links to the neighbouring pages", () => {
		render(<Pagination page={2} totalPages={3} />);

		expect(screen.getByRole("navigation", { name: "Pagination" })).toHaveTextContent("Page 2 of 3");
		expect(screen.getByRole("link", { name: "Previous page" })).toHaveAttribute("href", "/dictionary");
		expect(screen.getByRole("link", { name: "Next page" })).toHaveAttribute("href", "/dictionary?page=3");
	});

	it("disables Previous on the first page", () => {
		render(<Pagination page={1} totalPages={3} />);

		expect(screen.queryByRole("link", { name: "Previous page" })).toBeNull();
		expect(screen.getByLabelText("Previous page")).toHaveAttribute("aria-disabled", "true");
	});

	it("disables Next on the last page", () => {
		render(<Pagination page={3} totalPages={3} />);

		expect(screen.queryByRole("link", { name: "Next page" })).toBeNull();
		expect(screen.getByLabelText("Next page")).toHaveAttribute("aria-disabled", "true");
	});
});

describe("Pagination, compact", () => {
	it("shows the arrows without the page info", () => {
		render(<Pagination page={2} totalPages={3} compact />);

		const nav = screen.getByRole("navigation", { name: "Pagination (top)" });
		expect(nav).not.toHaveTextContent("Page 2 of 3");
		expect(screen.getByRole("link", { name: "Previous page" })).toHaveAttribute("href", "/dictionary");
		expect(screen.getByRole("link", { name: "Next page" })).toHaveAttribute("href", "/dictionary?page=3");
	});

	it("disables the arrows at either end", () => {
		const { rerender } = render(<Pagination page={1} totalPages={2} compact />);
		expect(screen.getByLabelText("Previous page")).toHaveAttribute("aria-disabled", "true");

		rerender(<Pagination page={2} totalPages={2} compact />);
		expect(screen.getByLabelText("Next page")).toHaveAttribute("aria-disabled", "true");
	});

	it("is hidden when everything fits on one page", () => {
		const { container } = render(<Pagination page={1} totalPages={1} compact />);
		expect(container).toBeEmptyDOMElement();
	});
});

describe("pageHref", () => {
	it("keeps page 1 at the bare URL", () => {
		expect(pageHref(1)).toBe("/dictionary");
		expect(pageHref(4)).toBe("/dictionary?page=4");
	});

	it("keeps the search in the URL", () => {
		expect(pageHref(1, "neko")).toBe("/dictionary?q=neko");
		expect(pageHref(2, "neko")).toBe("/dictionary?q=neko&page=2");
		expect(pageHref(1, "a&b")).toBe("/dictionary?q=a%26b");
	});
});

describe("Pagination, searching", () => {
	it("keeps the search in the page links", () => {
		render(<Pagination page={2} totalPages={3} search="rain" />);

		expect(screen.getByRole("link", { name: "Previous page" })).toHaveAttribute("href", "/dictionary?q=rain");
		expect(screen.getByRole("link", { name: "Next page" })).toHaveAttribute("href", "/dictionary?q=rain&page=3");
	});
});

describe("Pagination, another list", () => {
	it("links to pages of the list at path", () => {
		render(<Pagination page={2} totalPages={3} path="/grammar" />);

		expect(screen.getByRole("link", { name: "Previous page" })).toHaveAttribute("href", "/grammar");
		expect(screen.getByRole("link", { name: "Next page" })).toHaveAttribute("href", "/grammar?page=3");
	});
});
