// Adds DOM matchers such as toBeInTheDocument(), toBeDisabled(), toHaveTextContent()
import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/react";
import { afterEach } from "vitest";

afterEach(() => {
	// Unmount whatever the test rendered, and reset browser state shared between tests
	cleanup();
	if (typeof document !== "undefined") {
		document.documentElement.className = "";
		localStorage.clear();
	}
});

// jsdom has no modal dialogs: these open and close them, without the focus trap or Escape key
if (typeof HTMLDialogElement !== "undefined") {
	HTMLDialogElement.prototype.showModal = function () {
		this.open = true;
	};
	HTMLDialogElement.prototype.close = function () {
		if (!this.open) return;
		this.open = false;
		this.dispatchEvent(new Event("close"));
	};
}
