// Matchers do @testing-library/jest-dom (toBeDisabled, toHaveAttribute,
// toHaveValue…) tipados para a suíte de testes. O runtime já entra via
// vitest.setup.ts; este arquivo só dá os TIPOS ao tsrs/tsc (o tsconfig tem
// "types": ["node"], então nada de framework entra por ali).
import '@testing-library/jest-dom/vitest';
