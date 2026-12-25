'use client';

import { ExportLangsMenu as SharedExportLangsMenu } from '@ff-resources/ui';
import { DEFAULT_LANG, exportLangs, useExportLangs } from '@/lib/ffx/export-langs';

/** Seletor de idiomas do header, ligado ao store do FFX (default us). */
export function ExportLangsMenu() {
  const { available, checked } = useExportLangs();
  return (
    <SharedExportLangsMenu
      available={available}
      checked={checked}
      defaultLang={DEFAULT_LANG}
      onToggle={(code) => exportLangs.toggle(code)}
    />
  );
}
