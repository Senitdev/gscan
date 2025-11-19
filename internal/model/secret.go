package model

type Secret struct {
	File    string   `json:"file"`
	Line    int      `json:"line"`
	Types   []string `json:"types"`
	Content string   `json:"content"`
}
