// ES: Comparacion practica entre arrays por valor, slices con almacenamiento compartido, maps y punteros.
// EN: Practical comparison of value arrays, shared-storage slices, maps, and pointers.
package main

import "fmt"

// ES: addTag devuelve el slice resultante porque append puede alojar otro array subyacente.
// EN: addTag returns the resulting slice because append may allocate a new backing array.
func addTag(tags []string, tag string) []string {
	return append(tags, tag)
}

// ES: replaceFirst recibe una copia del array de tamano fijo y modifica solo esa copia.
// EN: replaceFirst receives a copy of the fixed-size array and modifies only that copy.
func replaceFirst(pair [2]string, value string) [2]string {
	pair[0] = value
	return pair
}

// ES: setFirst modifica el primer elemento compartido por el slice recibido.
// EN: setFirst modifies the first element shared by the received slice.
func setFirst(tags []string, value string) {
	if len(tags) > 0 {
		tags[0] = value
	}
}

// ES: stockFor usa el segundo resultado booleano del map para distinguir clave ausente de valor cero.
// EN: stockFor uses the map's second boolean result to distinguish a missing key from a zero value.
func stockFor(stock map[string]int, product string) (int, bool) {
	quantity, found := stock[product]
	return quantity, found
}

// ES: increment cambia la variable original desreferenciando su direccion de memoria.
// EN: increment mutates the original variable by dereferencing its memory address.
func increment(value *int) {
	*value = *value + 1
}

// ES: main imprime resultados que hacen visibles las diferencias entre arrays, slices, maps y punteros.
// EN: main prints results highlighting the differences across arrays, slices, maps, and pointers.
func main() {
	// ES: Un array pasado por valor permanece intacto tras llamar a replaceFirst.
	// EN: An array passed by value remains unchanged after calling replaceFirst.
	pair := [2]string{"Go", "slices"}
	_ = replaceFirst(pair, "changed")

	// ES: Construimos un slice, mutamos su primer elemento compartido y consultamos un map y un puntero.
	// EN: Build a slice, mutate its shared first element, and exercise a map lookup and pointer mutation.
	tags := addTag([]string{}, pair[0])
	tags = addTag(tags, pair[1])
	setFirst(tags, "go")
	stock := map[string]int{"book": 3}
	quantity := 2
	increment(&quantity)

	// ES: Mostramos el estado final de cada estructura en salida estandar.
	// EN: Display the final state of each data structure on standard output.
	fmt.Println("array original:", pair[0])
	fmt.Println("tags:", tags)
	fmt.Println("quantity:", quantity)
	if quantity, found := stockFor(stock, "book"); found {
		fmt.Println("book stock:", quantity)
	}
}
