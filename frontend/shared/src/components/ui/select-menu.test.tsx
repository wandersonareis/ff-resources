import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { SelectMenu } from './select-menu';

afterEach(cleanup);

const OPTIONS = [
  { id: 'json', label: 'JSON' },
  { id: 'csv', label: 'CSV' },
];

describe('SelectMenu', () => {
  it('mostra o valor atual e escolhe outra opção pelo menu no tema do app', async () => {
    const onChange = vi.fn();
    render(<SelectMenu label="Formato" value="json" options={OPTIONS} onChange={onChange} />);

    const trigger = screen.getByRole('button', { name: 'Formato: JSON' });
    expect(trigger).toHaveTextContent('JSON');
    fireEvent.pointerDown(trigger, { button: 0, ctrlKey: false });
    fireEvent.click(trigger);

    fireEvent.click(await screen.findByRole('menuitemradio', { name: 'CSV' }));
    expect(onChange).toHaveBeenCalledWith('csv');
  });
});
