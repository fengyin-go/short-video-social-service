package model

type Thumbnail struct {
	VideoID string
	URLs    []string
	Ready   bool
}

func (t *Thumbnail) Complete() bool { return t != nil && t.Ready }
func (t *Thumbnail) Primary() (string, bool) {
	if t == nil || !t.Ready {
		return "", false
	}
	return t.URLs[0], true
}
