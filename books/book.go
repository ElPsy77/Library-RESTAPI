package books

import (
	"time"

	"github.com/google/uuid"
)

type Book struct {
	ID uuid.UUID
	Name string
	Author string
	CountPage int
	Read bool
	AddedAt time.Time
	TimeRead *time.Time
}

func NewBook(
	name string,
	author string,
	countPage int,
) Book {
	return Book{
		ID: uuid.New(),
		Name: name,
		Author: author,
		CountPage: countPage,

		Read: false,
		AddedAt: time.Now(),
		TimeRead: nil,
	}
}

func(b *Book) MarkAsRead() error {
	if b.Read {
		return ErrBookAlreadyRead
	}

	b.Read = true
	timeNow := time.Now()
	b.TimeRead = &timeNow

	return nil
}