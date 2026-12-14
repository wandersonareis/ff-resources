package service

import (
	"ffresources/internal/families/white/profile/config"
)

// PopulateInitialSelection é a sugestão inicial da tela /w/#populate: a
// plataforma e a part ATIVAS do app — só o ponto de partida; a tela deixa
// trocar os dois sem tocar na ativa.
type PopulateInitialSelection struct {
	Platform string `json:"platform"`
	Part     string `json:"part"`
}

// PopulateInitialSelection devolve a plataforma/part ativas para a tela de
// popular dados abrir nelas (a troca é livre dentro da tela).
func (FF13Service) PopulateInitialSelection() PopulateInitialSelection {
	return PopulateInitialSelection{
		Platform: config.Platform().String(),
		Part:     config.ActivePart(),
	}
}
