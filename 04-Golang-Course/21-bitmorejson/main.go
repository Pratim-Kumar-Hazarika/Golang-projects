package main

import (
	"encoding/json"
	"fmt"
)

type course struct {
	Name     string `json:"name"`
	Platform string
	Tags     []string `json:"tags,omitempty"`
	Password string   `json:"-"`
}

func main() {
	// courses := []course{
	// 	{"Js", "Ai", []string{"1", "2"}, "1092-01-x"},
	// 	{"Ts", "Wi", []string{}, "1092-01-x"},
	// }

	// x, err := json.MarshalIndent(courses, "", "\t")
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Printf("%s\n", x)
	DecodeJson()

}

func DecodeJson() {
	jsonDataFromWeb := []byte(`{
                "name": "Js",
                "Platform": "Ai",
                "tags": [
                        "1",
                        "2"
                ]
        }`)
	var someCourse course
	checkValidJson := json.Valid(jsonDataFromWeb)

	if checkValidJson {
		fmt.Println("Json is valid")
		json.Unmarshal(jsonDataFromWeb, &someCourse)
		fmt.Printf("%#v\n", someCourse)
	} else {
		fmt.Println("Json is not valid")
	}

	//from online

	var myonlinedata map[string]interface{}
	json.Unmarshal(jsonDataFromWeb, &myonlinedata)
	fmt.Printf("%#v\n", myonlinedata)
}
