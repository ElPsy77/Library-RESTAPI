package http

import "errors"

type BookDTO struct {
	Name string
	Author string
	CountPage int
}

func(b BookDTO) ValidateForCreate() error {
	if b.Name == "" {
		return errors.New("название книги не может быть пустым")
	}
	if b.Author == "" {
		return errors.New("автор должен быть указан при инициализации книги")
	}
	if b.CountPage <= 0 {
		return errors.New("кол-во странице должно быть больше 0")
	}
	
	return nil
}