// ES: Paquete main provee el almacenamiento concurrente en memoria para el catálogo de películas.
// EN: Package main provides concurrent in-memory storage for the movie catalog.
package main

import (
	"errors"
	"sort"
	"strings"
	"sync"
)

// ES: errMovieNotFound indica que el identificador solicitado no existe en el almacén.
// EN: errMovieNotFound indicates that the requested identifier does not exist in the store.
var errMovieNotFound = errors.New("movie not found")

// ES: errEditConflict indica una colisión de concurrencia optimista por versión distinta a la esperada.
// EN: errEditConflict indicates an optimistic concurrency collision due to a version mismatch.
var errEditConflict = errors.New("edit conflict: version mismatch")

// ES: validationError envuelve errores de validación producidos durante actualizaciones parciales.
// EN: validationError wraps validation errors produced during partial updates.
type validationError struct {
	err error
}

// ES: Error devuelve el mensaje del error de validación subyacente.
// EN: Error returns the message of the underlying validation error.
func (v validationError) Error() string {
	return v.err.Error()
}

// ES: Unwrap expone la causa original para inspección con errors.Is y errors.As.
// EN: Unwrap exposes the underlying cause for inspection with errors.Is and errors.As.
func (v validationError) Unwrap() error {
	return v.err
}

// ES: movieFilter agrupa los criterios validados de búsqueda, ordenación y paginación.
// EN: movieFilter groups validated search, sorting, and pagination criteria.
type movieFilter struct {
	query  string
	year   int
	sort   string
	order  string
	limit  int
	offset int
}

// ES: movieStore abstrae las operaciones de persistencia del catálogo de películas.
// EN: movieStore abstracts persistence operations for the movie catalog.
type movieStore interface {
	list(movieFilter) ([]Movie, int)
	get(int64) (Movie, error)
	create(MovieInput) Movie
	update(int64, MovieInput) (Movie, error)
	patch(int64, MoviePatchInput) (Movie, error)
	delete(int64) error
}

// ES: memoryStore implementa movieStore en memoria protegido por un candado de lectura/escritura.
// EN: memoryStore implements movieStore in memory protected by a read/write mutex.
type memoryStore struct {
	mu     sync.RWMutex
	items  map[int64]Movie
	nextID int64
}

// ES: newMemoryStore crea una colección vacía con asignación secuencial de identificadores desde 1.
// EN: newMemoryStore creates an empty collection with sequential ID allocation starting at 1.
func newMemoryStore() *memoryStore {
	return &memoryStore{items: make(map[int64]Movie), nextID: 1}
}

// ES: list filtra, ordena y pagina una copia de la colección devolviendo también el total filtrado.
// EN: list filters, sorts, and paginates a copy of the collection while also returning the filtered total.
func (store *memoryStore) list(filter movieFilter) ([]Movie, int) {
	// ES: Toma bloqueo de lectura y selecciona las películas que coinciden con texto y año.
	// EN: Acquire read lock and collect movies matching text query and year.
	store.mu.RLock()
	defer store.mu.RUnlock()
	query := strings.ToLower(filter.query)
	items := make([]Movie, 0, len(store.items))
	for _, movie := range store.items {
		matchesText := strings.Contains(strings.ToLower(movie.Title), query) || strings.Contains(strings.ToLower(movie.Director), query)
		if matchesText && (filter.year == 0 || movie.Year == filter.year) {
			items = append(items, movie)
		}
	}

	// ES: Registra el total filtrado antes de ordenar con desempate determinista por ID.
	// EN: Record the filtered total before sorting with deterministic tie-breaking by ID.
	total := len(items)
	sort.Slice(items, func(i, j int) bool {
		comparison := 0
		if filter.sort == "year" {
			if items[i].Year < items[j].Year {
				comparison = -1
			} else if items[i].Year > items[j].Year {
				comparison = 1
			}
		} else {
			comparison = strings.Compare(strings.ToLower(items[i].Title), strings.ToLower(items[j].Title))
		}
		if comparison == 0 {
			if items[i].ID < items[j].ID {
				comparison = -1
			} else if items[i].ID > items[j].ID {
				comparison = 1
			}
		}
		if filter.order == "desc" {
			return comparison > 0
		}
		return comparison < 0
	})

	// ES: Aplica la ventana de paginación solicitada sobre la tajada ordenada.
	// EN: Apply the requested pagination window over the sorted slice.
	if filter.offset >= total {
		return []Movie{}, total
	}
	items = items[filter.offset:]
	if len(items) > filter.limit {
		items = items[:filter.limit]
	}
	return items, total
}

