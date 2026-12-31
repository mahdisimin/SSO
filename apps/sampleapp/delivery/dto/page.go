package dto

// HomePage is the data of web/template/home.html.
type HomePage struct {
	AppName string
	Issuer  string
	Sub     string
	Items   []string
	Error   string
}

// ItemRequest is the form of POST /items.
type ItemRequest struct {
	Text string `form:"text"`
}
