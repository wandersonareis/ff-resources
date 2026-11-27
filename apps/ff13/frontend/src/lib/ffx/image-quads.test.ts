import { describe, expect, it } from 'vitest';
import { clampRect, conflicts, normalizeRect, rescalePos } from './image-quads';

describe('geometria dos quads', () => {
	it('normaliza cantos cruzados ao arrastar', () => {
		expect(normalizeRect({ u0: 0.8, v0: 0.6, u1: 0.2, v1: 0.1 })).toEqual({
			u0: 0.2,
			v0: 0.1,
			u1: 0.8,
			v1: 0.6,
		});
	});

	it('trava o retângulo nas bordas da textura', () => {
		const r = clampRect({ u0: -0.2, v0: 0.1, u1: 1.3, v1: 0.9 });
		expect(r.u0).toBe(0);
		expect(r.u1).toBe(1);
		expect(r.v1).toBe(0.9);
	});

	it('detecta colisão com outro retângulo ao aumentar a largura', () => {
		const quads = [
			{ u0: 0.002, v0: 0.188, u1: 0.771, v1: 0.43 },
			{ u0: 0.002, v0: 0.434, u1: 0.771, v1: 0.676 },
		];
		expect(conflicts(quads, 0, quads[0])).toEqual([]);
		// estender a primeira linha até a segunda colide
		expect(
			conflicts(quads, 0, { ...quads[0], v1: quads[1].v1 }),
		).toEqual([1]);
	});

	it('ao crescer a largura, a caixa pos cresce proporcionalmente', () => {
		const before = { u0: 0, v0: 0.4, u1: 0.5, v1: 0.7 };
		const after = { u0: 0, v0: 0.4, u1: 0.75, v1: 0.7 };
		const box = { x0: 0, y0: -0.31, x1: 3.94, y1: 0.31 };
		const out = rescalePos(before, after, box);
		// o centro é preservado: 1.97 ± 1.97*1.5
		expect(out.x0).toBeCloseTo(-0.985, 2);
		expect(out.x1).toBeCloseTo(4.925, 2);
		expect(out.y0).toBeCloseTo(box.y0);
		expect(out.y1).toBeCloseTo(box.y1);
	});
});
