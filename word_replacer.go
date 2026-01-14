package main

import (
	"strings"
)

func stringCleaner(s string) string {
	newString := wordReplacer(s, "kerfuffle")
	newString = wordReplacer(newString, "sharbert")
	newString = wordReplacer(newString, "fornax")

	return newString
}

func wordReplacer(s string, word string) string {
	wordList := strings.Split(s, " ")
	newWordList := []string{}
	for i := range wordList {
		if strings.ToLower(wordList[i]) == strings.ToLower(word) {
			newWordList = append(newWordList, "****")
			continue
		}
		newWordList = append(newWordList, wordList[i])

	}
	newString := strings.Join(newWordList, " ")
	return newString
}
