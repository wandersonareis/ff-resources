// Package steam resolve o diretório de instalação de um app da Steam.
//
// O pacote só conhece ID de app e caminho: não sabe nada sobre jogos,
// executáveis ou conteúdo. A validação da instalação fica fora, na camada
// de cada app.
package steam

import (
	"fmt"
	"strings"
)

// KeyValues é um nó da árvore KeyValues (VDF/ACF).
type KeyValues struct {
	Name     string
	Value    string
	Children []*KeyValues
}

// ParseKeyValues lê um documento KeyValues de texto (VDF/ACF).
func ParseKeyValues(text string) (*KeyValues, error) {
	p := &vdfParser{text: text}
	root := &KeyValues{}
	if err := p.parseBlock(root, true); err != nil {
		return nil, err
	}
	return root, nil
}

// Child devolve o primeiro filho com o nome (case-insensitive).
func (kv *KeyValues) Child(name string) *KeyValues {
	if kv == nil {
		return nil
	}
	for _, child := range kv.Children {
		if strings.EqualFold(child.Name, name) {
			return child
		}
	}
	return nil
}

// ValueOf devolve o valor de um filho direto ("" quando ausente).
func (kv *KeyValues) ValueOf(name string) string {
	child := kv.Child(name)
	if child == nil {
		return ""
	}
	return child.Value
}

// Walk percorre a árvore em profundidade.
func (kv *KeyValues) Walk(fn func(*KeyValues)) {
	if kv == nil {
		return
	}
	fn(kv)
	for _, child := range kv.Children {
		child.Walk(fn)
	}
}

type vdfParser struct {
	text string
	pos  int
}

func (p *vdfParser) parseBlock(node *KeyValues, top bool) error {
	for {
		p.skipSpace()
		if p.pos >= len(p.text) {
			if top {
				return nil
			}
			return fmt.Errorf("vdf: bloco não fechado")
		}
		if p.text[p.pos] == '}' {
			if top {
				return fmt.Errorf("vdf: '}' inesperado")
			}
			p.pos++
			return nil
		}
		key, err := p.readToken()
		if err != nil {
			return err
		}
		if key == "" {
			return fmt.Errorf("vdf: chave vazia")
		}

		p.skipSpace()
		if p.pos < len(p.text) && p.text[p.pos] == '{' {
			p.pos++
			child := &KeyValues{Name: key}
			if err := p.parseBlock(child, false); err != nil {
				return err
			}
			node.Children = append(node.Children, child)
			continue
		}

		value, err := p.readToken()
		if err != nil {
			return err
		}
		node.Children = append(node.Children, &KeyValues{Name: key, Value: value})
	}
}

func (p *vdfParser) skipSpace() {
	for p.pos < len(p.text) {
		switch p.text[p.pos] {
		case ' ', '\t', '\r', '\n':
			p.pos++
			continue
		}
		if p.text[p.pos] == '/' && p.pos+1 < len(p.text) && p.text[p.pos+1] == '/' {
			for p.pos < len(p.text) && p.text[p.pos] != '\n' {
				p.pos++
			}
			continue
		}
		return
	}
}

func (p *vdfParser) readToken() (string, error) {
	p.skipSpace()
	if p.pos >= len(p.text) {
		return "", nil
	}
	if p.text[p.pos] == '"' {
		return p.readQuoted()
	}

	start := p.pos
	for p.pos < len(p.text) {
		c := p.text[p.pos]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '{' || c == '}' || c == '"' {
			break
		}
		p.pos++
	}
	if start == p.pos {
		return "", fmt.Errorf("vdf: token inválido na posição %d", p.pos)
	}
	return p.text[start:p.pos], nil
}

func (p *vdfParser) readQuoted() (string, error) {
	p.pos++ // aspa de abertura
	var b strings.Builder
	for p.pos < len(p.text) {
		c := p.text[p.pos]
		p.pos++
		if c == '"' {
			return b.String(), nil
		}
		if c != '\\' {
			b.WriteByte(c)
			continue
		}
		if p.pos >= len(p.text) {
			return "", fmt.Errorf("vdf: escape incompleto")
		}
		escaped := p.text[p.pos]
		p.pos++
		switch escaped {
		case 'n':
			b.WriteByte('\n')
		case 't':
			b.WriteByte('\t')
		case '\\':
			b.WriteByte('\\')
		case '"':
			b.WriteByte('"')
		default:
			b.WriteByte(escaped)
		}
	}
	return "", fmt.Errorf("vdf: aspas não fechadas")
}
