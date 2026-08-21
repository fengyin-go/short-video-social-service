package model

type RequestMeta struct{ UserID, Tenant string }

func (m RequestMeta) Clone() RequestMeta { return m }
func (m *RequestMeta) Reset()            {}
