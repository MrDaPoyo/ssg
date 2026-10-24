package main

import "math/rand"

var faces = []string{"(-w-)", "(0-0)", "(*-*)", "(O.o)", "(OuO)", "(O.o?"}
var gestures = []string{"b", "7", "!", "?", " "} // the space is here to preserve identation

// returns a pseudorandom silly face and gesture that are 6 characters long in total.
func RandomFaceAndGesture() string {
	face := faces[rand.Intn(len(faces))]
	gesture := gestures[rand.Intn(len(gestures))]
	return face + gesture
}
