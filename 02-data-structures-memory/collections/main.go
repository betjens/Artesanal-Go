package main

import "fmt"

// addTag devuelve el slice resultante porque append puede crear otro array subyacente.
func addTag(tags []string, tag string) []string {
	return append(tags, tag)
}

// replaceFirst recibe una copia del array y cambia solo esa copia.
func replaceFirst(pair [2]string, value string) [2]string {
	pair[0] = value
	return pair
}

// setFirst modifica el primer elemento compartido por el slice recibido.
func setFirst(tags []string, value string) {
	if len(tags) > 0 {
		tags[0] = value
	}
}

// stockFor usa el segundo resultado del map para distinguir clave ausente de valor cero.
func stockFor(stock map[string]int, product string) (int, bool) {
	quantity, found := stock[product]
	return quantity, found
}

// increment cambia la variable original a traves de su direccion.
func increment(value *int) {
	*value = *value + 1
}

// main imprime resultados que hacen visibles las diferencias entre arrays, slices y punteros.
func main() {
	pair := [2]string{"Go", "slices"}
	_ = replaceFirst(pair, "changed")

	tags := addTag([]string{}, pair[0])
	tags = addTag(tags, pair[1])
	setFirst(tags, "go")
	stock := map[string]int{"book": 3}
	quantity := 2
	increment(&quantity)

	fmt.Println("array original:", pair[0])
	fmt.Println("tags:", tags)
	fmt.Println("quantity:", quantity)
	if quantity, found := stockFor(stock, "book"); found {
		fmt.Println("book stock:", quantity)
	}
}
