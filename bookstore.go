package bookstore

import "errors"

// Book represents a book in the store.
type Book struct {
    Title  string
    Author string
    Copies int
}

func AddBook(books []Book, newBook Book) []Book {
    return append(books, newBook)
}

func ListBooks(books []Book) []Book {
    return books
}

func FindBook(books []Book, title string) int {
    for i := 0; i < len(books); i++ {
        if books[i].Title == title {
            return i
        }
    }
    return -1
}

func BuyBook(books []Book, title string) error {
    index := FindBook(books, title)
    if index == -1 {
        return errors.New("book not found")
    }
    
    if books[index].Copies == 0 {
        return errors.New("book is out of stock")
    }
    
    books[index].Copies = books[index].Copies - 1
    return nil
}

func StockBook(books []Book, title string, copies int) error {
    index := FindBook(books, title)
    if index == -1 {
        return errors.New("book not found")
    }
    
    books[index].Copies = books[index].Copies + copies
    return nil
}

func RemoveBook(books []Book, title string) ([]Book, error) {
    index := FindBook(books, title)
    if index == -1 {
        return books, errors.New("book not found")
    }
    
    newBooks := append(books[:index], books[index+1:]...)
    return newBooks, nil
}