package psarc

// INSPEÇÃO DO LAYOUT — relatório read-only usado pelo `psarc verify` e pelo
// preview do repack. Não lê o payload: valida a coerência do TOC, o
// posicionamento das entradas (regra do layout) e o preenchimento.

import (
	"fmt"
	"os"
)

// LayoutReport resume a coerência de um PSARC.
type LayoutReport struct {
	Layout       Layout
	Entries      int
	MultiBlock   int
	Padded       int
	PaddingBytes int64
	Trailing     int64
	Issues       []string
}

// OK indica que não há divergências.
func (r LayoutReport) OK() bool { return len(r.Issues) == 0 }

// InspectLayout confere TOC + zsizes + posicionamento de um archive.
func InspectLayout(a *Archive) LayoutReport {
	rep := LayoutReport{Layout: DetectLayout(a), Entries: len(a.Entries)}
	align := uint64(rep.Layout.AlignMultiBlock)
	entries := layoutEntries(a)

	zstart := uint64(HeaderSize) + uint64(len(a.Entries))*EntrySize
	dataStart := uint64(a.Header.StartOfDatas)
	if want := zstart + uint64(len(a.zsizes))*2; want != dataStart {
		rep.Issues = append(rep.Issues,
			fmt.Sprintf("startOfDatas=%d, mas a tabela de zsizes termina em %d", dataStart, want))
	}

	cursor := dataStart
	for i, e := range entries {
		if e.offset != cursor {
			rep.Issues = append(rep.Issues,
				fmt.Sprintf("entrada %d (%s): offset %d, esperado %d", i, a.Entries[i].Name, e.offset, cursor))
		}
		// A entrada 0 começa logo após a tabela de zsizes: pode ser
		// multi-bloco e não é alinhada.
		if e.blocks > 1 {
			rep.MultiBlock++
			if i > 0 && align > 0 && e.offset%align != 0 {
				rep.Issues = append(rep.Issues,
					fmt.Sprintf("entrada %d (%s): multi-bloco fora do alinhamento %d (offset %d)",
						i, a.Entries[i].Name, align, e.offset))
			}
		}
		cursor = e.offset + e.zlen
		if i+1 < len(entries) && align > 0 && entries[i+1].blocks > 1 {
			next := alignUp(cursor, align)
			if pad := next - cursor; pad > 0 {
				rep.Padded++
				rep.PaddingBytes += int64(pad)
				if err := checkZeros(a, cursor, pad); err != nil {
					rep.Issues = append(rep.Issues,
						fmt.Sprintf("entrada %d (%s): padding: %v", i, a.Entries[i].Name, err))
				}
			}
			cursor = next
		}
	}

	rep.Trailing = 0
	if st, err := os.Stat(a.Path()); err == nil {
		rep.Trailing = st.Size() - int64(cursor)
		if rep.Trailing != 0 {
			rep.Issues = append(rep.Issues,
				fmt.Sprintf("%d byte(s) após a última entrada", rep.Trailing))
		}
	}
	return rep
}

// checkZeros confere que a região de padding é zero.
func checkZeros(a *Archive, off, n uint64) error {
	const chunk = 1 << 20
	buf := make([]byte, chunk)
	for n > 0 {
		size := uint64(chunk)
		if n < size {
			size = n
		}
		if _, err := a.f.ReadAt(buf[:size], int64(off)); err != nil {
			return err
		}
		for _, b := range buf[:size] {
			if b != 0 {
				return fmt.Errorf("byte não zero em %d", off)
			}
		}
		off += size
		n -= size
	}
	return nil
}
