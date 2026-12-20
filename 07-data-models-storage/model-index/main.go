package main

import (
	"errors"
	"fmt"
)

// Product representa el modelo que el catalogo almacena y consulta.
type Product struct {
	ID    string
	Name  string
	Price int
}

// Catalog conserva el modelo principal y un indice secundario por nombre.
type Catalog struct {
	byID   map[string]Product
	byName map[string]string
}

var (
	// ErrInvalidProduct indica que faltan campos requeridos del modelo.
	ErrInvalidProduct = errors.New("product id and name are required")
	// ErrProductNameExists indica que el indice por nombre ya tiene otro producto.
	ErrProductNameExists = errors.New("product name already exists")
)

// newCatalog crea las dos estructuras vacias que forman el catalogo.
func newCatalog() *Catalog {
	return &Catalog{
		byID:   make(map[string]Product),
		byName: make(map[string]string),
	}
}

// put valida y guarda el producto, manteniendo el indice secundario sincronizado.
func (catalog *Catalog) put(product Product) error {
	if product.ID == "" || product.Name == "" {
		return ErrInvalidProduct
	}
	if id, found := catalog.byName[product.Name]; found && id != product.ID {
		return ErrProductNameExists
	}

	if previous, found := catalog.byID[product.ID]; found && previous.Name != product.Name {
		delete(catalog.byName, previous.Name)
	}
	catalog.byID[product.ID] = product
	catalog.byName[product.Name] = product.ID
	return nil
}

// findByName resuelve el indice secundario y luego obtiene el modelo principal.
func (catalog *Catalog) findByName(name string) (Product, bool) {
	id, found := catalog.byName[name]
	if !found {
		return Product{}, false
	}
	product, found := catalog.byID[id]
	return product, found
}

// delete elimina el modelo y su entrada secundaria como una sola operacion local.
func (catalog *Catalog) delete(id string) bool {
	product, found := catalog.byID[id]
	if !found {
		return false
	}
	delete(catalog.byID, id)
	delete(catalog.byName, product.Name)
	return true
}

// main crea un producto y lo recupera mediante su indice por nombre.
func main() {
	catalog := newCatalog()
	if err := catalog.put(Product{ID: "p-1", Name: "coffee", Price: 500}); err != nil {
		fmt.Println("store product:", err)
		return
	}

	if product, found := catalog.findByName("coffee"); found {
		fmt.Printf("product: %s (%d cents)\n", product.Name, product.Price)
	}
}
