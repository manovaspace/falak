const RINGS = [60, 120, 180, 240];

/**
 * The sign-in signature: concentric orbit rings with one body on the second
 * ring. Decorative only. It sits at the block-start inline-end corner on phones
 * and at the block-end inline-end corner on lg and wider, partly off-screen. The
 * body travels its orbit once on load; reduced motion keeps it still. It rests on
 * the side of the ring that faces the content, so it is always on screen.
 */
export function OrbitMotif() {
  return (
    <svg
      viewBox="0 0 400 400"
      aria-hidden="true"
      focusable="false"
      className={[
        "pointer-events-none absolute -inset-bs-20 -end-24 size-72 overflow-visible text-primary/20 rtl:-scale-x-100",
        "lg:inset-bs-auto lg:-inset-be-64 lg:-end-64 lg:size-184",
      ].join(" ")}
    >
      {RINGS.map((radius) => (
        <circle
          key={radius}
          cx="200"
          cy="200"
          r={radius}
          fill="none"
          stroke="currentColor"
          strokeWidth="1"
        />
      ))}
      <g className="origin-center [transform-box:view-box] animate-[orbit-travel_1.2s_ease-out_1_both] motion-reduce:animate-none">
        <circle
          cx="87"
          cy="159"
          r="5"
          fill="currentColor"
          className="text-primary/60"
        />
      </g>
    </svg>
  );
}

export default OrbitMotif;
