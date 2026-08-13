package books

import (
	"testing"

	"github.com/google/uuid"
)

func TestNewBook(t *testing.T) {
	book := NewBook("Есенин","Пушкин", 300)

	if book.Name != "Есенин" {
		t.Errorf("Ошибка поле Name при инициалазации не то что указаоно")
	}
	if book.Author != "Пушкин" {
		t.Errorf("Ошибка поле Author при инициалазации не то что указаоно")
	}
	if book.CountPage != 300 {
		t.Errorf("Ошибка поле CountPage при инициалазации не то что указаоно")
	}
	if book.Read {
		t.Errorf("Ошибка поле Read при инициалазации не false")
	}
	if book.TimeRead != nil {
		t.Errorf("Ошибка поле TimeRead при инициалазации не nil")
	}
	if book.ID == uuid.Nil {
		t.Errorf("Ошибка поле ID при инициалазации оказался нулевым")
	}
	if book.AddedAt.IsZero() {
		t.Errorf("Ошибка поле AddedAt при инициалазации оказался нулевым")
	} 
}

func TestMarkAsRead(t *testing.T) {
	book := NewBook("Есенин","Пушкин", 300)
	err := book.MarkAsRead()

	if !book.Read {
		t.Errorf("Ошибка после вызова метода MarkAsRead(): поле Read не true")
	}
	if book.TimeRead == nil {
		t.Errorf("Ошибка после вызова метода MarkAsRead(): поле TimeRead явялеться nil")
	}
}