package core

import "ffresources/internal/families/white/languages"

// UnitLangs e o catalogo de idiomas da trilogia, vindo da lista exclusiva do
// FF13 (internal/families/white/languages). O sufixo "_XX" do nome do arquivo
// so conta quando e um destes codigos; codigo fora do catalogo (ex.: um sufixo
// desconhecido) e tratado como arquivo SEM idioma, com a base incluindo o
// sufixo.
var UnitLangs = languages.FF13Codes()
