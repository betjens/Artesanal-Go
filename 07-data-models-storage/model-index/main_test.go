package main

import (
	"errors"
	"testing"
)

// TestPutAndFindByName comprueba la insercion y la consulta por el indice.
func TestPutAndFindByName(t *testing.T) {
	catalog := newCatalog()
	want := Product{ID: "p-1", Name: "coffee", Price: 500}
	if err := catalog.put(want); err != nil {
		t.Fatalf("put returned error: %v", err)
	}
	if got, found := catalog.findByName("coffee"); !found || got != want {
		t.Fatalf("findByName = (%+v, %t), want (%+v, true)", got, found, want)
	}
}

// TestUpdateMaintainsSecondaryIndex comprueba que al renombrar se borra la clave anterior.
func TestUpdateMaintainsSecondaryIndex(t *testing.T) {
	catalog := newCatalog()
	if err := catalog.put(Product{ID: "p-1", Name: "coffee"}); err != nil {
		t.Fatal(err)
	}
	if err := catalog.put(Product{ID: "p-1", Name: "tea"}); err != nil {
		t.Fatal(err)
	}
	if _, found := catalog.findByName("coffee"); found {
		t.Fatal("old index entry still exists")
	}
	if product, found := catalog.findByName("tea"); !found || product.ID != "p-1" {
		t.Fatalf("new index entry = (%+v, %t), want product p-1", product, found)
	}
}

// TestDuplicateNameRejected comprueba que una colision no reemplaza el modelo existente.
func TestDuplicateNameRejected(t *testing.T) {
	catalog := newCatalog()
	if err := catalog.put(Product{ID: "p-1", Name: "coffee"}); err != nil {
		t.Fatal(err)
	}
	if err := catalog.put(Product{ID: "p-2", Name: "coffee"}); !errors.Is(err, ErrProductNameExists) {
		t.Fatalf("duplicate name error = %v, want %v", err, ErrProductNameExists)
	}
	if product, _ := catalog.findByName("coffee"); product.ID != "p-1" {
		t.Fatalf("existing product id = %q, want p-1", product.ID)
	}
}

// TestDeleteRemovesModelAndIndex comprueba que la eliminacion limpia ambas tablas.
func TestDeleteRemovesModelAndIndex(t *testing.T) {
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
