/**
 * Extrai o código de idioma do caminho do arquivo dentro do container
 * (padrão `new_<code>pc`: "new_jppc" → "jp", "new_sppc" → "sp").
 * Null quando o caminho não tem raiz de localização.
 */
export function locFromVbfPath(path: string): string | null {
  const m = /\/new_([a-z]{2})pc\//.exec(path.replace(/\\/g, '/'));
  return m ? m[1] : null;
}
