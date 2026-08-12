package books

import (
	"sync"

	"github.com/google/uuid"
)

type Library struct {
	books map[uuid.UUID]Book
	mtx sync.RWMutex
}

func NewLibrary() *Library {
	return &Library{
		books: make(map[uuid.UUID]Book),
	}
}

func(l *Library) AddBook(book Book) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	if _, ok := l.books[book.ID]; ok {
		return ErrBookAlreadyExist
	}

	l.books[book.ID] = book
	return nil
}

func(l *Library) GetBook(id uuid.UUID) (Book,error) {
	l.mtx.RLock()
	defer l.mtx.RUnlock()

	book, ok := l.books[id]
	if !ok {
		return Book{}, ErrBookNotFound 
	}

	return book,nil
}

func (l *Library) DeleteBook(id uuid.UUID) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	if _, ok := l.books[id]; !ok {
		return ErrBookNotFound
	}

	delete(l.books, id)
	return nil
}

func (l *Library) MarkAsRead(id uuid.UUID) (Book,error) {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	book, ok := l.books[id]
	if !ok {
		return Book{}, ErrBookNotFound
	}

	if err := book.MarkAsRead(); err != nil {
		return Book{}, err
	}

	l.books[id] = book
	return book, nil

}

func(l *Library) GetAll() []Book {
	l.mtx.RLock()
	defer l.mtx.RUnlock()

	sliceBook := make([]Book, 0, len(l.books))
	for _,value := range l.books {
		sliceBook = append(sliceBook, value)
	}

	return sliceBook
}


func (l *Library) Filter(filter BookFilter) []Book {
	l.mtx.RLock()
	defer l.mtx.RUnlock()

	filterSlice := make([]Book, 0, len(l.books))

	for _,value := range l.books {
		if filter.Author != "" {
			if filter.Author != value.Author {
				continue
			}
		}

		if filter.Read != nil {
			if *filter.Read != value.Read {
				continue
			}
		}

		filterSlice = append(filterSlice, value)
	}

	return filterSlice
}