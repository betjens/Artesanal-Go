package main

import (
	"errors"
	"fmt"
)

// Age es un tipo definido que representa una edad validada.
type Age int

// ErrInvalidAge identifica valores fuera del rango aceptado por NewAge.
var ErrInvalidAge = errors.New("age must be between 0 and 130")

// NewAge valida el entero antes de convertirlo a Age.
func NewAge(value int) (Age, error) {
	if value < 0 || value > 130 {
		return 0, ErrInvalidAge
	}
	return Age(value), nil
}

// IsAdult informa si la edad alcanza el umbral de mayoria de edad usado en este ejemplo.
func (age Age) IsAdult() bool {
	return age >= 18
}

// main comprueba el error antes de utilizar el valor devuelto.
func main() {
	age, err := NewAge(20)
	if err != nil {
		fmt.Println("invalid age:", err)
		return
	}
	fmt.Println("adult:", age.IsAdult())
}
