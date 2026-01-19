package helper

import (
	"encoding/json"
	"fmt"
	"strings"
)

func TrimSpaceStruct(v interface{}) {
	bytes, err := json.Marshal(v)
	if err != nil {
		fmt.Println("[trimStruct] Marshal Error :", err)
	}
	var mapSI map[string]interface{}
	if err := json.Unmarshal(bytes, &mapSI); err != nil {
		fmt.Println("[trimStruct] Unmarshal to byte Error :", err)
	}
	mapSI = trimSpaceMapStringInterface(mapSI).(map[string]interface{})
	bytes2, err := json.Marshal(mapSI)
	if err != nil {
		fmt.Println("[trimStruct] Marshal Error :", err)
	}
	if err := json.Unmarshal(bytes2, v); err != nil {
		fmt.Println("[trimStruct] Unmarshal to b Error :", err)
	}
}

func TrimRequestBody(reqBody ...interface{}) {
	var p map[string]interface{}

	for k, v := range p {
		switch c := v.(type) {
		case string:
			fmt.Printf("Item %q is a string, containing %q\n", k, c)
		case float64:
			fmt.Printf("Looks like item %q is a number, specifically %f\n", k, c)
		default:
			fmt.Printf("Not sure what type item %q is, but I think it might be %T\n", k, c)
		}
	}
}

func trimSpaceMapStringInterface(data interface{}) interface{} {
	if values, valid := data.([]interface{}); valid {
		for i := range values {
			data.([]interface{})[i] = trimSpaceMapStringInterface(values[i])
		}
	} else if values, valid := data.(map[string]interface{}); valid {
		for k, v := range values {
			data.(map[string]interface{})[k] = trimSpaceMapStringInterface(v)
		}
	} else if value, valid := data.(string); valid {
		data = strings.TrimSpace(value)
	}
	return data
}
