package model

import "strings"

type TitlePolicy interface{ Check(string) error }
type KeywordPolicy struct{ Words map[string]bool }

func (p *KeywordPolicy) Check(title string) error {
	if p == nil {
		return nil
	}
	for word := range p.Words {
		if strings.Contains(title, word) {
			return NewValidationError("title", "标题含禁用词")
		}
	}
	return nil
}
