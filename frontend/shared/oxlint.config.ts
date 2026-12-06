import { defineConfig } from 'oxlint';

/**
 * Regras que o Biome não cobre (React Compiler + type-aware), as mesmas dos
 * apps: o pacote é consumido pelos dois, então passa pelo mesmo crivo.
 * `categories.correctness = off` evita diagnóstico duplicado com o Biome.
 */
export default defineConfig({
  plugins: ['react', 'typescript'],
  categories: { correctness: 'off' },
  options: { typeAware: true, typeCheck: false },
  rules: {
    // React Compiler — sem equivalente no Biome.
    'react/error-boundaries': 'error',
    'react/globals': 'error',
    'react/immutability': 'error',
    'react/incompatible-library': 'warn',
    'react/preserve-manual-memoization': 'warn',
    'react/purity': 'error',
    'react/refs': 'error',
    'react/set-state-in-effect': 'warn',
    'react/set-state-in-render': 'error',
    'react/static-components': 'warn',
    'react/use-memo': 'warn',
    'react/void-use-memo': 'warn',

    // Type-aware que o Biome não tem.
    'typescript/await-thenable': 'error',
    'typescript/no-floating-promises': 'warn',
  },
  ignorePatterns: ['coverage/**', 'node_modules/**'],
});
