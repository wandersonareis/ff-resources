export function YkdMissingTextures({ missing }: { missing: string[] }) {
  return (
    <section>
      <h3 className="mb-1 font-medium">Texturas ausentes</h3>
      {missing.length === 0 ? (
        <p className="text-muted-foreground">Todas as texturas resolveram.</p>
      ) : (
        <ul className="space-y-0.5">
          {missing.map((name) => (
            <li key={name} className="text-amber-500">
              {name}
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
