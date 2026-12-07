package core

import fl "ffresources/internal/families/white/codecs/filelist"

// FilelistIndex é um índice (filelist) conhecido: em disco ou EMBUTIDO dentro
// de um white bin.
//
// A cadeia real do FF13 é:
//
//	white_imgu  <-- filelistu (índice em disco, no sys/)
//	white_z000u_img <-- filelist_z000u (índice EMBUTIDO no white_imgu)
//	white_z104u_img <-- filelist_z104u (índice embutido no white_z000u_img?)
//
// Ou seja: o índice de um white bin vive DENTRO de outro white bin. Para ler
// um índice embutido é preciso extrair o arquivo do container (whitebin) e
// parsear o resultado como filelist.
type FilelistIndex struct {
	// Path: caminho absoluto do índice em disco (nível 0) ou
	// "pai#caminho/virtual" para os embutidos.
	Path string
	// Parent: índice que contém este (vazio nos de disco).
	Parent string
	// Virtual: caminho virtual do índice dentro do container do pai.
	Virtual string
	// Container: white bin que este índice DESCREVE (onde moram os dados
	// das entradas dele).
	Container string
	// IndexBin: white bin onde o ARQUIVO deste índice mora. Vazio nos
	// índices de disco; nos embutidos é o Container do índice pai (o
	// filelist de zona mora dentro do bin global).
	IndexBin string
	// ParentIndex: o índice que contém o ARQUIVO deste índice. Nil nos de
	// disco. É a cadeia usada para regravar um índice embutido.
	ParentIndex *FilelistIndex
	// Level: 0 = índice em disco, 1+ = índice embutido.
	Level int
	// Coll: a coleção já parseada.
	Coll *fl.Collection
}
