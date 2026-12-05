# Frontend FF13

As regras do repositório estão no `AGENTS.md` da raiz.

Este app usa **Vite** (não Next) e **Bun** como único gerenciador:

```powershell
bun install
bun run dev
bun run build
bun run test
bun run check
```

Chunks seguem o fluxo do usuário, não o componente: `boot.tsx` monta o boot
comum, `main.tsx` abre o shell e `window.tsx` abre as janelas filhas. Cada
diálogo pesado é um `import()` lazy; `manualChunks` só separa `react` e
`tiptap`.
