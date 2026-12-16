import '@testing-library/jest-dom/vitest';

// jsdom não implementa ResizeObserver; o Radix (popper/tooltip, usado pelos
// diálogos) consulta o tamanho do trigger no layout effect.
if (!('ResizeObserver' in globalThis)) {
  class ResizeObserverStub {
    observe(): void {}
    unobserve(): void {}
    disconnect(): void {}
  }
  globalThis.ResizeObserver = ResizeObserverStub as unknown as typeof ResizeObserver;
}
