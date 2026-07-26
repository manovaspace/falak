export default function HomePage() {
  return (
    <main className="fryto-ops mx-auto flex min-h-dvh w-full max-w-lg flex-col px-4 py-8">
      <header className="space-y-2">
        <p
          className="text-sm font-semibold tracking-wide uppercase"
          style={{ color: "var(--fryto-anabi)" }}
        >
          Fryto
        </p>
        <h1
          className="text-3xl font-bold tracking-tight"
          style={{ color: "var(--fryto-charcoal)" }}
        >
          Fryto Ops
        </h1>
        <p className="text-base" style={{ color: "var(--fryto-steel)" }}>
          Phone-first inventory ledger. Scaffold ready.
        </p>
      </header>
    </main>
  );
}
