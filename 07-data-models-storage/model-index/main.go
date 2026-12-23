// ES: Paquete main que ilustra como mantener sincronizado un modelo primario con un indice secundario en memoria.
// EN: Package main illustrating how to keep a primary model synchronized with an in-memory secondary index.
package main

import (
	"errors"
	"fmt"
)

// ES: Product representa el modelo de dominio que el catalogo almacena y consulta.
// EN: Product represents the domain model stored and queried by the catalog.
type Product struct {
	ID    string
	Name  string
	Price int
}

// ES: Catalog conserva la tabla primaria por ID y un indice secundario unico por nombre.
// EN: Catalog maintains the primary table by ID and a unique secondary index by name.
type Catalog struct {
	byID   map[string]Product
	byName map[string]string
}

var (
	// ES: ErrInvalidProduct indica que faltan campos obligatorios en el modelo recibido.
	// EN: ErrInvalidProduct indicates that required fields are missing from the given model.
	ErrInvalidProduct = errors.New("product id and name are required")
	// ES: ErrProductNameExists indica que el indice secundario por nombre ya apunta a otro producto.
	// EN: ErrProductNameExists indicates that the secondary name index already points to another product.
	ErrProductNameExists = errors.New("product name already exists")
)

// ES: newCatalog crea e inicializa los mapas vacios que conforman el catalogo.
// EN: newCatalog creates and initializes the empty maps that make up the catalog.
func newCatalog() *Catalog {
	return &Catalog{
		byID:   make(map[string]Product),
		byName: make(map[string]string),
	}
}

// ES: put valida y guarda el producto manteniendo el indice secundario sincronizado atomicamente.
// EN: put validates and stores the product while keeping the secondary index atomically synchronized.
func (catalog *Catalog) put(product Product) error {
	// ES: Validamos campos requeridos y unicidad del nombre en el indice secundario.
	// EN: Validate required fields and name uniqueness in the secondary index.
	if product.ID == "" || product.Name == "" {
		return ErrInvalidProduct
	}
	if id, found := catalog.byName[product.Name]; found && id != product.ID {
		return ErrProductNameExists
	}

	// ES: Si el producto ya existia con otro nombre, limpiamos la entrada obsoleta del indice secundario.
	// EN: If the product already existed under a different name, remove the stale secondary index entry.
	if previous, found := catalog.byID[product.ID]; found && previous.Name != product.Name {
		delete(catalog.byName, previous.Name)
	}
	// ES: Persistimos tanto el registro primario como la referencia del indice secundario.
	// EN: Persist both the primary record and the secondary index reference.
	catalog.byID[product.ID] = product
	catalog.byName[product.Name] = product.ID
	return nil
}

// ES: findByName resuelve primero el indice secundario por nombre y luego obtiene el modelo primario.
// EN: findByName resolves the secondary name index first and then fetches the primary model.
func (catalog *Catalog) findByName(name string) (Product, bool) {
	// ES: Traducimos el nombre a clave primaria mediante el indice secundario.
	// EN: Translate the name into a primary key via the secondary index.
	id, found := catalog.byName[name]
	if !found {
		return Product{}, false
	}
	product, found := catalog.byID[id]
	return product, found
}

// ES: delete elimina el modelo primario y su entrada en el indice secundario en una sola operacion local.
// EN: delete removes the primary model and its secondary index entry in a single local operation.
func (catalog *Catalog) delete(id string) bool {
	// ES: Verificamos si el ID existe antes de purgar ambas tablas.
	// EN: Check whether the ID exists before purging both tables.
	product, found := catalog.byID[id]
	if !found {
		return false
	}
	delete(catalog.byID, id)
	delete(catalog.byName, product.Name)
	return true
}

// ES: main inserta un producto en el catalogo y lo recupera mediante su indice secundario por nombre.
// EN: main inserts a product into the catalog and retrieves it through its secondary name index.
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
