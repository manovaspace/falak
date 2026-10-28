type Mood = "calm" | "sad";

/**
 * Serving-cloche mascot for empty and error states. It draws in currentColor,
 * so the caller sets the tone with a text colour class.
 */
export default function ClocheMascot({
  mood = "calm",
  className = "size-16 text-muted-foreground",
}: {
  mood?: Mood;
  className?: string;
}) {
  return (
    <svg
      viewBox="0 0 64 64"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.5"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className={className}
    >
      <path d="M32 14c-2-2 2-4 0-7" strokeWidth="2" />
      <path d="M40 15c-2-2 2-4 0-7" strokeWidth="2" />
      <path d="M6 51h52" />
      <path d="M12 51c0-13 8-26 20-26s20 13 20 26" />
      <circle cx="32" cy="19" r="2.5" />
      <circle cx="26" cy="38" r="1.8" fill="currentColor" stroke="none" />
      <circle cx="38" cy="38" r="1.8" fill="currentColor" stroke="none" />
      <path d={mood === "sad" ? "M28 45q4-3 8 0" : "M27 42q5 5 10 0"} />
    </svg>
  );
}
