/** Item de template com a tag canônica e as classes da sprite (na ordem). */
export interface TemplateItem {
  /** Tag completa, ex: {BUTTON:31:X}. */
  value: string;
  /** Classes CSS dos tiles na sprite public/pad_icon.png (sequência). */
  cls: string[];
}

export interface IconTemplate {
  label: string;
  value: string;
}

/**
 * buttonMap completo exposto ao menu Botões — espelho do Go
 * (backend/core/encoding/encoding_players.go) na arte do Xbox do jogo:
 * 30 TRIANGLE→Y, 31 X→A, 32 CIRCLE→B, 33 SQUARE→X.
 * Dummy/Dummy2 (0x2D, 0x2E) ficam de fora: são dummies legados sem glifo
 * na sprite, e o chip deles continua textual.
 */
export const BUTTON_ITEMS: TemplateItem[] = [
  { value: '{BUTTON:30:TRIANGLE}', cls: ['gb-y'] },
  { value: '{BUTTON:31:X}', cls: ['gb-a'] },
  { value: '{BUTTON:32:CIRCLE}', cls: ['gb-b'] },
  { value: '{BUTTON:33:SQUARE}', cls: ['gb-x'] },
  { value: '{BUTTON:34:L1}', cls: ['gb-lb'] },
  { value: '{BUTTON:35:R1}', cls: ['gb-rb'] },
  { value: '{BUTTON:36:L2}', cls: ['gb-lt'] },
  { value: '{BUTTON:37:R2}', cls: ['gb-rt'] },
  { value: '{BUTTON:38:START}', cls: ['gb-start'] },
  { value: '{BUTTON:39:SELECT}', cls: ['gb-back'] },
];

/**
 * buttonMap dos direcionais (0x40–0x4F) completo — sequências de setas na
 * ordem do nome do código (como o jogo renderiza). "Direcional" (0x40) e
 * "All" (0x4F) usam o cursor ✛ do pad.
 */
export const DPAD_ITEMS: TemplateItem[] = [
  { value: '{BUTTON:40:Direcional}', cls: ['gb-cursor'] },
  { value: '{BUTTON:41:Direcional UP}', cls: ['gb-arrow-up'] },
  { value: '{BUTTON:42:Direcional RIGHT}', cls: ['gb-arrow-right'] },
  { value: '{BUTTON:43:Direcional Up+Right}', cls: ['gb-arrow-up', 'gb-arrow-right'] },
  { value: '{BUTTON:44:Direcional DOWN}', cls: ['gb-arrow-down'] },
  { value: '{BUTTON:45:Direcional Up+Down}', cls: ['gb-arrow-up', 'gb-arrow-down'] },
  { value: '{BUTTON:46:Direcional Down+Right}', cls: ['gb-arrow-down', 'gb-arrow-right'] },
  {
    value: '{BUTTON:47:Direcional Up+Right+Down}',
    cls: ['gb-arrow-up', 'gb-arrow-right', 'gb-arrow-down'],
  },
  { value: '{BUTTON:48:Direcional LEFT}', cls: ['gb-arrow-left'] },
  { value: '{BUTTON:49:Direcional Up+Left}', cls: ['gb-arrow-up', 'gb-arrow-left'] },
  { value: '{BUTTON:4A:Direcional Left+Right}', cls: ['gb-arrow-left', 'gb-arrow-right'] },
  {
    value: '{BUTTON:4B:Direcional Up+Left+Right}',
    cls: ['gb-arrow-up', 'gb-arrow-left', 'gb-arrow-right'],
  },
  { value: '{BUTTON:4C:Direcional Left+Down}', cls: ['gb-arrow-left', 'gb-arrow-down'] },
  {
    value: '{BUTTON:4D:Direcional Up+Left+Down}',
    cls: ['gb-arrow-up', 'gb-arrow-left', 'gb-arrow-down'],
  },
  {
    value: '{BUTTON:4E:Direcional Left+Down+Right}',
    cls: ['gb-arrow-left', 'gb-arrow-down', 'gb-arrow-right'],
  },
  { value: '{BUTTON:4F:Direcional All}', cls: ['gb-cursor'] },
];

export const ICON_TEMPLATES: IconTemplate[] = [
  { label: 'Red Gate', value: '{ICON:80:Red Gate}' },
  { label: 'Green Gate', value: '{ICON:81:Green Gate}' },
  { label: 'Yellow Gate', value: '{ICON:82:Yellow Gate}' },
  { label: 'Blue Gate', value: '{ICON:83:Blue Gate}' },
];
