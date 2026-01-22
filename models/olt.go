package models

type OLT struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	IP   string `json:"ip"`
	User string `json:"-"`
	Pass string `json:"-"`
}
