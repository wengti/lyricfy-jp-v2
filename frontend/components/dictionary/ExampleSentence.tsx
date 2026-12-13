import type { FuriganaSegment } from "@/lib/dictionary/types";

/** The example sentence, with readings above the kanji when there are any. */
export default function ExampleSentence({ text, furigana }: { text: string; furigana: FuriganaSegment[] | null }) {
	if (!furigana || furigana.length === 0) return <>{text}</>;
	return (
		<>
			{furigana.map((segment, i) =>
				segment.reading ? (
					<ruby key={i}>
						{segment.original}
						<rp>(</rp>
						<rt className="text-xs font-normal">{segment.reading}</rt>
						<rp>)</rp>
					</ruby>
				) : (
					<span key={i}>{segment.original}</span>
				),
			)}
		</>
	);
}
