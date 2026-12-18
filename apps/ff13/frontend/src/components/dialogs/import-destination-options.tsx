'use client';

import type * as dto from '@ff-resources/ui/dto';
import { OptionHelp } from '@/components/dialogs/option-help';
import { Checkbox } from '@/components/ui/checkbox';
import { Label } from '@/components/ui/label';

/**
 * Destinos do import.
 *
 * "Converter" converte texto/imagem para o binário do jogo e grava em mods/.
 * "Inserir" grava esse binário no filelist (white bin) — a instalação do jogo
 * é alterada; /data não é tocado.
 *
 * Sozinho, Inserir converte em memória e insere (nada vai para mods/).
 * Sozinho, Converter só grava em mods/. Os dois juntos fazem as duas coisas.
 *
 * `convertDisabled` (import de binário pronto): não há conversão — o arquivo
 * já é o binário do jogo — então o checkbox Converter fica desabilitado e o
 * destino é só Inserir. Quem usa força `write_mods: false` nas opções.
 *
 * Layout: os checkboxes ficam na HORIZONTAL e a descrição de cada um é um
 * tooltip (`title`) — a legenda longa fica no popover do ícone de ajuda.
 */
export function ImportDestinationOptions({
  options,
  onChange,
  disabled,
  /** Binário pronto não tem conversão: desabilita o checkbox Converter. */
  convertDisabled = false,
  compact = false,
  idPrefix = 'import-dest',
}: {
  options: dto.ImportDestination;
  onChange: (next: dto.ImportDestination) => void;
  disabled?: boolean;
  convertDisabled?: boolean;
  /** Versão curta para o dropdown do menu. */
  compact?: boolean;
  /** Prefixo dos ids dos checkboxes (menu e modal podem coexistir). */
  idPrefix?: string;
}) {
  const none = !options.write_mods && !options.insert_filelist;
  const modsId = `${idPrefix}-mods`;
  const filelistId = `${idPrefix}-filelist`;
  const helpContent = (
    <>
      <p className="font-medium">Destino do import</p>
      <p className="mt-1 text-muted-foreground">
        <b>Converter</b>: converte o texto/imagem importado para o binário do jogo e grava em{' '}
        <code>mods/</code>. No import em lote, a origem é <code>translated/</code>;{' '}
        <code>/data</code> não muda.
      </p>
      <p className="mt-1 text-muted-foreground">
        <b>Inserir</b>: grava o binário no filelist (append no white bin + reaponta os ponteiros).
        Sozinho, converte em memória e insere — nada é gravado em <code>mods/</code>. A instalação
        do jogo é alterada; use &quot;Reverter inserções&quot; para desfazer.
      </p>
      <p className="mt-1 text-muted-foreground">
        Os dois são independentes: Converter + Inserir grava em <code>mods/</code> e insere no
        filelist. Sem nenhum marcado não há destino.
      </p>
      {convertDisabled ? (
        <p className="mt-1 text-muted-foreground">
          No import de <b>binário pronto</b> não há conversão (o arquivo já é o binário do jogo): só{' '}
          <b>Inserir</b> está disponível.
        </p>
      ) : null}
    </>
  );

  return (
    <div className={compact ? 'space-y-1.5 px-2 py-1' : 'space-y-2 rounded-md border p-2'}>
      {!compact ? (
        <div className="flex items-center gap-1">
          <p className="text-xs font-medium text-muted-foreground">Destino do import</p>
          <OptionHelp label="O que fazem Converter e Inserir?">{helpContent}</OptionHelp>
        </div>
      ) : null}

      <div className="flex flex-wrap items-center gap-x-4 gap-y-1">
        <div
          className="flex items-center gap-1.5"
          title={
            convertDisabled
              ? 'binário pronto não tem conversão — só Inserir'
              : 'converte e grava os binários em mods/'
          }
        >
          <Checkbox
            id={modsId}
            checked={convertDisabled ? false : options.write_mods}
            disabled={disabled || convertDisabled}
            onCheckedChange={(checked) => onChange({ ...options, write_mods: checked === true })}
            aria-label="Converter: gravar os binários em mods"
          />
          <Label htmlFor={modsId} className="cursor-pointer text-sm font-medium">
            Converter
          </Label>
        </div>

        <div
          className="flex items-center gap-1.5"
          title="insere no filelist (white bin); sozinho, converte em memória e não grava em mods/"
        >
          <Checkbox
            id={filelistId}
            checked={options.insert_filelist}
            disabled={disabled}
            onCheckedChange={(checked) =>
              onChange({ ...options, insert_filelist: checked === true })
            }
            aria-label="Inserir: gravar os binários no filelist"
          />
          <Label htmlFor={filelistId} className="cursor-pointer text-sm font-medium">
            Inserir
          </Label>
        </div>

        {compact ? (
          <OptionHelp label="O que fazem Converter e Inserir?">{helpContent}</OptionHelp>
        ) : null}
      </div>

      {none ? (
        <p className="text-xs text-destructive">
          {convertDisabled ? 'Marque Inserir.' : 'Marque Converter ou Inserir.'}
        </p>
      ) : null}
    </div>
  );
}
