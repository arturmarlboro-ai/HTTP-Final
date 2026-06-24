package service

import (
	"fmt"
	"strings"
	"unicode"
)

var Ru2morse = map[rune]string{
	'А': ".-", 'Б': "-...", 'В': ".--", 'Г': "--.",
	'Д': "-..", 'Е': ".", 'Ё': ".-.-.-", 'Ж': "...-", 'З': "--..",
	'И': "..", 'Й': ".---", 'К': "-.-", 'Л': ".-..",
	'М': "--", 'Н': "-.", 'О': "---", 'П': ".--.",
	'Р': ".-.", 'С': "...", 'Т': "-", 'У': "..-",
	'Ф': "..-.", 'Х': "....", 'Ц': "-.-.", 'Ч': "---.",
	'Ш': "----", 'Щ': "--.-", 'Ъ': ".--.-", 'Ы': "-.--",
	'Ь': "-..-", 'Э': "..-..", 'Ю': "..--", 'Я': ".-.-",
	' ': "/",
}
var Morse2ru = map[string]rune{
	".-": 'А', "-...": 'Б', ".--": 'В', "--.": 'Г',
	"-..": 'Д', ".": 'Е', ".-.-.-": 'Ё', "...-": 'Ж', "--..": 'З',
	"..": 'И', ".---": 'Й', "-.-": 'К', ".-..": 'Л',
	"--": 'М', "-.": 'Н', "---": 'О', ".--.": 'П',
	".-.": 'Р', "...": 'С', "-": 'Т', "..-": 'У',
	"..-.": 'Ф', "....": 'Х', "-.-.": 'Ц', "---.": 'Ч',
	"----": 'Ш', "--.-": 'Щ', ".--.-": 'Ъ', "-.--": 'Ы',
	"-..-": 'Ь', "..-..": 'Э', "..--": 'Ю', ".-.-": 'Я',
}

func Converter(s string) (string, error) {
	//string is a text
	chars := "йцукенгшщзхъфывапролджэёячсмитьбю"
	if strings.ContainsAny(s, chars) {
		//fmt.Println("String is a text")
		var result []string

		for _, ch := range s {
			if morse, ok := Ru2morse[unicode.ToUpper(ch)]; ok {
				result = append(result, morse)
				// if !ok {
				// 	return "", fmt.Errorf("в строке есть знаки '%c'", ch)
				// }
			}

		}
		q := fmt.Sprintf("%s", result)
		return q, nil

	} else {
		//fmt.Println("string is a Morse code")

		var result []rune
		words := strings.Split(s, " / ")
		for i, word := range words {
			//fmt.Println(word)
			codes := strings.Split(word, " ")
			for _, ch := range codes {
				if letter, ok := Morse2ru[ch]; ok {
					result = append(result, letter)
					if !ok {
						return "", fmt.Errorf("в строке есть знаки %s", ch)
					}
				}
			}
			if i < len(words)-1 {
				result = append(result, ' ')
			}
		}
		w := fmt.Sprintf("%s", string(result))

		return w, nil
	}

}
