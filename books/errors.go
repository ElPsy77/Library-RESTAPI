package books

import "errors"

var ErrBookAlreadyExist = errors.New("Это значение уже находиться в коллекции")
var ErrBookNotFound = errors.New("значение не найдено в коллекции")
var ErrBookAlreadyRead = errors.New("книга уже прочитана")