// Comando one-off: inspeciona, extrai DDS e reempacota um container Phyre
// GCM (PS3) usando o codec interno.
//
// É a validação prática do codec GCM (read + ExtractToDDS + PackDDS) e a
// ferramenta para editar uma textura do PS3 no fluxo do app: extrai DDS,
// edita em qualquer ferramenta DDS, e reempacota sobre o container original
// (mesmo formato/dimensões/mips).
//
// Uso:
//
//	go run ./scripts/gcmtool info    -in <arquivo.dds.phyre>
//	go run ./scripts/gcmtool extract -in <arquivo.dds.phyre> [-out <saida.dds>]
//	go run ./scripts/gcmtool repack  -in <arquivo.dds.phyre> -dds <editado.dds> [-out <saida.dds.phyre>]
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"ffresources/internal/families/ffx/codecs/gcm"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "info":
		info(os.Args[2:])
	case "extract":
		extract(os.Args[2:])
	case "repack":
		repack(os.Args[2:])
	default:
		usage()
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `uso:
  gcmtool info    -in <arquivo.dds.phyre>
  gcmtool extract -in <arquivo.dds.phyre> [-out <saida.dds>]
  gcmtool repack  -in <arquivo.dds.phyre> -dds <editado.dds> [-out <saida.dds.phyre>]
`)
	os.Exit(2)
}

func info(args []string) {
	fs := flag.NewFlagSet("info", flag.ExitOnError)
	in := fs.String("in", "", "container .dds.phyre")
	fs.Parse(args)
	if *in == "" {
		usage()
	}
	t, err := gcm.ParseFile(*in)
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("%s\n  formato=%s (0x%02X) %dx%d mips=%d linear=%v\n  dataOffset=%d payload=%d bytes\n  asset=%q\n",
		*in, t.Format, t.FormatByte, t.Width, t.Height, t.MipLevels, t.Linear,
		t.DataOffset, len(t.Payload), t.AssetPath)
}

func extract(args []string) {
	fs := flag.NewFlagSet("extract", flag.ExitOnError)
	in := fs.String("in", "", "container .dds.phyre")
	out := fs.String("out", "", "DDS de saída (padrão: <in sem .phyre>)")
	fs.Parse(args)
	if *in == "" {
		usage()
	}
	if *out == "" {
		*out = strings.TrimSuffix(*in, ".phyre")
	}
	t, err := gcm.ParseFile(*in)
	if err != nil {
		fail("%v", err)
	}
	dds, err := t.ExtractToDDS()
	if err != nil {
		fail("%v", err)
	}
	if err := os.WriteFile(*out, dds, 0o644); err != nil {
		fail("%v", err)
	}
	fmt.Printf("%s -> %s (%s %dx%d mips=%d, %d bytes)\n",
		*in, *out, t.Format, t.Width, t.Height, t.MipLevels, len(dds))
}

func repack(args []string) {
	fs := flag.NewFlagSet("repack", flag.ExitOnError)
	in := fs.String("in", "", "container .dds.phyre original")
	dds := fs.String("dds", "", "DDS editado")
	out := fs.String("out", "", "container de saída (padrão: <in>.new.dds.phyre)")
	fs.Parse(args)
	if *in == "" || *dds == "" {
		usage()
	}
	if *out == "" {
		*out = *in + ".new.dds.phyre"
	}
	original, err := os.ReadFile(*in)
	if err != nil {
		fail("%v", err)
	}
	edited, err := os.ReadFile(*dds)
	if err != nil {
		fail("%v", err)
	}
	packed, err := gcm.PackDDS(original, edited)
	if err != nil {
		fail("%v", err)
	}
	if err := os.WriteFile(*out, packed, 0o644); err != nil {
		fail("%v", err)
	}
	fmt.Printf("%s + %s -> %s (%d bytes, mesmo tamanho do original=%v)\n",
		*in, *dds, *out, len(packed), len(packed) == len(original))
}

func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", a...)
	os.Exit(1)
}
