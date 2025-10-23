package main

import (
    "bookstore"
    "fmt"
)

func main() {
    // Start with an empty slice
    books := []bookstore.Book{}
    
    fmt.Println("📚 Bookstore Management System\n")
    
    // --- 1️⃣ Add books to the slice ---
    fmt.Println("➕ Adding books...")
    books = bookstore.AddBook(books, bookstore.Book{
        Title:  "Things Fall Apart",
        Author: "Chinua Achebe",
        Copies: 2,
    })
    books = bookstore.AddBook(books, bookstore.Book{
        Title:  "Half of a Yellow Sun",
        Author: "Chimamanda Ngozi Adichie",
        Copies: 5,
    })
    books = bookstore.AddBook(books, bookstore.Book{
        Title:  "The Last Don",
        Author: "Mario Puzzo",
        Copies: 3,
    })
    
    printBooks(books)
    
    // --- 2️⃣ Find a book ---
    fmt.Println("\n🔍 Finding 'Things Fall Apart'...")
    index := bookstore.FindBook(books, "Things Fall Apart")
    if index != -1 {
        fmt.Printf("✅ Found at position %d: %+v\n", index, books[index])
    } else {
        fmt.Println("❌ Book not found")
    }
    
    // --- 3️⃣ Buy a book (modifies the slice) ---
    fmt.Println("\n🛒 Buying 'Things Fall Apart'...")
    err := bookstore.BuyBook(books, "Things Fall Apart")
    if err != nil {
        fmt.Println("❌", err)
    } else {
        fmt.Println("✅ Purchase successful!")
    }
    
    printBooks(books)
    
    // --- 4️⃣ Try buying unavailable book ---
    fmt.Println("\n🛒 Trying to buy 'Purple Hibiscus'...")
    err = bookstore.BuyBook(books, "Purple Hibiscus")
    if err != nil {
        fmt.Println("❌", err)
    }
    
    // --- 5️⃣ Restock a book (modifies the slice) ---
    fmt.Println("\n📦 Restocking 'Things Fall Apart' with 3 copies...")
    err = bookstore.StockBook(books, "Things Fall Apart", 3)
    if err != nil {
        fmt.Println("❌", err)
    } else {
        fmt.Println("✅ Restock successful!")
    }
    
    printBooks(books)
    
    // --- 6️⃣ Remove a book (returns new slice) ---
    fmt.Println("\n🗑️  Removing 'The Last Don'...")
    books, err = bookstore.RemoveBook(books, "The Last Don")
    if err != nil {
        fmt.Println("❌", err)
    } else {
        fmt.Println("✅ Removed successfully!")
    }
    
    printBooks(books)
    
    // --- 7️⃣ Try removing non-existent book ---
    fmt.Println("\n🗑️  Trying to remove 'Nonexistent Book'...")
    books, err = bookstore.RemoveBook(books, "Nonexistent Book")
    if err != nil {
        fmt.Println("❌", err)
    }
}

// Helper function to print all books
func printBooks(books []bookstore.Book) {
    fmt.Println("\n📚 Current Inventory:")
    if len(books) == 0 {
        fmt.Println("  (empty)")
        return
    }
    
    for i := 0; i < len(books); i++ {
        fmt.Printf("  %d. %s by %s (copies: %d)\n", 
            i+1, 
            books[i].Title, 
            books[i].Author, 
            books[i].Copies)
    }
}