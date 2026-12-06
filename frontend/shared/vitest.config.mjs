/// <reference types="vitest" />

import path from 'node:path';
import { fileURLToPath } from 'node:url';
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

const here = path.dirname(fileURLToPath(import.meta.url));

export default defineConfig({
  plugins: [react({ compiler: true })],
  resolve: {
    // O pacote se auto-referencia como `@ff-resources/ui/dto` em alguns
    // módulos; dentro da própria pasta o nome do pacote não está em
    // node_modules, então o alias aponta para src.
    alias: {
      '@ff-resources/ui': path.resolve(here, 'src'),
      'next-themes': path.resolve(here, 'src/theme.tsx'),
    },
    dedupe: [
      'react',
      'react-dom',
      'cn',
      'class-variance-authority',
      'radix-ui',
      'lucide-react',
      'sonner',
      'react-resizable-panels',
      '@tanstack/react-hotkeys',
      '@tanstack/react-store',
      '@tanstack/store',
      '@wailsio/runtime',
      '@tiptap/core',
      '@tiptap/pm',
      '@tiptap/starter-kit',
      '@tiptap/extension-color',
      '@tiptap/extension-text-style',
      '@tiptap/suggestion',
    ],
  },
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./vitest.setup.ts'],
    include: ['src/**/*.{test,spec}.{ts,tsx}'],
    coverage: {
      provider: 'v8',
      reporter: ['text', 'json', 'html'],
      exclude: ['**/node_modules/**', '**/*.d.ts', '**/*.config.*', 'vitest.setup.ts'],
    },
  },
});
