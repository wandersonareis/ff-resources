'use client';

import { ExportLangsMenu as SharedExportLangsMenu } from '@ff-resources/ui';
import { exportLangs, useExportLangs } from '@/lib/ffx/export-langs';

/** Seletor de idiomas do header, ligado ao store do FF13 (default dinâmico). */
export function ExportLangsMenu() {
  const { available, checked, defaultLang } = useExportLangs();
  return (
    <SharedExportLangsMenu
      available={available}
      checked={checked}
      defaultLang={defaultLang}
      onToggle={(code) => exportLangs.toggle(code)}
    />
  );
}
