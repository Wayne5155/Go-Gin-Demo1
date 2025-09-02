package models

type Article struct {
	Title   string `json:"title" xml:"title"`
	Desc    string `json:"desc" xml:"desc"`
	Content string `json:"content" xml:"content"`
}