// ES: get devuelve una película por ID o errMovieNotFound si no existe.
// EN: get returns a movie by ID or errMovieNotFound if it does not exist.
func (store *memoryStore) get(id int64) (Movie, error) {
	// ES: Consulta el mapa bajo bloqueo compartido de lectura.
	// EN: Look up the map under a shared read lock.
	store.mu.RLock()
	defer store.mu.RUnlock()
	movie, found := store.items[id]
	if !found {
		return Movie{}, errMovieNotFound
	}
	return movie, nil
}

// ES: create asigna un ID secuencial y guarda una película nueva con versión inicial 1.
// EN: create assigns a sequential ID and stores a new movie with initial version 1.
func (store *memoryStore) create(input MovieInput) Movie {
	// ES: Bloquea para escritura, incrementa el contador de IDs y almacena la entidad.
	// EN: Acquire write lock, increment the ID counter, and store the entity.
	store.mu.Lock()
	defer store.mu.Unlock()
	movie := Movie{ID: store.nextID, Title: input.Title, Director: input.Director, Year: input.Year, Rating: input.Rating, Version: 1}
	store.nextID++
	store.items[movie.ID] = movie
	return movie
}

// ES: update reemplaza todos los campos editables de una película existente e incrementa su versión.
// EN: update replaces all editable fields of an existing movie and increments its version.
func (store *memoryStore) update(id int64, input MovieInput) (Movie, error) {
	// ES: Verifica existencia bajo bloqueo exclusivo antes de actualizar campos y versión.
	// EN: Verify existence under an exclusive lock before updating fields and version.
	store.mu.Lock()
	defer store.mu.Unlock()
	movie, found := store.items[id]
	if !found {
		return Movie{}, errMovieNotFound
	}
	movie.Title = input.Title
	movie.Director = input.Director
	movie.Year = input.Year
	movie.Rating = input.Rating
	movie.Version++
	store.items[id] = movie
	return movie, nil
}

// ES: patch aplica una actualización parcial atómica con verificación opcional de versión esperada.
// EN: patch applies an atomic partial update with optional expected-version verification.
func (store *memoryStore) patch(id int64, input MoviePatchInput) (Movie, error) {
	// ES: Comprueba existencia y coincidencia de versión bajo bloqueo exclusivo.
	// EN: Check existence and version match under an exclusive lock.
	store.mu.Lock()
	defer store.mu.Unlock()
	movie, found := store.items[id]
	if !found {
		return Movie{}, errMovieNotFound
	}
	if input.ExpectedVersion != nil && movie.Version != *input.ExpectedVersion {
		return Movie{}, errEditConflict
	}

	// ES: Construye un candidato combinando valores actuales con los campos presentes en el parche.
	// EN: Build a candidate merging current values with fields provided in the patch.
	candidate := MovieInput{
		Title:    movie.Title,
		Director: movie.Director,
		Year:     movie.Year,
		Rating:   movie.Rating,
	}
	if input.Title != nil {
		candidate.Title = *input.Title
	}
	if input.Director != nil {
		candidate.Director = *input.Director
	}
	if input.Year != nil {
		candidate.Year = *input.Year
	}
	if input.Rating != nil {
		candidate.Rating = *input.Rating
	}

	// ES: Valida el candidato completo antes de mutar el estado almacenado e incrementar versión.
	// EN: Validate the merged candidate before mutating stored state and incrementing the version.
	if err := validateMovie(candidate); err != nil {
		return Movie{}, validationError{err: err}
	}
	movie.Title = strings.TrimSpace(candidate.Title)
	movie.Director = strings.TrimSpace(candidate.Director)
	movie.Year = candidate.Year
	movie.Rating = candidate.Rating
	movie.Version++
	store.items[id] = movie
	return movie, nil
}

// ES: delete elimina una película existente del mapa en memoria.
// EN: delete removes an existing movie from the in-memory map.
func (store *memoryStore) delete(id int64) error {
	// ES: Adquiere bloqueo de escritura y borra la entrada si está presente.
	// EN: Acquire write lock and remove the entry if present.
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, found := store.items[id]; !found {
		return errMovieNotFound
	}
	delete(store.items, id)
	return nil
}
