'use client';

import { useLightning } from './use-lightning';

/**
 * Texto ou imagem com raios animados recortados NO CONTEÚDO (clip por máscara).
 *
 * DOIS MODOS:
 * - TEXTO: recebe apenas TEXTO PURO — não aceita componentes React/elementos.
 *   O recorte é uma máscara desenhada no canvas com o mesmo `font` do texto,
 *   não com o DOM: ícones, markup, quebras de linha ou fontes misturadas não
 *   têm como ser mascarados. Para animar um componente, renderize-o fora e use
 *   `LightningText` só no trecho de texto.
 * - IMAGEM: com `src`, o recorte é a imagem renderizada no canvas
 *   (`drawImage`) — os raios ficam recortados nos glifos do logo. `alt`
 *   descreve a imagem; `className` controla o tamanho (`h-* w-auto`).
 *
 * Cores aceitam qualquer formato CSS (`#4ade80`, `rgb(74 222 128)`,
 * `green`, `hsl(...)`). Padrão: núcleo azul escuro com brilho azul claro
 * (`#2563eb` + `#93c5fd`).
 *
 * ```tsx
 * <LightningText className="text-xl text-gradient" color="#4ade80">
 *   FINAL FANTASY XIII
 * </LightningText>
 * <LightningText src="/part3-logo.avif" alt="LR:FF13" className="h-7 w-auto" />
 * ```
 */
export type LightningTextProps = {
  /** Cor do núcleo do raio (azul escuro). Padrão: `#2563eb`. */
  color?: string;
  /** Cor do brilho (glow azul claro). Padrão: `#93c5fd`. */
  glowColor?: string;
  /** Liga/desliga a animação sem desmontar. Padrão: `true`. */
  active?: boolean;
  /** Intervalo mínimo entre descargas, em ms. Padrão: `700`. */
  minInterval?: number;
  /** Intervalo máximo entre descargas, em ms. Padrão: `2400`. */
  maxInterval?: number;
  /** Classes do texto (fonte, tamanho, degradê) ou do logo (`h-* w-auto`). */
  className?: string;
} & (
  | {
      /** Texto puro, em uma linha — é o que recebe o recorte dos raios. */ children: string;
      src?: undefined;
      alt?: undefined;
    }
  | {
      /** Fonte da imagem que recebe o recorte dos raios (em vez do texto). */ children?: undefined;
      src: string;
      /** Texto alternativo do `<img>` (modo imagem). */
      alt?: string;
    }
);

export function LightningText({
  children,
  src,
  alt,
  color = '#2563eb',
  glowColor = '#93c5fd',
  active = true,
  minInterval = 700,
  maxInterval = 2400,
  className,
}: LightningTextProps) {
  const { textRef, imgRef, canvasRef } = useLightning({
    children,
    src,
    color,
    glowColor,
    active,
    minInterval,
    maxInterval,
  });

  return (
    <span className="relative inline-block">
      {src === undefined ? (
        <span ref={textRef} className={className}>
          {children}
        </span>
      ) : (
        // biome-ignore lint/performance/noImgElement: app Vite/Wails sem next/image — o logo sai de public/ já otimizado no build.
        <img ref={imgRef} src={src} alt={alt ?? ''} draggable={false} className={className} />
      )}
      <canvas ref={canvasRef} aria-hidden className="pointer-events-none absolute left-0 top-0" />
    </span>
  );
}
