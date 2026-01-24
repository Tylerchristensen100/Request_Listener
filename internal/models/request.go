package models

type Request struct {
	Origin      string
	Path        string
	Method      string
	Body        []byte
	Headers     map[string][]string
	QueryParams map[string][]string
	IPAddress   string
	Timestamp   int64
}

func (r *Request) Valid() bool {
	if r.Origin == "" || r.Path == "" || r.Method == "" || r.Timestamp == 0 {
		return false
	}
	return true
}
