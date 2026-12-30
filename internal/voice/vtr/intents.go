package vtr

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type JsonIntent struct {
	Name              string   `json:"name"`
	Keyphrases        []string `json:"keyphrases"`
	RequireExactMatch bool     `json:"requiresexact"`
}

var CustomIntentData = "/data/data/rebuild/cloudswitch/cloudswitch_en_intent_data.json"
var IntentData = "/anki/data/cloudswitch/en-US/en-US.json"

var IntentList []JsonIntent

func loadIntents() {
	os.MkdirAll("/data/data/rebuild/cloudswitch/", 777)
	_, err := os.Stat(CustomIntentData)
	useCustomIntentList := err == nil

	var IntentPath = IntentData

	if useCustomIntentList {
		IntentPath = CustomIntentData
	}

	file, err := os.ReadFile(IntentPath)
	if err != nil {
		log.Fatal(err)
	}
	err = json.Unmarshal(file, &IntentList)
	if err != nil {
		fmt.Println(err)
	}
}
