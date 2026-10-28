/** The Fryto F mark from public/brand. Decorative: the app name sits beside it. */
export default function BrandMark({
  className = "size-9",
}: {
  className?: string;
}) {
  return (
    <img
      src="/brand/fryto-logo.svg"
      alt=""
      className={`object-contain ${className}`}
    />
  );
}
