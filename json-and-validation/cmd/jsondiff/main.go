// jsondiff は、encoding/json（v1）と encoding/json/v2 の違いを表示します。
package main

import (
	jsonv1 "encoding/json"
	"encoding/json/v2"
	"fmt"
)

type input struct {
	Title string `json:"title"`
}

type output struct {
	Tags  []string          `json:"tags"`
	Attrs map[string]string `json:"attrs"`
}

type omit struct {
	Name  string   `json:"name,omitempty"`
	Tags  []string `json:"tags,omitempty"`
	Count int      `json:"count,omitempty"`
	Done  bool     `json:"done,omitempty"`
}

type zero struct {
	Tags  []string `json:"tags,omitzero"`
	Count int      `json:"count,omitzero"`
	Done  bool     `json:"done,omitzero"`
}

func main() {
	fmt.Println("== 読み込み ==")
	for _, s := range []string{
		`{"Title":"a"}`,
		`{"title":"a","title":"b"}`,
		`{"title":"a","admin":true}`,
		`{"title":"a"} {}`,
		`{"title":null}`,
		`null`,
	} {
		var a, b input
		errV1 := jsonv1.Unmarshal([]byte(s), &a)
		errV2 := json.Unmarshal([]byte(s), &b)
		fmt.Println(s)
		fmt.Printf("  v1: %q %v\n", a.Title, errV1)
		fmt.Printf("  v2: %q %v\n", b.Title, errV2)
	}

	var c input
	err := json.Unmarshal([]byte(`{"title":"a","admin":true}`), &c, json.RejectUnknownMembers(true))
	fmt.Println("v2 + RejectUnknownMembers:", err)

	fmt.Println("== 書き出し ==")
	compare("nil のスライスと map", output{})
	compare("omitempty", omit{Tags: []string{}})
	compare("omitzero", zero{Tags: []string{}})
}

func compare(name string, v any) {
	v1, errV1 := jsonv1.Marshal(v)
	v2, errV2 := json.Marshal(v)
	fmt.Println(name)
	fmt.Println("  v1:", string(v1), errV1)
	fmt.Println("  v2:", string(v2), errV2)
}
