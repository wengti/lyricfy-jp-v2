import { Layers } from "lucide-react";
import Quiz from "@/components/quiz/Quiz";

// Flashcard quiz on the dictionary's words, English → Japanese. Everything after the title runs
// in the browser: the words are fetched when the user presses Start.
export default function QuizPage() {
	return (
		<div className="mx-auto max-w-md px-4 py-8">
			<div className="mb-6 flex items-center gap-2">
				<Layers size={22} className="text-indigo-600 dark:text-indigo-400" />
				<h1 className="text-xl font-bold text-gray-900 dark:text-gray-100">Quiz</h1>
			</div>
			<Quiz />
		</div>
	);
}
