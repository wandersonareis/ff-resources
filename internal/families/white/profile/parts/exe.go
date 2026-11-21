package parts

// Executáveis que identificam a instalação de cada part. O seletor nativo é
// filtrado pelo NOME exato (o usuário não deve escolher qualquer .exe): no
// part1/part2 o executável é o launcher do jogo; no part3 é o LRFF13.exe.
var exeNames = map[string]string{
	"part1": "FFXiiiLauncher.exe",
	"part2": "FFXiii2Launcher.exe",
	"part3": "LRFF13.exe",
}

// ExeNameOf devolve o executável esperado da part. Ids desconhecidos caem no
// part1, como no resto do pacote.
func ExeNameOf(id string) string {
	return exeNames[NormalizedPart(id)]
}
