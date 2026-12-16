// Adaptador FF13 do serviço de JANELAS: delega para o WindowService gerado.
//
// O catálogo de janelas filhas (config, logs) vive no Go (appwindows): título,
// geometria e URL ("/w/#<nome>") num lugar só. O frontend só pede pelo nome —
// a janela de config do desktop NASCE aqui, não no modal Radix (esse é o host
// do browser/server mode).
import {
  CloseWindow as closeWindow,
  OpenWindow as openWindow,
  RevealPath as revealPath,
} from '@/bindings/ffresources/apps/ff13/backend/service/windowservice';

/** Abre (ou foca) uma janela filha pelo nome lógico ("config" | "logs"). */
export function OpenWindow(name: string): Promise<void> {
  return openWindow(name) as Promise<void>;
}

/** Fecha a janela filha pelo nome lógico ("config" | "logs"). */
export function CloseWindow(name: string): Promise<void> {
  return closeWindow(name) as Promise<void>;
}

/** Abre um caminho no gerenciador de arquivos do sistema (Explorer/Finder). */
export function RevealPath(path: string): Promise<void> {
  return revealPath(path) as Promise<void>;
}
