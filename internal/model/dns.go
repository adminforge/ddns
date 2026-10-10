package model

type Request struct {
	QType      string
	QName      string
	Remote     string
	Local      string
	RealRemote string
	ZoneId     string
}

type Response struct {
	QType   string `json:"qtype"`
	QName   string `json:"qname"`
	Content string `json:"content"`
	TTL     int    `json:"ttl"`
}
