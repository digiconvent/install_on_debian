package helpers

import "math/rand"

func RandomName() string {
	letters := []rune("abcdefghijklmnopqrstuvwxyz")
	name := make([]rune, 10)
	for i := range name {
		name[i] = letters[rand.Intn(len(letters))]
	}
	return string(name)
}
