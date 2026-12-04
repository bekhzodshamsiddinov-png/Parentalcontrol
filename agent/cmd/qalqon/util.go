package main

import (
	"encoding/json"
)

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func apiErr(b []byte) string {
	var j struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(b, &j) == nil && j.Error != "" {
		return j.Error
	}
	return "xato"
}
