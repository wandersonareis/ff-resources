package common

// GameInstallContainer descreve um container de conteúdo encontrado na
// instalação do FFX. A validação de formato é feita fora do detector.
type GameInstallContainer struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Version string `json:"version"`
	Entries uint64 `json:"entries"`
	Size    int64  `json:"size"`
	OK      bool   `json:"ok"`
	Error   string `json:"error,omitempty"`
}

// GameInstallValidation é o retrato da instalação configurada.
// Configured=false quando a config não tem caminho (vazio é válido).
type GameInstallValidation struct {
	Exe        string                 `json:"exe"`
	Root       string                 `json:"root"`
	Configured bool                   `json:"configured"`
	OK         bool                   `json:"ok"`
	Platform   string                 `json:"platform"`
	Containers []GameInstallContainer `json:"containers"`
	Warnings   []string               `json:"warnings"`
	Errors     []string               `json:"errors"`
}

// DetectedGameInstall é um candidato encontrado pelo detector da Steam e
// validado pela camada do app.
type DetectedGameInstall struct {
	Root       string                `json:"root"`
	Exe        string                `json:"exe"`
	Validation GameInstallValidation `json:"validation"`
}
