package model

type CheckLink struct {
	Links    map[string]string `json:"links"`
	LinksNum uint              `json:"links_num"`
}
