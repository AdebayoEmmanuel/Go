package bookstore_test

import (
    "bookstore"
    "testing"
)

func TestAddBook(t *testing.T) {
    // Start with empty slice
    books := []bookstore.Book{}
    
    // Add a book
    newBook := bookstore.Book{Title: "Test Book", Author: "Test Author", Copies: 5}
    books = bookstore.AddBook(books, newBook)
    
    // Check if it was added
    if len(books) != 1 {
        t.Errorf("Expected 1 book, got %d", len(books))
    }
    
    if books[0].Title != "Test Book" {
        t.Errorf("Expected 'Test Book', got '%s'", books[0].Title)
    }
}

func TestFindBook(t *testing.T) {
    books := []bookstore.Book{
        {Title: "Book1", Author: "Author1", Copies: 3},
        {Title: "Book2", Author: "Author2", Copies: 5},
    }
    
    // Test finding existing book
    index := bookstore.FindBook(books, "Book2")
    if index != 1 {
        t.Errorf("Expected index 1, got %d", index)
    }
    
    // Test finding non-existent book
    index = bookstore.FindBook(books, "Book3")
    if index != -1 {
        t.Errorf("Expected index -1 for missing book, got %d", index)
    }
}

func TestBuyBook(t *testing.T) {
    books := []bookstore.Book{
        {Title: "Test Book", Author: "Test Author", Copies: 2},
    }
    
    // Buy one copy
    err := bookstore.BuyBook(books, "Test Book")
    if err != nil {
        t.Errorf("Unexpected error: %v", err)
    }
    
    // Check copies decreased
    if books[0].Copies != 1 {
        t.Errorf("Expected 1 copy left, got %d", books[0].Copies)
    }
}

func TestBuyBook_NotFound(t *testing.T) {
    books := []bookstore.Book{}
    
    err := bookstore.BuyBook(books, "Missing Book")
    if err == nil {
        t.Error("Expected error for missing book, got nil")
    }
}

func TestBuyBook_OutOfStock(t *testing.T) {
    books := []bookstore.Book{
        {Title: "Test Book", Author: "Test Author", Copies: 0},
    }
    
    err := bookstore.BuyBook(books, "Test Book")
    if err == nil {
        t.Error("Expected error for out of stock book, got nil")
    }
}

func TestStockBook(t *testing.T) {
    books := []bookstore.Book{
        {Title: "Test Book", Author: "Test Author", Copies: 2},
    }
    
    // Add 3 copies
    err := bookstore.StockBook(books, "Test Book", 3)
    if err != nil {
        t.Errorf("Unexpected error: %v", err)
    }
    
    // Check copies increased
    if books[0].Copies != 5 {
        t.Errorf("Expected 5 copies, got %d", books[0].Copies)
    }
}

func TestRemoveBook(t *testing.T) {
    books := []bookstore.Book{
        {Title: "Book1", Author: "Author1", Copies: 2},
        {Title: "Book2", Author: "Author2", Copies: 3},
    }
    
    // Remove first book
    newBooks, err := bookstore.RemoveBook(books, "Book1")
    if err != nil {
        t.Errorf("Unexpected error: %v", err)
    }
    
    // Check length decreased
    if len(newBooks) != 1 {
        t.Errorf("Expected 1 book left, got %d", len(newBooks))
    }
    
    // Check correct book remains
    if newBooks[0].Title != "Book2" {
        t.Errorf("Expected 'Book2' to remain, got '%s'", newBooks[0].Title)
    }
}