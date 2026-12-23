// ES: Pruebas unitarias de consistencia entre el almacenamiento primario y el indice secundario del catalogo.
// EN: Unit tests for consistency between the catalog's primary storage and secondary index.
package main

import (
	"errors"
	"testing"
)

// ES: TestPutAndFindByName comprueba la insercion de un producto y su consulta por el indice secundario.
// EN: TestPutAndFindByName verifies inserting a product and querying it via the secondary index.
func TestPutAndFindByName(t *testing.T) {
	// ES: Guardamos un producto inicial y verificamos que se recupere intacto por nombre.
	// EN: Store an initial product and verify it is retrieved intact by name.
	catalog := newCatalog()
	want := Product{ID: "p-1", Name: "coffee", Price: 500}
	if err := catalog.put(want); err != nil {
		t.Fatalf("put returned error: %v", err)
	}
	if got, found := catalog.findByName("coffee"); !found || got != want {
		t.Fatalf("findByName = (%+v, %t), want (%+v, true)", got, found, want)
	}
}

// ES: TestUpdateMaintainsSecondaryIndex comprueba que al renombrar un producto se invalida la clave anterior.
// EN: TestUpdateMaintainsSecondaryIndex verifies that renaming a product invalidates the previous index key.
func TestUpdateMaintainsSecondaryIndex(t *testing.T) {
	// ES: Insertamos el producto y luego actualizamos su nombre conservando el mismo ID.
	// EN: Insert the product and then update its name while keeping the same ID.
	catalog := newCatalog()
	if err := catalog.put(Product{ID: "p-1", Name: "coffee"}); err != nil {
		t.Fatal(err)
	}
	if err := catalog.put(Product{ID: "p-1", Name: "tea"}); err != nil {
		t.Fatal(err)
	}
	// ES: Confirmamos que el nombre viejo ya no exista y el nuevo apunte a p-1.
	// EN: Confirm that the old name no longer exists and the new one points to p-1.
	if _, found := catalog.findByName("coffee"); found {
		t.Fatal("old index entry still exists")
	}
	if product, found := catalog.findByName("tea"); !found || product.ID != "p-1" {
		t.Fatalf("new index entry = (%+v, %t), want product p-1", product, found)
	}
}

// ES: TestDuplicateNameRejected comprueba que una colision de nombre no sobrescribe el modelo existente.
// EN: TestDuplicateNameRejected verifies that a name collision does not overwrite the existing model.
func TestDuplicateNameRejected(t *testing.T) {
	// ES: Intentamos registrar un segundo ID con un nombre ya ocupado en el indice.
	// EN: Attempt to register a second ID using a name already taken in the index.
	catalog := newCatalog()
	if err := catalog.put(Product{ID: "p-1", Name: "coffee"}); err != nil {
		t.Fatal(err)
	}
	if err := catalog.put(Product{ID: "p-2", Name: "coffee"}); !errors.Is(err, ErrProductNameExists) {
		t.Fatalf("duplicate name error = %v, want %v", err, ErrProductNameExists)
	}
	// ES: Verificamos que el propietario original del nombre permanezca intacto.
	// EN: Verify that the original owner of the name remains untouched.
	if product, _ := catalog.findByName("coffee"); product.ID != "p-1" {
		t.Fatalf("existing product id = %q, want p-1", product.ID)
	}
}

// ES: TestDeleteRemovesModelAndIndex comprueba que la eliminacion limpia tanto el modelo como el indice.
// EN: TestDeleteRemovesModelAndIndex verifies that deletion cleans up both the model and the index.
func TestDeleteRemovesModelAndIndex(t *testing.T) {
	// ES: Insertamos y eliminamos p-1 verificando que desaparezca del indice secundario.
	// EN: Insert and delete p-1 verifying that it disappears from the secondary index.
	catalog := newCatalog()
	if err := catalog.put(Product{ID: "p-1", Name: "coffee"}); err != nil {
		t.Fatal(err)
	}
	if !catalog.delete("p-1") {
		t.Fatal("delete returned false for an existing product")
	}
	if _, found := catalog.findByName("coffee"); found {
		t.Fatal("index entry still exists after delete")
	}
}
