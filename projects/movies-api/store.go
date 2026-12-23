package main

import (
	"errors"
	"sort"
	"strings"
	"sync"
)

var errMovieNotFound = errors.New("movie not found")
var errEditConflict = errors.New("edit conflict: version mismatch")

type validationError struct {
	err error
}

func (v validationError) Error() string {
	return v.err.Error()
}

func (v validationError) Unwrap() error {
	return v.err
}

type movieFilter struct {
	query  string
	year   int
	sort   string
	order  string
	limit  int
	offset int
}

type movieStore interface {
	list(movieFilter) ([]Movie, int)
	get(int64) (Movie, error)
	create(MovieInput) Movie
	update(int64, MovieInput) (Movie, error)
	patch(int64, MoviePatchInput) (Movie, error)
	delete(int64) error
}

type memoryStore struct {
	mu     sync.RWMutex
	items  map[int64]Movie
	nextID int64
}

// newMemoryStore crea una coleccion vacia con IDs secuenciales.
func newMemoryStore() *memoryStore {
	return &memoryStore{items: make(map[int64]Movie), nextID: 1}
}

// list filtra, ordena y pagina una copia de la coleccion devolviendo tambien el total filtrado.
func (store *memoryStore) list(filter movieFilter) ([]Movie, int) {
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
	if filter.offset >= total {
		return []Movie{}, total
	}
	items = items[filter.offset:]
	if len(items) > filter.limit {
		items = items[:filter.limit]
	}
	return items, total
}

// get devuelve una película o informa que no existe.
func (store *memoryStore) get(id int64) (Movie, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	movie, found := store.items[id]
	if !found {
		return Movie{}, errMovieNotFound
	}
	return movie, nil
}

// create asigna un ID y guarda una película nueva con version inicial 1.
func (store *memoryStore) create(input MovieInput) Movie {
	store.mu.Lock()
	defer store.mu.Unlock()
	movie := Movie{ID: store.nextID, Title: input.Title, Director: input.Director, Year: input.Year, Rating: input.Rating, Version: 1}
	store.nextID++
	store.items[movie.ID] = movie
	return movie
}

// update reemplaza los campos de una película existente e incrementa su version.
func (store *memoryStore) update(id int64, input MovieInput) (Movie, error) {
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

// patch aplica una actualizacion parcial con control de concurrencia optimista.
func (store *memoryStore) patch(id int64, input MoviePatchInput) (Movie, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	movie, found := store.items[id]
	if !found {
		return Movie{}, errMovieNotFound
	}
	if input.ExpectedVersion != nil && movie.Version != *input.ExpectedVersion {
		return Movie{}, errEditConflict
	}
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

// delete elimina una película existente.
func (store *memoryStore) delete(id int64) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, found := store.items[id]; !found {
		return errMovieNotFound
	}
	delete(store.items, id)
	return nil
}
